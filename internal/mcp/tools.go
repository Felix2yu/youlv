package mcp

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Felix2yu/youlv/internal/importer"
	"github.com/Felix2yu/youlv/internal/store"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerTools 注册只读查询工具；写工具在 Write 开启时追加注册。
func (d *Deps) registerTools(s *sdkmcp.Server) {
	addTool(d, s, &sdkmcp.Tool{
		Name:        "timeline_day",
		Description: "按天查看到访明细（时段、时长、活动、标签、天气）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.timelineDay)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "timeline_month",
		Description: "按月查看每天的到访数、停留时长与去过的地点数（日历热力图数据）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.timelineMonth)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "timeline_range",
		Description: "按日期区间与关键词/活动/地点筛选到访，支持分页",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.timelineRange)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "places_list",
		Description: "列出地点库，支持按名称/城市/来源筛选与排序",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.placesList)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "place_detail",
		Description: "查看单个地点的完整档案（地址、坐标、到访次数、最近到访）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.placeDetail)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "place_visits",
		Description: "列出某个地点的历史到访记录",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.placeVisits)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "place_stats",
		Description: "地点库概览：总数、有/无坐标、仅引用桩数量、来源分布与头部城市",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.placeStats)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "visit_detail",
		Description: "查看单条到访的完整档案（解析方式、原始坐标、所属批次、备注与标签）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.visitDetail)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "stats_overview",
		Description: "全局概览：到访/地点/交通/城市/天数、总停留时长与首末日期",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.statsOverview)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "stats_cities",
		Description: "城市护照：按城市汇总地点数、到访次数、停留时长与首次到访时间",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.statsCities)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "stats_activities",
		Description: "活动分布：各活动的到访次数与停留时长，可按日期区间过滤",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.statsActivities)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "stats_commute",
		Description: "通勤方式分布：各交通方式的段数与总时长",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.statsCommute)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "stats_hourly",
		Description: "出行时段分布：星期 × 小时的到访次数热力图数据",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.statsHourly)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "trips_list",
		Description: "列出交通段，支持日期区间与交通方式筛选",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.tripsList)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "map_points",
		Description: "返回经纬度范围内的聚合点位（默认全球），用于在地图上查看足迹",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, d.mapPoints)

	if !d.Write {
		return
	}

	writeNote := "【写操作】需要服务端开启 YOULV_MCP_WRITE=1"
	addTool(d, s, &sdkmcp.Tool{
		Name:        "visits_create",
		Description: "手动新增一条到访（地点不存在时按给定坐标新建）。" + writeNote,
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false)},
	}, d.visitsCreate)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "visit_update",
		Description: "修改一条到访的备注、活动、标签或离开时间。" + writeNote,
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false)},
	}, d.visitUpdate)

	addTool(d, s, &sdkmcp.Tool{
		Name:        "visit_delete",
		Description: "删除一条到访。必须先传 confirm=true 才会执行，否则只返回待删记录预览。" + writeNote,
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true)},
	}, d.visitDelete)
}

// ---------- 只读工具入参 ----------

type dayIn struct {
	Date  string `json:"date" jsonschema:"本地日期，格式 YYYY-MM-DD，例如 2026-10-26"`
	Frame string `json:"frame,omitempty" jsonschema:"坐标返回用的坐标系：wgs84（默认）或 gcj02"`
}

type monthIn struct {
	Month string `json:"month" jsonschema:"月份，格式 YYYY-MM，例如 2026-10"`
}

type rangeIn struct {
	From     string `json:"from,omitempty" jsonschema:"起始日期 YYYY-MM-DD（含）"`
	To       string `json:"to,omitempty" jsonschema:"结束日期 YYYY-MM-DD（含）"`
	Q        string `json:"q,omitempty" jsonschema:"关键词，匹配地点名、备注或标签"`
	Activity string `json:"activity,omitempty" jsonschema:"活动名，精确匹配"`
	PlaceID  int64  `json:"place_id,omitempty" jsonschema:"地点 ID，只看该地点的到访"`
	Limit    int    `json:"limit,omitempty" jsonschema:"每页条数，默认 100，最大 1000"`
	Offset   int    `json:"offset,omitempty" jsonschema:"偏移量"`
	Frame    string `json:"frame,omitempty" jsonschema:"坐标系：wgs84（默认）或 gcj02"`
}

type placesIn struct {
	Q        string `json:"q,omitempty" jsonschema:"按名称或城市关键词搜索"`
	City     string `json:"city,omitempty" jsonschema:"城市精确匹配"`
	Origin   string `json:"origin,omitempty" jsonschema:"来源筛选，如 rond 或 manual"`
	Sort     string `json:"sort,omitempty" jsonschema:"排序：空（按到访次数）、name 或 recent"`
	HasCoord bool   `json:"has_coord,omitempty" jsonschema:"只返回带坐标的地点"`
	Limit    int    `json:"limit,omitempty" jsonschema:"每页条数，默认 100，最大 1000"`
	Offset   int    `json:"offset,omitempty" jsonschema:"偏移量"`
}

