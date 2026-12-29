// Package mcp 把「游履」的时间轴、地点、统计、交通与手动录入能力暴露为 MCP 服务，
// 供 AI 客户端查询个人足迹或补录到访。
//
// 所有工具都复用 store / importer 领域层：读工具只调 store 的查询方法，写工具只调
// importer 的手动录入方法，不在 MCP 层另写 SQL 或坐标换算。写工具默认不注册，
// 需要 YOULV_MCP_WRITE=1 才开启。鉴权沿用具身接口的 YOULV_TOKEN：设置后 /mcp
// 与 /api/ 一样要求请求头或查询参数携带令牌。
package mcp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Felix2yu/youlv/internal/importer"
	"github.com/Felix2yu/youlv/internal/store"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Deps 是 MCP 工具所需的依赖。
type Deps struct {
	Store *store.Store
	Imp   *importer.Service
	// Write 为真时注册写工具（visits_create / visit_update / visit_delete）。
	Write bool
	// RedactCoords 为真时所有输出中的经纬度四舍五入到 1 位小数（约 11 km 粒度），
	// 隐藏精确坐标（YOULV_MCP_REDACT_COORDS=1）。
	RedactCoords bool
	// TZ 用于把 unix 秒转成调用方看到的本地时间说明；默认东八区。
	TZ *time.Location
}

// Result 是工具的文本输出。
type Result struct {
	Text string `json:"text"`
}

// New 构造 MCP 服务器并注册工具、资源与提示词。
func New(deps *Deps) *sdkmcp.Server {
	if deps.TZ == nil {
		deps.TZ = time.FixedZone("Asia/Shanghai", 8*3600)
	}
	s := sdkmcp.NewServer(&sdkmcp.Implementation{Name: "youlv", Version: "1.0.0"}, nil)
	deps.registerTools(s)
	deps.registerResources(s)
	deps.registerPrompts(s)
	return s
}

// HTTPHandler 返回以 Streamable HTTP 暴露的处理器，由 api.Server 挂在 /mcp。
// 无状态 + JSON 响应：不保存会话，重启不掉线；纯 application/json 避免
// 反向代理对 SSE 的缓冲问题。
func HTTPHandler(deps *Deps) http.Handler {
	srv := New(deps)
	return sdkmcp.NewStreamableHTTPHandler(
		func(*http.Request) *sdkmcp.Server { return srv },
		&sdkmcp.StreamableHTTPOptions{
			Stateless:                  true,
			JSONResponse:               true,
			DisableLocalhostProtection: true,
		},
	)
}

// addTool 把「返回 (结果, 错误) 的领域调用」适配成 SDK 工具处理器。
func addTool[In any](d *Deps, s *sdkmcp.Server, tool *sdkmcp.Tool, fn func(context.Context, In) (any, error)) {
	sdkmcp.AddTool(s, tool, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in In) (*sdkmcp.CallToolResult, Result, error) {
		v, err := fn(ctx, in)
		return d.result(v, err)
	})
}

// result 把领域层返回值编码为 JSON 文本；错误折叠为 IsError 结果，
// 让模型能读到失败原因并自我纠正，而不是只拿到协议层报错。
func (d *Deps) result(v any, err error) (*sdkmcp.CallToolResult, Result, error) {
	if err != nil {
		msg := err.Error()
		return &sdkmcp.CallToolResult{
			Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: "操作失败: " + msg}},
			IsError: true,
		}, Result{Text: msg}, nil
	}
	b, err := d.marshal(v)
	if err != nil {
		msg := "序列化结果失败: " + err.Error()
		return &sdkmcp.CallToolResult{
			Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: msg}},
			IsError: true,
		}, Result{Text: msg}, nil
	}
	text := string(b)
	return &sdkmcp.CallToolResult{
		Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: text}},
	}, Result{Text: text}, nil
}

// errText 把领域层错误折叠成可外传的文案：UserError 本身是写给用户看的，
// ErrBatchNotFound 在这里对应「到访不存在」，其余内部错误只记日志不外泄细节。
func errText(err error) error {
	if err == nil {
		return nil
	}
	var ue *importer.UserError
	if errors.As(err, &ue) {
		return errors.New(ue.Msg)
	}
	if errors.Is(err, importer.ErrBatchNotFound) {
		return errors.New("到访不存在")
	}
	return fmt.Errorf("服务端处理失败: %w", err)
}

// validDate 校验 YYYY-MM-DD，避免字符串比较静默漏数据。
func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func validMonth(s string) bool {
	_, err := time.Parse("2006-01", s)
	return err == nil
}

// normFrame 只放行 wgs84 / gcj02，缺省 wgs84。
func normFrame(f string) (string, error) {
	switch f {
	case "", "wgs84":
		return "wgs84", nil
	case "gcj02":
		return "gcj02", nil
	}
	return "", fmt.Errorf("未知坐标系 %q，应为 wgs84 或 gcj02", f)
}

func clampLimit(v, def, max int) int {
	if v <= 0 {
		return def
	}
	if v > max {
		return max
	}
	return v
}

func clampOffset(v int) int {
	if v < 0 {
		return 0
	}
	return v
}

// nonNil 让空结果序列化为 [] 而不是 null。
func boolPtr(b bool) *bool { return &b }

func nonNil[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}
