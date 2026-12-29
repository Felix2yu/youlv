package mcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerPrompts 提供两个分析型提示词：月度足迹回顾与一段行程小结。
func (d *Deps) registerPrompts(s *sdkmcp.Server) {
	s.AddPrompt(&sdkmcp.Prompt{
		Name:        "monthly_footprint",
		Title:       "月度足迹回顾",
		Description: "按月汇总到访地点、城市、活动分布与出行时段，写成一段个人足迹回顾",
		Arguments: []*sdkmcp.PromptArgument{
			{Name: "month", Description: "月份，格式 YYYY-MM，例如 2026-10", Required: true},
		},
	}, func(_ context.Context, req *sdkmcp.GetPromptRequest) (*sdkmcp.GetPromptResult, error) {
		month := strings.TrimSpace(req.Params.Arguments["month"])
		if !validMonth(month) {
			return nil, fmt.Errorf("month 需为 YYYY-MM，例如 2026-10")
		}
		return promptResult("月度足迹回顾", fmt.Sprintf(
			"请回顾我在 %s 的足迹，按以下步骤取材并写成自然的中文小结：\n"+
				"1. 调用 timeline_month 获取该月每天的到访数与停留时长；\n"+
				"2. 调用 timeline_range（from=%s-01，to 取该月最后一天）或直接阅读资源 youlv://day/{date}，抽查到访明细里的地点、活动与标签；\n"+
				"3. 必要时调用 stats_cities、stats_activities 与 stats_hourly 补充城市、活动与时段分布。\n"+
				"输出结构：先去过的城市与常去地点，再是活动构成与停留时长，最后挑 2~3 个值得记住的日子。只陈述数据里有的内容，不要编造。", month, month))
	})

	s.AddPrompt(&sdkmcp.Prompt{
		Name:        "trip_summary",
		Title:       "行程小结",
		Description: "按日期区间汇总交通段与到访，生成一段行程小结",
		Arguments: []*sdkmcp.PromptArgument{
			{Name: "from", Description: "起始日期 YYYY-MM-DD", Required: true},
			{Name: "to", Description: "结束日期 YYYY-MM-DD", Required: true},
		},
	}, func(_ context.Context, req *sdkmcp.GetPromptRequest) (*sdkmcp.GetPromptResult, error) {
		from := strings.TrimSpace(req.Params.Arguments["from"])
		to := strings.TrimSpace(req.Params.Arguments["to"])
		if !validDate(from) || !validDate(to) {
			return nil, fmt.Errorf("from 与 to 需为 YYYY-MM-DD")
		}
		if from > to {
			return nil, fmt.Errorf("from 不能晚于 to")
		}
		return promptResult("行程小结", fmt.Sprintf(
			"请整理我 %s 至 %s 的行程：\n"+
				"1. 调用 trips_list（from=%s，to=%s）拿到交通段，按时间顺序串联出发地与目的地；\n"+
				"2. 调用 timeline_range（from=%s，to=%s，limit 视条数调整）补充停留地点、活动与时长；\n"+
				"3. 用 stats_commute 给出这一段的交通方式构成。\n"+
				"输出为按时间顺序的简短行程叙述，标注日期与大致时段，结尾给出总里程感的概括（仅依据交通段方式与时长，不要编造距离）。",
			from, to, from, to, from, to))
	})
}

func promptResult(desc, text string) (*sdkmcp.GetPromptResult, error) {
	return &sdkmcp.GetPromptResult{
		Description: desc,
		Messages: []*sdkmcp.PromptMessage{{
			Role:    "user",
			Content: &sdkmcp.TextContent{Text: text},
		}},
	}, nil
}