type placeIDIn struct {
	ID    int64  `json:"id" jsonschema:"地点 ID"`
	Frame string `json:"frame,omitempty" jsonschema:"坐标系：wgs84（默认）或 gcj02"`
}

type placeVisitsIn struct {
	ID     int64  `json:"id" jsonschema:"地点 ID"`
	Limit  int    `json:"limit,omitempty" jsonschema:"条数，默认 50，最大 200"`
	Offset int    `json:"offset,omitempty" jsonschema:"偏移量"`
	Frame  string `json:"frame,omitempty" jsonschema:"坐标系：wgs84（默认）或 gcj02"`
}

type placeStatsIn struct {
	City   string `json:"city,omitempty" jsonschema:"只统计该城市"`
	Origin string `json:"origin,omitempty" jsonschema:"只统计该来源，如 rond 或 manual"`
}

type visitIDIn struct {
	ID    int64  `json:"id" jsonschema:"到访 ID"`
	Frame string `json:"frame,omitempty" jsonschema:"坐标系：wgs84（默认）或 gcj02"`
}

type activitiesIn struct {
	From string `json:"from,omitempty" jsonschema:"起始日期 YYYY-MM-DD（含）"`
	To   string `json:"to,omitempty" jsonschema:"结束日期 YYYY-MM-DD（含）"`
}

type tripsIn struct {
	From   string `json:"from,omitempty" jsonschema:"起始日期 YYYY-MM-DD（含）"`
	To     string `json:"to,omitempty" jsonschema:"结束日期 YYYY-MM-DD（含）"`
	Mode   string `json:"mode,omitempty" jsonschema:"交通方式，如 walk / drive / transit"`
	Limit  int    `json:"limit,omitempty" jsonschema:"每页条数，默认 100，最大 1000"`
	Offset int    `json:"offset,omitempty" jsonschema:"偏移量"`
}

type mapPointsIn struct {
	West  *float64 `json:"west,omitempty" jsonschema:"西边界经度，默认 -180"`
	South *float64 `json:"south,omitempty" jsonschema:"南边界纬度，默认 -90"`
	East  *float64 `json:"east,omitempty" jsonschema:"东边界经度，默认 180"`
	North *float64 `json:"north,omitempty" jsonschema:"北边界纬度，默认 90"`
	Frame string   `json:"frame,omitempty" jsonschema:"bbox 与返回点位所在坐标系：wgs84（默认）或 gcj02"`
}

// ---------- 只读工具实现 ----------

func (d *Deps) timelineDay(ctx context.Context, in dayIn) (any, error) {
	if !validDate(in.Date) {
		return nil, errors.New("date 需为 YYYY-MM-DD，例如 2026-10-26")
	}
	frame, err := normFrame(in.Frame)
	if err != nil {
		return nil, err
	}
	list, err := d.Store.TimelineDay(ctx, in.Date, frame)
	if err != nil {
		return nil, err
	}
	return map[string]any{"date": in.Date, "items": nonNil(list)}, nil
}

func (d *Deps) timelineMonth(ctx context.Context, in monthIn) (any, error) {
	if !validMonth(in.Month) {
		return nil, errors.New("month 需为 YYYY-MM，例如 2026-10")
	}
	days, err := d.Store.TimelineMonth(ctx, in.Month)
	if err != nil {
		return nil, err
	}
	return map[string]any{"month": in.Month, "days": nonNil(days)}, nil
}

func (d *Deps) timelineRange(ctx context.Context, in rangeIn) (any, error) {
	if in.From != "" && !validDate(in.From) {
		return nil, errors.New("from 需为 YYYY-MM-DD")
	}
	if in.To != "" && !validDate(in.To) {
		return nil, errors.New("to 需为 YYYY-MM-DD")
	}
	frame, err := normFrame(in.Frame)
	if err != nil {
		return nil, err
	}
	list, total, err := d.Store.TimelineRange(ctx, store.TimelineFilter{
		From: in.From, To: in.To, Q: in.Q, Activity: in.Activity,
		PlaceID: in.PlaceID,
		Limit:   clampLimit(in.Limit, 100, 1000),
		Offset:  clampOffset(in.Offset),
	}, frame)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": nonNil(list), "total": total}, nil
}

