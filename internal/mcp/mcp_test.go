package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Felix2yu/youlv/internal/api"
	"github.com/Felix2yu/youlv/internal/importer"
	"github.com/Felix2yu/youlv/internal/store"
	"github.com/Felix2yu/youlv/internal/testdb"
)

// 本文件走真实 MCP 协议栈（内存传输 + tools/list / tools/call / resources / prompts），
// 锁住只读/写工具清单、写操作确认语义与 /mcp 的令牌门禁。

var wantReadTools = []string{
	"timeline_day", "timeline_month", "timeline_range",
	"places_list", "place_detail", "place_visits", "place_stats", "visit_detail",
	"stats_overview", "stats_cities", "stats_activities", "stats_commute", "stats_hourly",
	"trips_list", "map_points",
}

var wantWriteTools = []string{"visits_create", "visit_update", "visit_delete"}

func newTestDeps(t *testing.T, write bool) *Deps {
	t.Helper()
	tz := time.FixedZone("Asia/Shanghai", 8*3600)
	conn := testdb.New(t)
	st := store.New(conn, tz)
	imp := importer.New(conn, t.TempDir(), tz)
	return &Deps{Store: st, Imp: imp, Write: write, TZ: tz}
}

func connectMCP(t *testing.T, d *Deps) *sdkmcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	clientT, serverT := sdkmcp.NewInMemoryTransports()
	ss, err := New(d).Connect(ctx, serverT, nil)
	if err != nil {
		t.Fatalf("服务端连接失败: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	c := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "youlv-test", Version: "0.0.1"}, nil)
	cs, err := c.Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatalf("客户端连接失败: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func callTool(t *testing.T, cs *sdkmcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdkmcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("调用 %s 失败: %v", name, err)
	}
	var text string
	if len(res.Content) > 0 {
		if tc, ok := res.Content[0].(*sdkmcp.TextContent); ok {
			text = tc.Text
		}
	}
	return text, res.IsError
}

func toolNames(t *testing.T, cs *sdkmcp.ClientSession) map[string]bool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list 失败: %v", err)
	}
	got := map[string]bool{}
	for _, tool := range res.Tools {
		got[tool.Name] = true
	}
	return got
}

func TestMCPToolList(t *testing.T) {
	// 默认只读：只有读工具，写工具不注册。
	cs := connectMCP(t, newTestDeps(t, false))
	got := toolNames(t, cs)
	if len(got) != len(wantReadTools) {
		t.Errorf("只读模式工具数 = %d，期望 %d: %v", len(got), len(wantReadTools), got)
	}
	for _, name := range wantReadTools {
		if !got[name] {
			t.Errorf("缺少只读工具 %s", name)
		}
	}
	for _, name := range wantWriteTools {
		if got[name] {
			t.Errorf("只读模式不应注册写工具 %s", name)
		}
	}

	// 开启写：追加三个写工具。
	cs2 := connectMCP(t, newTestDeps(t, true))
	got2 := toolNames(t, cs2)
	if len(got2) != len(wantReadTools)+len(wantWriteTools) {
		t.Errorf("写模式工具数 = %d，期望 %d", len(got2), len(wantReadTools)+len(wantWriteTools))
	}
	for _, name := range wantWriteTools {
		if !got2[name] {
			t.Errorf("写模式缺少写工具 %s", name)
		}
	}
}

