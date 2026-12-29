package mcp

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// 坐标脱敏：YOULV_MCP_REDACT_COORDS=1 时，MCP 工具与资源返回的所有经纬度字段
// 四舍五入到 1 位小数（约 11 km 粒度），只保留城市/区域级别的近似位置，
// 不把精确坐标交给 AI 客户端。输入参数（如 visits_create 的 lat/lon）不受影响。
const coordDecimals = 1

// isCoordKey 判断 JSON key 是否为坐标字段：按键名以下划线分词，任一词为
// lat/lon/lng/latitude/longitude 即视为坐标。覆盖 lat、lon、lat_gcj、lon_raw、
// from_lat、to_lon、lat_wgs84 等命名；with_coord 这类计数字段不会被误判。
func isCoordKey(key string) bool {
	for _, tok := range strings.Split(strings.ToLower(key), "_") {
		switch tok {
		case "lat", "lon", "lng", "latitude", "longitude":
			return true
		}
	}
	return false
}

func roundCoord(f float64) float64 {
	p := math.Pow10(coordDecimals)
	r := math.Round(f*p) / p
	if r == 0 {
		return 0 // 避免 -0 序列化
	}
	return r
}

func formatCoord(f float64) string {
	return strconv.FormatFloat(roundCoord(f), 'f', -1, 64)
}

// redactCoordValue 原地改写已解析为通用 JSON 的值中的坐标字段。
// 使用 json.Number 保留整数精度，避免大整型 ID 走 float64 丢位。
func redactCoordValue(v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, vv := range x {
			if isCoordKey(k) {
				if num, ok := vv.(json.Number); ok {
					if f, err := num.Float64(); err == nil {
						x[k] = json.Number(formatCoord(f))
						continue
					}
				}
			}
			redactCoordValue(vv)
		}
	case []any:
		for _, vv := range x {
			redactCoordValue(vv)
		}
	}
}

// marshal 统一序列化 MCP 输出；开启坐标脱敏时先转成通用 JSON 再改写坐标字段，
// 这样不必为每个领域结构体单独写脱敏逻辑，新增字段也不会漏。
func (d *Deps) marshal(v any) ([]byte, error) {
	if !d.RedactCoords {
		return json.MarshalIndent(v, "", "  ")
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var generic any
	if err := dec.Decode(&generic); err != nil {
		return nil, err
	}
	redactCoordValue(generic)
	return json.MarshalIndent(generic, "", "  ")
}
