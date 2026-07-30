# 短链接服务性能指标测试设计文档

**日期**: 2026-07-29
**作者**: opencode + zhangzhaoxue
**状态**: 已确认，待实现

## 1. 背景与目标

项目 README 要求验证两条核心性能指标：

1. **指标一**：构建 Redis 缓存与 Bloom Filter 查询链路，在 10 万条测试数据、50% 无效请求下，将数据库无效查询降低约 90%。
2. **指标二**：使用 Go stdlib 自研压测器在本机配置下完成压测，达到 15000 QPS，P99 延迟 < 20ms；通过具体措施解决具体瓶颈。

### 代码现状

通过代码审查确认当前查询链路为：

```
请求 -> API Gateway -> ShowLogic.Show()
         ├─ Bloom Filter (内存版, bits-and-blooms/bloom, 容量100万, 误判率1%)
         │   └─ 未命中 -> 直接返回 ErrShortURLNotFound（拦截无效请求）
         └─ 命中 -> ShortUrlModel.FindOneBySurl()
              └─ sqlc.CachedConn (go-zero Redis 行缓存, key: cache:gozero:shortUrlMap:surl:*)
                   ├─ 缓存命中 -> 直接返回
                   └─ 缓存未命中 -> 查 MySQL -> 回填缓存
```

关键文件：
- `api/internal/logic/showlogic.go:45-50` - Bloom Filter 拦截逻辑
- `api/internal/svc/servicecontext.go:47,61-75` - Bloom 初始化（从 DB 加载）
- `api/model/shorturlmapmodel_gen.go:121-139` - sqlc 缓存层 FindOneBySurl
- `api/etc/shorturl-api.yaml` - 配置文件

**结论**：当前已有 Bloom Filter + Redis 缓存链路，但缺少度量手段和对照实验来验证"降低 90%"。

## 2. 方案选型

**选定方案**：埋点计数器 + 双跑对照实验

在代码中加 atomic 计数器，分两轮压测同一批请求：
1. **基线轮**：关闭 Bloom Filter，跑请求集，记录 DB 查询次数 N1
2. **优化轮**：开启 Bloom Filter + sqlc Redis 缓存，跑相同请求集，记录 DB 查询次数 N2
3. **指标计算**：(N1 - N2) / N1 ≈ 90%

**否决方案**：MySQL 旁路统计（SHOW STATUS LIKE 'Com_select'）—— 仍需改代码加 Bloom 开关，且 MySQL 全局计数器会混入其他查询，精度差。

## 3. 整体架构与工作流

### 3.1 三阶段工作流

```
阶段一：环境与数据准备
├─ 1a. 启动依赖：Redis 容器 + 拉取 Etcd 镜像 + 本地 MySQL 建库建表
├─ 1b. 代码改动：加 atomic 计数器 + /debug/stats 端点 + Bloom 开关
└─ 1c. 灌入 10 万条测试数据（Go 脚本批量 INSERT，触发 Bloom 加载）

阶段二：指标一测试（DB 无效查询降低 ~90%）
├─ 2a. 准备请求集：10 万有效短链 + 10 万随机无效短链（50/50）
├─ 2b. 基线轮：关闭 Bloom，清空 Redis，跑请求集，记 DB 查询数 N1
├─ 2c. 优化轮：开启 Bloom + sqlc 缓存，清空 Redis，跑相同请求集，记 DB 查询数 N2
└─ 2d. 计算 (N1-N2)/N1，验证是否 ≈90%

阶段三：指标二测试（15000 QPS, P99<20ms）
├─ 3a. loadgen 压缓存命中场景（单条有效短链 GET，热点）
├─ 3b. loadgen 压混合场景（有效+无效各 50%）
├─ 3c. loadgen 压全无效场景（100% 无效，测 Bloom 拦截能力）
├─ 3d. 记录 QPS / P99 / 错误率，定位瓶颈并调优
└─ 3e. 调优后再跑一轮，对比
```

### 3.2 关键设计决策

- **请求集控制**：Go stdlib 压测器从预生成的 URL 列表随机取，代码内精确控制有效/无效比例
- **计数器粒度**：分别记录 `bloom_blocked`（布隆拦截）、`db_query`（实际打 MySQL）、`total_request`；`cache_hit` 由 `total - bloom_blocked - db_query` 推算
- **Bloom 开关**：配置文件新增 `BloomFilterEnabled bool`，基线轮设 false 时 Show 逻辑跳过 Filter.Test 直接查 model
- **公平性**：每轮测试前 `redis-cli FLUSHDB` 清空缓存，确保冷启动

## 4. 代码改动设计

### 4.1 新增 `api/internal/stats/stats.go` - 计数器