func (d *Deps) placesList(ctx context.Context, in placesIn) (any, error) {
	list, total, err := d.Store.Places(ctx, store.PlaceFilter{
		Q: in.Q, City: in.City, Origin: in.Origin, Sort: in.Sort,
		HasCoord: in.HasCoord,
		Limit:    clampLimit(in.Limit, 100, 1000), Offset: clampOffset(in.Offset),
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": nonNil(list), "total": total}, nil
}

func (d *Deps) placeDetail(ctx context.Context, in placeIDIn) (any, error) {
	if in.ID <= 0 {
		return nil, errors.New("id 需为正整数")
	}
	frame, err := normFrame(in.Frame)
	if err != nil {
		return nil, err
	}
	det, err := d.Store.PlaceDetail(ctx, in.ID, frame)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("地点 %d 不存在", in.ID)
		}
		return nil, err
	}
	return det, nil
}

func (d *Deps) placeVisits(ctx context.Context, in placeVisitsIn) (any, error) {
	if in.ID <= 0 {
		return nil, errors.New("id 需为正整数")
	}
	frame, err := normFrame(in.Frame)
	if err != nil {
		return nil, err
	}
	list, err := d.Store.PlaceVisits(ctx, in.ID, clampLimit(in.Limit, 50, 200), clampOffset(in.Offset), frame)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": nonNil(list)}, nil
}

func (d *Deps) placeStats(ctx context.Context, in placeStatsIn) (any, error) {
	st, err := d.Store.PlaceStats(ctx, in.City, in.Origin)
	if err != nil {
		return nil, err
	}
	return st, nil
}

func (d *Deps) visitDetail(ctx context.Context, in visitIDIn) (any, error) {
	if in.ID <= 0 {
		return nil, errors.New("id 需为正整数")
	}
	frame, err := normFrame(in.Frame)
	if err != nil {
		return nil, err
	}
	det, err := d.Store.Visit(ctx, in.ID, frame)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("到访 %d 不存在", in.ID)
		}
		return nil, err
	}
	return det, nil
}