func TestMCPReadToolsAndResources(t *testing.T) {
	d := newTestDeps(t, false)
	ctx := context.Background()
	arrived := time.Date(2026, 10, 26, 10, 0, 0, 0, d.TZ).Unix()
	lat, lon := 30.25, 120.15
	dep := arrived + 3600
	if _, err := d.Imp.CreateVisit(ctx, importer.ManualVisit{
		PlaceName: "西湖", ArrivedAt: arrived, DepartedAt: &dep,
		Activity: "游览", Note: "秋游", Tags: []string{"周末"},
		Lat: &lat, Lon: &lon, City: "杭州",
	}); err != nil {
		t.Fatalf("准备到访数据失败: %v", err)
	}
	cs := connectMCP(t, d)

	text, isErr := callTool(t, cs, "timeline_day", map[string]any{"date": "2026-10-26"})
	if isErr || !strings.Contains(text, "西湖") {
		t.Fatalf("timeline_day 应返回当天到访: isErr=%v text=%s", isErr, text)
	}
	if _, isErr := callTool(t, cs, "timeline_day", map[string]any{"date": "2026-10-32"}); !isErr {
		t.Errorf("非法日期应报错")
	}

	text, isErr = callTool(t, cs, "timeline_month", map[string]any{"month": "2026-10"})
	if isErr || !strings.Contains(text, "2026-10-26") {
		t.Errorf("timeline_month 应返回日期桶: isErr=%v text=%s", isErr, text)
	}

	text, isErr = callTool(t, cs, "timeline_range", map[string]any{"from": "2026-10-01", "to": "2026-10-31", "q": "西湖"})
	if isErr || !strings.Contains(text, `"total": 1`) {
		t.Errorf("timeline_range 应命中 1 条: isErr=%v text=%s", isErr, text)
	}

	text, isErr = callTool(t, cs, "places_list", map[string]any{"city": "杭州"})
	if isErr || !strings.Contains(text, "西湖") {
		t.Errorf("places_list 应返回地点: isErr=%v text=%s", isErr, text)
	}

	// 取第一个地点 ID 做详情/到访查询。
	var places struct {
		Items []struct {
			ID int64 `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(text), &places); err != nil || len(places.Items) == 0 {
		t.Fatalf("解析 places_list 结果失败: %v %s", err, text)
	}
	placeID := places.Items[0].ID

	text, isErr = callTool(t, cs, "place_detail", map[string]any{"id": placeID})
	if isErr || !strings.Contains(text, "西湖") {
		t.Errorf("place_detail 应返回地点档案: isErr=%v text=%s", isErr, text)
	}
	text, isErr = callTool(t, cs, "place_visits", map[string]any{"id": placeID})
	if isErr || !strings.Contains(text, `"total"`) && !strings.Contains(text, "items") {
		t.Errorf("place_visits 应返回列表: isErr=%v text=%s", isErr, text)
	}
	text, isErr = callTool(t, cs, "place_stats", map[string]any{})
	if isErr || !strings.Contains(text, `"total": 1`) {
		t.Errorf("place_stats 应统计到 1 个地点: isErr=%v text=%s", isErr, text)
	}

	text, isErr = callTool(t, cs, "visit_detail", map[string]any{"id": 1})
	if isErr || !strings.Contains(text, "秋游") {
		t.Errorf("visit_detail 应返回档案: isErr=%v text=%s", isErr, text)
	}

	text, isErr = callTool(t, cs, "stats_overview", map[string]any{})
	if isErr || !strings.Contains(text, `"visits": 1`) {
		t.Errorf("stats_overview 应返回 1 次到访: isErr=%v text=%s", isErr, text)
	}
	text, isErr = callTool(t, cs, "stats_cities", map[string]any{})
	if isErr || !strings.Contains(text, "杭州") {
		t.Errorf("stats_cities 应包含杭州: isErr=%v text=%s", isErr, text)
	}
	text, isErr = callTool(t, cs, "stats_activities", map[string]any{"from": "2026-10-01", "to": "2026-10-31"})
	if isErr || !strings.Contains(text, "游览") {
		t.Errorf("stats_activities 应包含游览: isErr=%v text=%s", isErr, text)
	}
	if _, isErr = callTool(t, cs, "stats_commute", map[string]any{}); isErr {
		t.Errorf("stats_commute 不应报错")
	}
	if _, isErr = callTool(t, cs, "stats_hourly", map[string]any{}); isErr {
		t.Errorf("stats_hourly 不应报错")
	}
	if _, isErr = callTool(t, cs, "trips_list", map[string]any{}); isErr {
		t.Errorf("trips_list 不应报错")
	}
	text, isErr = callTool(t, cs, "map_points", map[string]any{"west": 120.0, "east": 120.3, "south": 30.0, "north": 30.5})
	if isErr || !strings.Contains(text, "西湖") {
		t.Errorf("map_points 应返回点位: isErr=%v text=%s", isErr, text)
	}

	// 资源：静态城市护照 + 日模板。
	rr, err := cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "youlv://stats/cities"})
	if err != nil {
		t.Fatalf("读取 youlv://stats/cities 失败: %v", err)
	}
	if len(rr.Contents) == 0 || !strings.Contains(rr.Contents[0].Text, "杭州") {
		t.Errorf("城市护照资源内容不符: %+v", rr.Contents)
	}
	rd, err := cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "youlv://day/2026-10-26"})
	if err != nil {
		t.Fatalf("读取 youlv://day/2026-10-26 失败: %v", err)
	}
	if len(rd.Contents) == 0 || !strings.Contains(rd.Contents[0].Text, "西湖") {
		t.Errorf("日模板资源内容不符: %+v", rd.Contents)
	}
	if _, err := cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "youlv://day/bad"}); err == nil {
		t.Errorf("非法日期资源应报错")
	}

	// 资源模板与提示词清单。
	tpl, err := cs.ListResourceTemplates(ctx, nil)
	if err != nil || len(tpl.ResourceTemplates) == 0 {
		t.Fatalf("resources/templates/list 失败或为空: %v", err)
	}
	pl, err := cs.ListPrompts(ctx, nil)
	if err != nil || len(pl.Prompts) != 2 {
		t.Fatalf("prompts/list 应返回 2 个提示词: %v %+v", err, pl)
	}
	gp, err := cs.GetPrompt(ctx, &sdkmcp.GetPromptParams{
		Name: "monthly_footprint", Arguments: map[string]string{"month": "2026-10"},
	})
	if err != nil || len(gp.Messages) == 0 || !strings.Contains(gp.Messages[0].Content.(*sdkmcp.TextContent).Text, "2026-10") {
		t.Fatalf("monthly_footprint 提示词异常: %v", err)
	}
	if _, err := cs.GetPrompt(ctx, &sdkmcp.GetPromptParams{
		Name: "trip_summary", Arguments: map[string]string{"from": "2026-10-01", "to": "2026-10-31"},
	}); err != nil {
		t.Fatalf("trip_summary 提示词异常: %v", err)
	}
}

func TestMCPWriteToolsAndConfirm(t *testing.T) {
	d := newTestDeps(t, true)
	cs := connectMCP(t, d)
	arrived := time.Date(2026, 11, 2, 9, 0, 0, 0, d.TZ).Unix()

	text, isErr := callTool(t, cs, "visits_create", map[string]any{
		"place_name": "灵隐寺", "arrived_at": arrived, "activity": "游览",
		"city": "杭州", "lat": 30.24, "lon": 120.10, "tags": []string{"早课"},
	})
	if isErr || !strings.Contains(text, `"visit_id"`) {
		t.Fatalf("visits_create 应成功: isErr=%v text=%s", isErr, text)
	}
	var created struct {
		VisitID int64 `json:"visit_id"`
	}
	if err := json.Unmarshal([]byte(text), &created); err != nil || created.VisitID <= 0 {
		t.Fatalf("解析 visits_create 结果失败: %v %s", err, text)
	}

	text, isErr = callTool(t, cs, "visit_update", map[string]any{
		"id": created.VisitID, "note": "清晨进香",
	})
	if isErr || !strings.Contains(text, "清晨进香") {
		t.Errorf("visit_update 应返回更新后的档案: isErr=%v text=%s", isErr, text)
	}

	// 未确认：只返回预览，不删除。
	text, isErr = callTool(t, cs, "visit_delete", map[string]any{"id": created.VisitID})
	if isErr || !strings.Contains(text, `"dryRun": true`) || !strings.Contains(text, "灵隐寺") {
		t.Errorf("visit_delete 未确认应返回 dryRun 预览: isErr=%v text=%s", isErr, text)
	}
	if _, isErr = callTool(t, cs, "visit_detail", map[string]any{"id": created.VisitID}); isErr {
		t.Fatalf("未确认删除后到访不应消失")
	}

	text, isErr = callTool(t, cs, "visit_delete", map[string]any{"id": created.VisitID, "confirm": true})
	if isErr || !strings.Contains(text, `"deleted": true`) {
		t.Errorf("visit_delete 确认后应删除: isErr=%v text=%s", isErr, text)
	}
	if _, isErr = callTool(t, cs, "visit_detail", map[string]any{"id": created.VisitID}); !isErr {
		t.Errorf("删除后 visit_detail 应报错")
	}

	// 重复删除应给出明确错误。
	if _, isErr = callTool(t, cs, "visit_delete", map[string]any{"id": created.VisitID, "confirm": true}); !isErr {
		t.Errorf("删除不存在的到访应报错")
	}
}

func TestMCPRouteAndTokenGuard(t *testing.T) {
	tz := time.FixedZone("Asia/Shanghai", 8*3600)
	conn := testdb.New(t)
	st := store.New(conn, tz)
	imp := importer.New(conn, t.TempDir(), tz)
	deps := &Deps{Store: st, Imp: imp, TZ: tz}

	// 无令牌配置：/mcp 可直连，tools/list 返回 200。
	srv := api.New(st, imp, "test", "", HTTPHandler(deps))
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "timeline_day") {
		t.Fatalf("/mcp tools/list 应 200 并返回工具: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 配置 YOULV_TOKEN：/api/* 与 /mcp 需令牌，/api/health 与页面不受影响。
	srv2 := api.New(st, imp, "test", "secret", HTTPHandler(deps))
	hit := func(path, token string) int {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		srv2.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := hit("/mcp", ""); code != http.StatusUnauthorized {
		t.Errorf("无令牌访问 /mcp 应 401，实际 %d", code)
	}
	if code := hit("/mcp?token=secret", ""); code == http.StatusUnauthorized {
		t.Errorf("查询参数带令牌访问 /mcp 不应 401，实际 %d", code)
	}
	if code := hit("/mcp", "secret"); code != http.StatusOK {
		t.Errorf("带令牌访问 /mcp 应 200，实际 %d", code)
	}
	// 探活不受鉴权影响。
	req = httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec = httptest.NewRecorder()
	srv2.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("/api/health 应始终 200，实际 %d", rec.Code)
	}
}

func TestMCPRedactCoords(t *testing.T) {
	d := newTestDeps(t, false)
	d.RedactCoords = true
	ctx := context.Background()
	arrived := time.Date(2026, 10, 26, 10, 0, 0, 0, d.TZ).Unix()
	lat, lon := 30.258, 120.152
	if _, err := d.Imp.CreateVisit(ctx, importer.ManualVisit{
		PlaceName: "西湖", ArrivedAt: arrived, Activity: "游览",
		Lat: &lat, Lon: &lon, City: "杭州",
	}); err != nil {
		t.Fatalf("准备到访数据失败: %v", err)
	}
	cs := connectMCP(t, d)

	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"places_list", map[string]any{}},
		{"place_detail", map[string]any{"id": 1}},
		{"place_visits", map[string]any{"id": 1}},
		{"visit_detail", map[string]any{"id": 1}},
		{"timeline_day", map[string]any{"date": "2026-10-26"}},
		{"map_points", map[string]any{"west": 120.0, "east": 120.3, "south": 30.0, "north": 30.5}},
	} {
		text, isErr := callTool(t, cs, tc.name, tc.args)
		if isErr {
			t.Fatalf("%s 不应报错: %s", tc.name, text)
		}
		if !strings.Contains(text, "30.3") || !strings.Contains(text, "120.2") {
			t.Errorf("%s 应返回脱敏后的坐标 30.3/120.2: %s", tc.name, text)
		}
		if strings.Contains(text, "30.258") || strings.Contains(text, "120.152") {
			t.Errorf("%s 不应泄露精确坐标: %s", tc.name, text)
		}
	}

	rd, err := cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "youlv://day/2026-10-26"})
	if err != nil || len(rd.Contents) == 0 {
		t.Fatalf("读取日资源失败: %v", err)
	}
	body := rd.Contents[0].Text
	if !strings.Contains(body, "30.3") || strings.Contains(body, "30.258") {
		t.Errorf("日资源同样应脱敏: %s", body)
	}

	// 未开启时不得改动任何数值。
	plain := &Deps{}
	b, err := plain.marshal(map[string]any{
		"lat": 30.258, "lat_gcj": 30.26, "lon_raw": 120.152,
		"with_coord": 3, "id": int64(9007199254740993),
	})
	if err != nil {
		t.Fatalf("marshal 失败: %v", err)
	}
	if !strings.Contains(string(b), "30.258") || !strings.Contains(string(b), "9007199254740993") {
		t.Errorf("未开启脱敏不应改动数值: %s", b)
	}

	// 开启脱敏：各类坐标命名统一舍入，非坐标字段与大整数保持不变。
	b, err = d.marshal(map[string]any{
		"lat": 30.258, "lat_gcj": 30.26, "lon_raw": 120.152, "from_lat": -0.04,
		"with_coord": 3, "id": int64(9007199254740993),
	})
	if err != nil {
		t.Fatalf("marshal 失败: %v", err)
	}
	out := string(b)
	if strings.Contains(out, "30.258") || strings.Contains(out, "120.152") {
		t.Errorf("marshal 应隐藏精确坐标: %s", out)
	}
	for _, want := range []string{`"lat": 30.3`, `"lat_gcj": 30.3`, `"lon_raw": 120.2`, `"from_lat": 0`, `"with_coord": 3`, `"id": 9007199254740993`} {
		if !strings.Contains(out, want) {
			t.Errorf("marshal 输出缺少 %s: %s", want, out)
		}
	}
}