```go
package stats

import "sync/atomic"

var (
	totalRequest int64
	bloomBlocked int64
	dbQuery      int64
)

func IncTotalRequest()   { atomic.AddInt64(&totalRequest, 1) }
func IncBloomBlocked()   { atomic.AddInt64(&bloomBlocked, 1) }
func IncDBQuery()        { atomic.AddInt64(&dbQuery, 1) }
func Reset() {
	atomic.StoreInt64(&totalRequest, 0)
	atomic.StoreInt64(&bloomBlocked, 0)
	atomic.StoreInt64(&dbQuery, 0)
}

type Snapshot struct {
	TotalRequest int64 `json:"totalRequest"`
	BloomBlocked int64 `json:"bloomBlocked"`
	DBQuery      int64 `json:"dbQuery"`
	CacheHit     int64 `json:"cacheHit"` // 推算值
}

func Get() Snapshot {
	t := atomic.LoadInt64(&totalRequest)
	b := atomic.LoadInt64(&bloomBlocked)
	d := atomic.LoadInt64(&dbQuery)
	return Snapshot{
		TotalRequest: t,
		BloomBlocked: b,
		DBQuery:      d,
		CacheHit:     t - b - d,
	}
}
```

### 4.2 改 `api/internal/config/config.go` - 加开关

```go
type Config struct {
    // ... 原有字段
    BloomFilterEnabled bool `json:",default=true"`
}
```

### 4.3 改 `api/internal/svc/servicecontext.go` - 支持 Bloom 关闭

```go
func NewServiceContext(c config.Config) *ServiceContext {
    // ...
    var filter *bloom.BloomFilter
    if c.BloomFilterEnabled {
        filter = loadDataToBloomFilter(c) // 从 DB 加载
    } else {
        filter = nil // 基线轮不加载；showlogic 中通过 BloomFilterEnabled 开关跳过 Filter.Test
    }
    // ...
}
```

### 4.4 改 `api/internal/logic/showlogic.go` - 埋点 + 开关

```go
func (l *ShowLogic) Show(req *types.ShowRequset) (resp *types.ShowResponse, err error) {
    stats.IncTotalRequest()

    if l.svcCtx.Config.BloomFilterEnabled {
        isExist := l.svcCtx.Filter.Test([]byte(req.ShortUrl))
        if !isExist {
            stats.IncBloomBlocked()
            return nil, ErrShortURLNotFound
        }
    }

    u, err := l.svcCtx.ShortUrlModel.FindOneBySurl(l.ctx, sql.NullString{Valid: true, String: req.ShortUrl})
    // ... 原有状态检查逻辑不变
}
```

### 4.5 改 `api/model/shorturlmapmodel.go` - DB 查询埋点

在 `customShortUrlMapModel` 上新增包装方法，覆盖 `FindOneBySurl`，在 sqlc 的 DB 查询 callback 内埋点：

```go
func (m *customShortUrlMapModel) FindOneBySurlWithStats(ctx context.Context, surl sql.NullString) (*ShortUrlMap, error) {
    gozeroShortUrlMapSurlKey := fmt.Sprintf("%s%v", cacheGozeroShortUrlMapSurlPrefix, surl)
    var resp ShortUrlMap
    err := m.QueryRowIndexCtx(ctx, &resp, gozeroShortUrlMapSurlKey, m.formatPrimary,
        func(ctx context.Context, conn sqlx.SqlConn, v any) (i any, e error) {
            stats.IncDBQuery() // 只在真正查 DB 时计数
            query := fmt.Sprintf("select %s from %s where `surl` = ? limit 1", shortUrlMapRows, m.table)
            if err := conn.QueryRowCtx(ctx, &resp, query, surl); err != nil {
                return nil, err
            }
            return resp.Id, nil
        }, m.queryPrimary)
    // ...
}
```

### 4.6 新增 `/debug/stats` 端点

`api/internal/handler/debughandler.go`：
```go
func DebugStatsHandler(serverCtx *svc.ServiceContext) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        json.NewEncoder(w).Encode(stats.Get())
    }
}
```

`routes.go` 新增路由：
```go
server.AddRoutes([]rest.Route{
    {Method: http.MethodGet, Path: "/debug/stats", Handler: DebugStatsHandler(serverCtx)},
})
```

### 4.7 配置文件改动

`api/etc/shorturl-api.yaml` 新增：
```yaml
BloomFilterEnabled: true
```

## 5. 测试数据准备

### 5.1 灌入 10 万条数据

新增 `benchmark/seed/main.go`：
- 直接连 MySQL，批量 INSERT 10 万条记录
- 短链码：62 进制编码 `0..999999`（`0` 到 `4q91`，1-4 位短码）
- 长链接：`https://example.com/page/<i>`
- MD5：用 `api/pkg.Sum` 计算
- `expire_at = NULL`（永久有效），`status = 1`（启用）
- 批量大小 1000 条/批，预计 < 30 秒
- 灌完后重启服务（Bloom 在启动时从 DB 加载）