func (d *Deps) statsOverview(ctx context.Context, _ struct{}) (any, error) {
	m, err := d.Store.Meta(ctx)
	if err != nil {
		return nil, err
	}
	var totalDur, days sql.NullInt64
	if err := d.Store.DB.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(duration_s),0), COUNT(DISTINCT local_date) FROM visits`).
		Scan(&totalDur, &days); err != nil {
		return nil, err
	}
	return map[string]any{
		"visits": m.Visits, "places": m.Places, "trips": m.Trips,
		"cities": m.Cities, "days": days.Int64,
		"total_duration_s": totalDur.Int64,
		"first_date":       m.FirstDate, "last_date": m.LastDate,
	}, nil
}

func (d *Deps) statsCities(ctx context.Context, _ struct{}) (any, error) {
	list, err := d.Store.StatsCities(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": nonNil(list)}, nil
}

func (d *Deps) statsActivities(ctx context.Context, in activitiesIn) (any, error) {
	if in.From != "" && !validDate(in.From) {
		return nil, errors.New("from 需为 YYYY-MM-DD")
	}
	if in.To != "" && !validDate(in.To) {
		return nil, errors.New("to 需为 YYYY-MM-DD")
	}
	list, err := d.Store.StatsActivities(ctx, in.From, in.To)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": nonNil(list)}, nil
}

func (d *Deps) statsCommute(ctx context.Context, _ struct{}) (any, error) {
	list, err := d.Store.StatsCommute(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": nonNil(list)}, nil
}

func (d *Deps) statsHourly(ctx context.Context, _ struct{}) (any, error) {
	list, err := d.Store.StatsHourly(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": nonNil(list)}, nil
}

func (d *Deps) tripsList(ctx context.Context, in tripsIn) (any, error) {
	if in.From != "" && !validDate(in.From) {
		return nil, errors.New("from 需为 YYYY-MM-DD")
	}
	if in.To != "" && !validDate(in.To) {
		return nil, errors.New("to 需为 YYYY-MM-DD")
	}
	list, total, err := d.Store.Trips(ctx, store.TripFilter{
		From: in.From, To: in.To, Mode: in.Mode,
		Limit: clampLimit(in.Limit, 100, 1000), Offset: clampOffset(in.Offset),
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": nonNil(list), "total": total}, nil
}

func (d *Deps) mapPoints(ctx context.Context, in mapPointsIn) (any, error) {
	west, south, east, north := -180.0, -90.0, 180.0, 90.0
	if in.West != nil {
		west = *in.West
	}
	if in.South != nil {
		south = *in.South
	}
	if in.East != nil {
		east = *in.East
	}
	if in.North != nil {
		north = *in.North
	}
	if west < -180 || west > 180 || east < -180 || east > 180 {
		return nil, errors.New("west/east 需在 -180 到 180 之间")
	}
	if south < -90 || south > 90 || north < -90 || north > 90 {
		return nil, errors.New("south/north 需在 -90 到 90 之间")
	}
	if west > east {
		return nil, errors.New("west 不能大于 east")
	}
	if south > north {
		return nil, errors.New("south 不能大于 north")
	}
	frame, err := normFrame(in.Frame)
	if err != nil {
		return nil, err
	}
	list, err := d.Store.MapPoints(ctx, store.BBox{West: west, South: south, East: east, North: north}, frame)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": nonNil(list)}, nil
}

// ---------- 写工具（YOULV_MCP_WRITE=1 时注册） ----------

type visitsCreateIn struct {
	PlaceName  string   `json:"place_name,omitempty" jsonschema:"地点名；已存在则复用，不存在则新建"`
	PlaceID    int64    `json:"place_id,omitempty" jsonschema:"已有地点 ID，给定时优先按 ID 定位"`
	ArrivedAt  int64    `json:"arrived_at" jsonschema:"抵达时刻的 unix 秒"`
	DepartedAt *int64   `json:"departed_at,omitempty" jsonschema:"离开时刻的 unix 秒，可省略"`
	Activity   string   `json:"activity,omitempty" jsonschema:"活动名"`
	Note       string   `json:"note,omitempty" jsonschema:"备注"`
	Tags       []string `json:"tags,omitempty" jsonschema:"标签列表"`
	Lat        *float64 `json:"lat,omitempty" jsonschema:"新建地点时的 WGS-84 纬度"`
	Lon        *float64 `json:"lon,omitempty" jsonschema:"新建地点时的 WGS-84 经度"`
	City       string   `json:"city,omitempty" jsonschema:"城市名，新建地点时使用"`
}

func (d *Deps) visitsCreate(ctx context.Context, in visitsCreateIn) (any, error) {
	res, err := d.Imp.CreateVisit(ctx, importer.ManualVisit{
		PlaceName: in.PlaceName, PlaceID: in.PlaceID,
		ArrivedAt: in.ArrivedAt, DepartedAt: in.DepartedAt,
		Activity: in.Activity, Note: in.Note, Tags: in.Tags,
		Lat: in.Lat, Lon: in.Lon, City: in.City,
	})
	if err != nil {
		return nil, errText(err)
	}
	return res, nil
}

type visitUpdateIn struct {
	ID         int64    `json:"id" jsonschema:"到访 ID"`
	Note       *string  `json:"note,omitempty" jsonschema:"新备注"`
	Activity   *string  `json:"activity,omitempty" jsonschema:"新活动名"`
	Tags       []string `json:"tags,omitempty" jsonschema:"新标签列表，传入即整体替换；传空数组表示清空"`
	DepartedAt *int64   `json:"departed_at,omitempty" jsonschema:"新的离开时刻（unix 秒）"`
}

func (d *Deps) visitUpdate(ctx context.Context, in visitUpdateIn) (any, error) {
	if in.ID <= 0 {
		return nil, errors.New("id 需为正整数")
	}
	patch := importer.VisitPatch{Note: in.Note, Activity: in.Activity, DepartedAt: in.DepartedAt}
	if in.Tags != nil {
		tags := in.Tags
		patch.Tags = &tags
	}
	if patch.Note == nil && patch.Activity == nil && patch.Tags == nil && patch.DepartedAt == nil {
		return nil, errors.New("至少需要提供 note、activity、tags、departed_at 之一")
	}
	if err := d.Imp.UpdateVisit(ctx, in.ID, patch); err != nil {
		return nil, errText(err)
	}
	det, err := d.Store.Visit(ctx, in.ID, "wgs84")
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, errors.New("到访不存在")
		}
		return nil, err
	}
	return det, nil
}

type visitDeleteIn struct {
	ID      int64 `json:"id" jsonschema:"到访 ID"`
	Confirm bool  `json:"confirm,omitempty" jsonschema:"确认删除；不传或为 false 时只返回待删记录预览"`
}

func (d *Deps) visitDelete(ctx context.Context, in visitDeleteIn) (any, error) {
	if in.ID <= 0 {
		return nil, errors.New("id 需为正整数")
	}
	if !in.Confirm {
		det, err := d.Store.Visit(ctx, in.ID, "wgs84")
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, errors.New("到访不存在")
			}
			return nil, err
		}
		return map[string]any{
			"dryRun":  true,
			"message": "未执行删除：确认要删除下面这条到访后，带 confirm=true 再次调用 visit_delete",
			"visit":   det,
		}, nil
	}
	if err := d.Imp.DeleteVisit(ctx, in.ID); err != nil {
		return nil, errText(err)
	}
	return map[string]any{"deleted": true, "id": in.ID}, nil
}
