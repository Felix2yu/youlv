# 游履

记录每天到过哪里。自托管的生活足迹应用：把 Rond 导出的 CSV 攒成一份可检索、可回看、可统计的个人足迹档案。

> **数据声明**：本仓库 `testdata/rond-export/` 下的 CSV 是**脱敏合成样本**——地点名、地址、活动、标签均已替换为合成值，坐标经统一平移且保留了原始的坐标系不变式（地点表 = GCJ-02、到访表 = WGS-84），时间整体平移 728 天。仓库内**不含任何真实个人轨迹数据**；你自己的数据请用 `youlv backup` 自行保管。

仿照 iOS 应用 [Rond](https://apps.apple.com/cn/app/rond/id1669903815)（生活足迹 · 旅行日记 · 时间轴）的数据模型与功能设计。

## 功能

- **一键导入 Rond 导出**：地点记录、到访记录、交通记录、天气数据四份 CSV 一起拖进来即可。自动识别文件类型、字段映射、逐行校验；重复数据自动跳过（可反复重导，不会写重）；天气冲突逐组裁决；整批可一键撤销。
- **坐标系自动纠正**：Rond 导出的地点表是 GCJ-02（火星坐标）、到访表是 WGS-84，导入时统一换算到 WGS-84 权威存储，并保留 GCJ-02 副本与原始值供回溯。地图可按两种坐标框架渲染。
- **时间轴**：按天回看到访明细（时段、时长、活动分类、标签、天气），月历热力图总览一个月的出行密度。
- **足迹地图**：默认带在线底图（Leaflet + 高德瓦片，GCJ-02），也可切到不请求任何外部瓦片的纯自绘层。支持缩放、拖拽、按视野范围取点；瓦片源与坐标系都可在设置页改（自建瓦片、天地图等），瓦片加载不出来时会明确提示是哪个源连不上。
- **地点库**：全部到过的地方，按到访次数、最近到访排序；只在别处被提及的地点自动建「仅引用」桩，不混进足迹地图。
- **统计**：时间都花在哪（活动分布）、城市护照、通勤方式、什么时候在外面（星期 × 小时热力图）。

## 快速开始

```bash
# 本地构建（需要 Go、Node 26、pnpm）
./scripts/build.sh
./bin/youlv -addr :8802
# 浏览器打开 http://127.0.0.1:8802
```

### 直接安装

```bash
go install github.com/Felix2yu/youlv/cmd/youlv@latest
youlv -addr :8802
```

模块路径与仓库地址一致（`github.com/Felix2yu/youlv`），`go install` 可直接引用。

### Docker

```bash
docker compose pull && docker compose up -d
```

数据存放在具名卷 `youlv-data`（容器内 `/app/data/youlv.db`，单个 SQLite 文件）。

## 配置

| 环境变量 | 默认 | 说明 |
|---|---|---|
| `YOULV_ADDR` | `:8802` | 监听地址（也可用 `-addr` 参数） |
| `YOULV_DATA_DIR` | `./data` | 数据目录（数据库与导入暂存都在这里） |
| `YOULV_DB` | `<data>/youlv.db` | SQLite 文件路径 |
| `YOULV_TZ` | `Asia/Shanghai` | 时区，决定「今天」的归属与时刻的本地化展示 |
| `YOULV_WEB_DIR` | （空） | 开发时外挂前端产物目录（默认用内嵌产物） |
| `YOULV_TOKEN` | （空） | 访问令牌；设置后 `/api/*`（`/api/health` 除外）与 `/mcp` 需带 `Authorization: Bearer <token>`、`X-Auth-Token` 或 `?token=`，留空不鉴权 |
| `YOULV_MCP_WRITE` | （空） | 设为 `1` 时 MCP 注册写工具（新增/修改/删除到访）；默认只读 |
| `YOULV_MCP_REDACT_COORDS` | （空） | 设为 `1` 时 MCP 工具与资源输出的经纬度统一四舍五入到 1 位小数（约 11 km 粒度），隐藏精确坐标；不影响 REST 接口与写工具入参 |

## MCP 接入

服务在 `/mcp` 暴露 MCP 的 Streamable HTTP 端点（Stateless、JSON 响应），可让 AI 客户端查询个人足迹或在开启写工具后补录到访。设了 `YOULV_TOKEN` 时同样要求令牌（请求头或 `?token=`）。

```json
{
  "mcpServers": {
    "youlv": {
      "type": "http",
      "url": "http://127.0.0.1:8802/mcp",
      "headers": { "Authorization": "Bearer <YOULV_TOKEN>" }
    }
  }
}
```

**只读工具（默认注册，15 个）**

| 工具 | 说明 |
| --- | --- |
| `timeline_day` / `timeline_month` / `timeline_range` | 按天、按月、按区间/关键词/活动/地点查询到访 |
| `places_list` | 地点库列表（支持关键词、城市、来源、排序、仅带坐标） |
| `place_detail` / `place_visits` / `place_stats` | 地点档案、历史到访与地点库概览 |
| `visit_detail` | 单条到访完整档案（解析方式、原始坐标、批次、备注与标签） |
| `stats_overview` | 全局到访/地点/交通/城市/天数与总停留时长 |
| `stats_cities` / `stats_activities` / `stats_commute` / `stats_hourly` | 城市护照、活动分布、通勤方式、星期 × 小时热力 |
| `trips_list` | 交通段列表（按日期区间与交通方式筛选） |
| `map_points` | 经纬度范围内的聚合点位（默认全球，`frame` 可切换 wgs84/gcj02） |

**写工具（`YOULV_MCP_WRITE=1` 时才注册，3 个）**：`visits_create`（新增到访，地点不存在时按坐标新建）、`visit_update`（改备注/活动/标签/离开时间）、`visit_delete`（需 `confirm=true`，否则只返回待删预览）。写侧复用 `internal/importer` 的手动录入逻辑，去重与地点统计回算与界面一致。

**资源**：`youlv://day/{date}`（某天到访清单）、`youlv://stats/cities`（城市护照）。**提示词**：`monthly_footprint`（月度足迹回顾，参数 `month`）、`trip_summary`（行程小结，参数 `from`/`to`）。

**坐标脱敏**：设 `YOULV_MCP_REDACT_COORDS=1` 后，工具与资源中的所有经纬度字段（`lat`/`lon`、`lat_gcj`/`lon_gcj`、`lat_raw`/`lon_raw` 及交通段起终点坐标）统一四舍五入到 1 位小数（约 11 km 粒度），只保留城市/区域级近似位置，不向 AI 客户端输出精确坐标；地点名、备注、时间等其余字段不受影响。写工具入参仍可传入精确坐标用于落库。

## 备份

```bash
youlv backup > youlv-备份.db
```

只读打开数据库，以 `VACUUM INTO` 生成一致性快照写到 stdout，日志走 stderr，不锁库、不影响在线服务。数据文件不存在时报错退出，绝不产出空备份。容器内为 `docker exec youlv /app/youlv backup`。

## 开发

```bash
make dev      # 起 Go 服务（:8802）
cd web && pnpm run dev   # 另开终端，前端热更新（:5173，/api 代理到 8802）
make test     # Go 测试
make lint     # go vet + 前端 typecheck
```

目录结构见 [AGENTS.md](AGENTS.md)。

## License

MIT