### 5.2 生成请求集

新增 `benchmark/seed/gen_urls.go`：
- `valid_urls.txt`：10 万条，从 DB 已有短链码随机采样
- `invalid_urls.txt`：10 万条，生成 DB 中不存在的随机短码（8-10 位随机字母数字，避开 1-4 位有效短码空间）

### 5.3 请求集加载

loadgen 压测器启动时直接读取 `valid_urls.txt` 和 `invalid_urls.txt` 到内存 slice，在 Go 代码内控制比例，无需 lua 脚本。请求生成逻辑见 §7.1 loadgen 设计。

### 5.4 数据清理

`benchmark/seed/cleanup.go`：`DELETE FROM short_url_map WHERE lurl LIKE 'https://example.com/page/%'`

## 6. 指标一测试流程

### 6.1 步骤

```
步骤 1：确保 10 万条数据已灌入，服务已加载 Bloom Filter
步骤 2：curl /debug/stats 记录初始值 S0

步骤 3：基线轮（关闭 Bloom Filter）
  ├─ 配置 BloomFilterEnabled: false，重启服务
  ├─ redis-cli FLUSHDB（清空缓存，冷启动）
  ├─ loadgen 跑 20 万请求：go run benchmark/loadgen/main.go -mode mixed -ratio 0.5 -n 200000
  ├─ curl /debug/stats 记录值 S1
  └─ 基线 DB 查询数 N1 = S1.dbQuery - S0.dbQuery

步骤 4：优化轮（开启 Bloom Filter + sqlc 缓存）
  ├─ 配置 BloomFilterEnabled: true，重启服务
  ├─ redis-cli FLUSHDB（清空缓存，冷启动）
  ├─ loadgen 跑同样 20 万请求
  ├─ curl /debug/stats 记录值 S2
  └─ 优化 DB 查询数 N2 = S2.dbQuery - S1.dbQuery

步骤 5：计算降幅 = (N1 - N2) / N1
```

### 6.2 预期数值

| 轮次 | Bloom | 无效请求处理 | 有效请求处理 | DB 查询数 |
|------|-------|-------------|-------------|----------|
| 基线 | 关闭 | 全部查 DB（缓存存不住不存在的 key） | 首次查 DB 后缓存 | N1 ≈ 20 万 |
| 优化 | 开启 | 99% 被 Bloom 拦截，1% 误判查 DB | 首次查 DB 后缓存 | N2 ≈ 1000-2000 |

降幅 ≈ (200000 - 1500) / 200000 ≈ 99%，满足"降低约 90%"。

## 7. 指标二测试流程

### 7.1 压测工具：Go stdlib 自研 loadgen

不依赖 wrk/hey，用 Go 标准库（`net/http` + `sync` + `time`）编写压测器 `benchmark/loadgen/`，原生 Windows 可运行，与 `/debug/stats` 端点直接联动。

**核心设计**：
- **并发模型**：N 个 goroutine（`sync.WaitGroup` 协调），每 goroutine 循环发请求直到达到持续时长或总请求数
- **http.Client 配置**：`Transport.MaxIdleConnsPerHost = 并发数`，避免默认 2 导致连接复用不足拖低 QPS
- **延迟采集**：每请求 `time.Since()` 记入 slice，压测结束后排序取 P50/P90/P99
- **请求比例**：代码内控制，`rand < ratio` 则发有效 URL，否则发无效 URL，比 lua 脚本更精准
- **统计联动**：压测前后各调一次 `/debug/stats`，自动算差值
- **输出**：直接生成 markdown 报告写入 `benchmark/results/`

**调用方式**：
```bash
# 场景 A：缓存命中热点（100% 有效，单条短链）
go run benchmark/loadgen/main.go -url http://localhost:8888 -c 200 -d 30s -mode hot -shortcode <code>

# 场景 B：混合 50/50
go run benchmark/loadgen/main.go -url http://localhost:8888 -c 200 -d 30s -mode mixed -ratio 0.5

# 场景 C：全无效
go run benchmark/loadgen/main.go -url http://localhost:8888 -c 200 -d 30s -mode invalid
```

参数说明：`-c` 并发数，`-d` 持续时长，`-mode` 请求模式，`-ratio` 有效请求比例，`-shortcode` 热点短链码。

### 7.2 测试场景

| 场景 | 目的 | 模式 | 参数 |
|------|------|------|------|
| A. 缓存命中热点 | 测最高 QPS 上限 | `hot` | `-c 200 -d 30s`，压单条已缓存有效短链 |
| B. 混合 50% 无效 | 测真实场景 | `mixed` | `-c 200 -d 30s -ratio 0.5` |
| C. 全无效请求 | 测 Bloom 拦截能力 | `invalid` | `-c 200 -d 30s` |

