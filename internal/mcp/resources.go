package mcp

import (
	"context"
	"strings"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerResources 暴露两个只读资源：某天的到访清单与城市护照统计。
func (d *Deps) registerResources(s *sdkmcp.Server) {
	s.AddResource(&sdkmcp.Resource{
		URI:         "youlv://stats/cities",
		Name:        "stats_cities",
		Title:       "城市护照",
		Description: "按城市聚合的到访次数、地点数、停留时长与首次到访时间",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		list, err := d.Store.StatsCities(ctx)
		if err != nil {
			return nil, err
		}
		return d.jsonResource(req.Params.URI, map[string]any{"items": nonNil(list)})
	})

	s.AddResourceTemplate(&sdkmcp.ResourceTemplate{
		URITemplate: "youlv://day/{date}",
		Name:        "day",
		Title:       "某天到访清单",
		Description: "指定日期（YYYY-MM-DD）的到访明细，与 timeline_day 工具同口径",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		date := strings.TrimPrefix(req.Params.URI, "youlv://day/")
		if !validDate(date) {
			return nil, sdkmcp.ResourceNotFoundError(req.Params.URI)
		}
		list, err := d.Store.TimelineDay(ctx, date, "wgs84")
		if err != nil {
			return nil, err
		}
		return d.jsonResource(req.Params.URI, map[string]any{
			"date":  date,
			"items": nonNil(list),
		})
	})
}

func (d *Deps) jsonResource(uri string, v any) (*sdkmcp.ReadResourceResult, error) {
	b, err := d.marshal(v)
	if err != nil {
		return nil, err
	}
	return &sdkmcp.ReadResourceResult{
		Contents: []*sdkmcp.ResourceContents{{
			URI: uri, MIMEType: "application/json", Text: string(b),
		}},
	}, nil
}