### 7.3 瓶颈识别与调优

| 瓶颈现象 | 调优措施 | 验证方式 |
|---------|---------|---------|
| QPS 上不去，CPU 不高 | 增加并发数；检查 GOMAXPROCS | `go env GOMAXPROCS` |
| P99 飙高，Redis 延迟大 | 增大 go-zero Redis 连接池 | `redis-cli info clients` |
| 偶发超时，MySQL 连接耗尽 | 增大 MySQL MaxOpenConns | `SHOW STATUS LIKE 'Threads_connected'` |
| P99 抖动大，GC 压力 | `GOGC=200`；pprof 分析 | `curl /debug/pprof/heap` |
| 文件描述符不足 | Windows 无 ulimit 限制，无需处理 | - |

### 7.4 机器配置记录

压测报告记录：CPU 型号/核心数、内存大小、OS、Go 版本、依赖运行方式。loadgen 自带 `-report-env` 自动采集本机配置写入报告。

## 8. 文件清单

### 8.1 新增文件

```
benchmark/
├── seed/
│   ├── main.go          # 灌入 10 万条数据
│   ├── gen_urls.go      # 生成请求集文件
│   └── cleanup.go       # 清理测试数据
├── loadgen/
│   └── main.go          # Go stdlib 自研压测器（并发/延迟/比例/报告）
├── run_metric1.sh       # 指标一：DB 查询降幅测试一键脚本
├── run_metric2.sh       # 指标二：QPS/P99 压测一键脚本
└── results/             # 测试结果输出目录

api/internal/stats/
└── stats.go             # atomic 计数器

api/internal/handler/
└── debughandler.go      # /debug/stats 端点
```

### 8.2 修改文件

```
api/internal/config/config.go              # +BloomFilterEnabled 字段
api/internal/logic/showlogic.go            # +埋点 +Bloom 开关
api/internal/svc/servicecontext.go         # +Bloom 开关逻辑
api/internal/model/shorturlmapmodel.go     # +FindOneBySurlWithStats
api/internal/handler/routes.go             # +/debug/stats 路由
api/etc/shorturl-api.yaml                  # +BloomFilterEnabled 配置项
```

### 8.3 交付物

1. 代码改动（可逆）
2. `benchmark/results/metric1_db_reduction_<timestamp>.md` - DB 查询降幅报告
3. `benchmark/results/metric2_qps_latency_<timestamp>.md` - QPS/P99 压测报告
4. `run_metric1.sh`、`run_metric2.sh` - 一键复现脚本
5. `benchmark/loadgen/` - Go stdlib 自研压测器，零外部依赖

## 9. 环境准备

### 9.1 依赖状态

| 组件 | 现状 | 操作 |
|------|------|------|
| MySQL | 本地已安装 | 建库建表（README 已有 DDL） |
| Redis | Docker 镜像已存在（容器名 `redis`） | `docker start redis` |
| Etcd | 未安装 | `docker pull bitnami/etcd` + 启动 |
| 压测工具 | 无需安装 | Go stdlib 自研，`go run benchmark/loadgen/main.go` 即可 |

### 9.2 注意事项

- 压测器用 Go stdlib 编写，Windows 原生运行，无需 WSL2/wrk/hey
- `loadDataToBloomFilter` 在启动时全表扫描，10 万条约 1-2 秒，可接受
- loadgen 的 `http.Client.Transport.MaxIdleConnsPerHost` 必须设为并发数，否则默认 2 会拖低 QPS

## 10. 报告模板

### 指标一报告

```markdown
# DB 无效查询降幅测试报告

## 测试环境
- 数据量：10 万条短链
- 请求集：20 万（10 万有效 + 10 万无效，50/50）
- 缓存状态：每轮清空 Redis，冷启动

## 结果
| 轮次 | Bloom | DB 查询数 | 拦截数 | 缓存命中 |
|------|-------|----------|--------|---------|
| 基线 | 关闭  | N1       | 0      | -       |
| 优化 | 开启  | N2       | X      | Y       |

DB 无效查询降低：(N1-N2)/N1 = Z% [✓/✗] 达成 ~90% 目标
```

### 指标二报告

```markdown
# QPS / P99 延迟压测报告

## 测试环境
- 机器：CPU X核 / 内存 YG / OS
- 工具：Go stdlib loadgen (-c 200 -d 30s)

## 结果
| 场景 | QPS | P99 | Avg | 错误率 |
|------|-----|-----|-----|--------|
| 缓存命中 | ? | ?ms | ?ms | 0% |
| 混合50% | ? | ?ms | ?ms | 0% |
| 全无效 | ? | ?ms | ?ms | 0% |

## 瓶颈与调优
- 瓶颈：[具体瓶颈]
- 措施：[具体措施]
- 调优后：QPS ? -> ?，P99 ?ms -> ?ms
```
