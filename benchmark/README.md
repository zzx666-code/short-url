# 短链接服务压力测试指南

## 一、测试前准备

### 1.1 安装测试工具

```bash
# macOS
brew install wrk hey

# Ubuntu/Debian
sudo apt install wrk
go install github.com/rakyll/hey@latest

# 验证安装
wrk --version
hey -v
```

### 1.2 启动服务

```bash
# 1. 启动依赖服务
# MySQL, Redis, Etcd 需要先启动

# 2. 启动 RPC 服务
cd /Users/zhangzhaoxue/goProject/GoZeroProject/ShortUrlProject/shorturl_service_bushu
go run rpc/shorturl.go -f rpc/etc/shorturl.yaml

# 3. 启动 API 服务
go run api/shorturl.go -f api/etc/shorturl-api.yaml

# 4. 验证服务
curl http://localhost:8888/
```

---

## 二、测试工具使用

### 2.1 wrk 基本用法

```bash
# 基本格式
wrk -t<线程数> -c<连接数> -d<持续时间> <URL>

# 参数说明
-t  线程数（建议不超过 CPU 核心数）
-c  并发连接数
-d  测试持续时间（s/m/h）
--latency  显示延迟统计
--timeout  单个请求超时时间
```

### 2.2 hey 基本用法

```bash
# 基本格式
hey -z <持续时间> -c <并发数> -m <方法> <URL>

# 参数说明
-z    测试持续时间（s/m/h）
-c    并发数
-n    总请求数（与 -z 二选一）
-m    HTTP 方法（GET/POST）
-H    请求头
-d    POST 数据
```

---

## 三、测试场景

### 3.1 场景一：首页访问（简单 GET）

```bash
# 轻度测试
wrk -t4 -c50 -d10s --latency http://localhost:8888/

# 中度测试
wrk -t4 -c100 -d20s --latency http://localhost:8888/

# 高压测试
wrk -t8 -c500 -d30s --latency http://localhost:8888/
```

### 3.2 场景二：短链生成（POST 请求）

```bash
# 使用 hey 发送 POST 请求
hey -z 10s -c 50 -m POST \
  -H "Content-Type: application/json" \
  -d '{"longUrl":"https://example.com/test","expireType":"permanent"}' \
  http://localhost:8888/convert

# 高并发生成
hey -z 30s -c 200 -m POST \
  -H "Content-Type: application/json" \
  -d '{"longUrl":"https://example.com/page?rand='$RANDOM'","expireType":"7d"}' \
  http://localhost:8888/convert
```

### 3.3 场景三：短链查询（动态短链）

```bash
# 先生成一个测试短链
RESPONSE=$(curl -s -X POST http://localhost:8888/convert \
  -H "Content-Type: application/json" \
  -d '{"longUrl":"https://benchmark.com/test","expireType":"permanent"}')

# 提取短链码
SHORT_CODE=$(echo $RESPONSE | grep -o '"shortUrl":"[^"]*"' | cut -d'"' -f4 | rev | cut -d'/' -f1 | rev)
echo "测试短链码: $SHORT_CODE"

# 压测查询接口
wrk -t4 -c100 -d10s --latency "http://localhost:8888/$SHORT_CODE"
```

### 3.4 场景四：混合压力测试

```bash
# 终端1: 持续生成短链
hey -z 60s -c 50 -m POST \
  -H "Content-Type: application/json" \
  -d '{"longUrl":"https://test.com/'$RANDOM'","expireType":"permanent"}' \
  http://localhost:8888/convert

# 终端2: 同时查询短链
wrk -t4 -c100 -d60s --latency http://localhost:8888/
```

---

## 四、一键测试

### 4.1 快速测试

```bash
cd /Users/zhangzhaoxue/goProject/GoZeroProject/ShortUrlProject/shorturl_service_bushu
./benchmark/quick_bench.sh
```

### 4.2 完整测试

```bash
./benchmark/bench.sh http://localhost:8888
```

---

## 五、测试指标解读

### 5.1 核心指标

| 指标 | 含义 | 目标值 |
|------|------|--------|
| **QPS/Requests/sec** | 每秒请求数 | > 10000 |
| **Latency Avg** | 平均延迟 | < 50ms |
| **Latency P99** | 99%请求延迟 | < 100ms |
| **Latency Max** | 最大延迟 | < 500ms |
| **Errors** | 错误率 | < 0.1% |

### 5.2 wrk 输出解读

```
Running 10s test @ http://localhost:8888/
  4 threads and 100 connections
  
  Thread Stats   Avg      Stdev     Max   +/- Stdev
    Latency    15.32ms   12.45ms 150.00ms   75.23%
    Req/Sec     1.65k   250.30     2.10k    68.50%
    
  Latency Distribution
     50%   12.00ms
     75%   18.00ms
     90%   28.00ms
     99%   52.00ms
    
  65890 requests in 10.02s, 1.20GB read
Requests/sec:   6575.42
Transfer/sec:    122.56MB
```

**解读：**
- `Latency Avg`: 平均响应时间 15.32ms ✓
- `Latency P99`: 99% 请求在 52ms 内完成 ✓
- `Requests/sec`: QPS = 6575 (中等压力)
- 错误率：无错误 ✓

### 5.3 hey 输出解读

```
Summary:
  Total:        10.12 secs
  Requests:     5000
  RPS:          494.07
  
Response time histogram:
  0.001 [1]     |
  0.002 [100]   |■■■
  0.005 [2500]  |██████████████
  
Status code distribution:
  [200] 5000 responses
```

---

## 六、性能基准参考

### 6.1 预期性能（单机）

| 场景 | QPS | P99延迟 | 备注 |
|------|-----|---------|------|
| 首页访问 | 20000+ | < 10ms | 纯静态文件 |
| 短链查询（缓存命中） | 15000+ | < 20ms | 布隆过滤器 + Redis |
| 短链查询（缓存未命中） | 5000+ | < 50ms | 需查数据库 |
| 短链生成 | 3000+ | < 30ms | Redis INCR + 写DB |

### 6.2 瓶颈分析

```
请求处理链路：
Client → API Gateway → 业务逻辑 → Redis → MySQL
         ↓
    布隆过滤器(内存)
```

**可能瓶颈：**
1. **数据库连接池耗尽** → 增加 MaxOpenConns
2. **Redis 连接数不足** → 增加 Redis 连接池
3. **布隆过滤器误判** → 调整参数或换用 Redis 版本
4. **CPU 使用率过高** → 水平扩展

---

## 七、监控与调优

### 7.1 监控命令

```bash
# 监控 CPU 和内存
top -pid $(pgrep -f shorturl)

# 监控网络连接
netstat -an | grep 8888 | wc -l

# 监控 MySQL 连接
mysql -e "SHOW STATUS LIKE 'Threads_connected'"

# 监控 Redis
redis-cli info clients
redis-cli info stats
```

### 7.2 常见问题排查

**问题1：QPS 上不去**
```bash
# 检查 GOMAXPROCS
echo $GOMAXPROCS

# 检查文件描述符限制
ulimit -n

# 解决：增加限制
ulimit -n 65535
```

**问题2：延迟突然增加**
```bash
# 检查 GC 压力
curl http://localhost:6060/debug/pprof/

# 检查慢查询
# MySQL slow query log
```

**问题3：错误率上升**
```bash
# 检查服务日志
tail -f api/logs/stat.log

# 检查数据库连接
mysql -e "SHOW PROCESSLIST"
```

---

## 八、测试报告示例

```markdown
# 压力测试报告

## 测试环境
- CPU: Apple M1 (8核)
- 内存: 16GB
- Go: 1.24.1
- Go-Zero: v1.9.0

## 测试结果

### 首页访问
- QPS: 25,000
- P99 延迟: 8ms
- 错误率: 0%

### 短链查询
- QPS: 18,000 (缓存命中)
- P99 延迟: 15ms
- 错误率: 0%

### 短链生成
- QPS: 3,500
- P99 延迟: 45ms
- 错误率: 0%

## 结论
服务性能良好，满足生产环境需求。
```

---

## 九、自动化测试（可选）

### 9.1 定时压测

```bash
# crontab 配置
0 2 * * * /path/to/bench.sh >> /var/log/bench.log 2>&1
```

### 9.2 CI/CD 集成

```yaml
# .github/workflows/benchmark.yml
name: Benchmark
on: [push]
jobs:
  benchmark:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - name: Run Benchmark
        run: |
          ./benchmark/quick_bench.sh
```

---

**创建时间: 2026年3月20日**

---

## 十、性能指标测试（新增）

### 10.1 环境启动

```bash
# 1. 启动 Redis 容器
docker start redis

# 2. 启动 Etcd 容器
docker run -d --name etcd -p 2379:2379 \
  -e ALLOW_NONE_AUTHENTICATION=yes \
  bitnami/etcd:latest

# 3. 启动 RPC 服务
go run rpc/transform/transform.go -f rpc/etc/transform.yaml

# 4. 启动 API 服务
go run api/shorturl.go -f api/etc/shorturl-api.yaml

# 5. 验证 /debug/stats 端点
curl http://localhost:8888/debug/stats
# {"totalRequest":0,"bloomBlocked":0,"dbQuery":0,"cacheHit":0}
```

### 10.2 指标一：DB 无效查询降幅

验证 Bloom Filter + Redis 缓存链路将 DB 无效查询降低约 90%。

```bash
./benchmark/run_metric1.sh
```

**测试流程**：
1. 灌入 10 万条测试数据
2. 基线轮：关闭 Bloom Filter，清空 Redis，跑 20 万请求（50% 无效），记录 DB 查询数 N1
3. 优化轮：开启 Bloom Filter，清空 Redis，跑相同 20 万请求，记录 DB 查询数 N2
4. 计算降幅 = (N1 - N2) / N1

**预期**：降幅 ~90%+（Bloom 拦截 99% 无效请求，sqlc 缓存命中有效请求）

> 脚本会在每轮前提示重启服务（切换 BloomFilterEnabled 配置）。

### 10.3 指标二：QPS / P99 延迟

使用 Go stdlib 自研压测器（`benchmark/loadgen/`），目标 15000 QPS / P99 < 20ms。

```bash
# 先确保有测试数据，然后用短链码 "0" 作为热点
./benchmark/run_metric2.sh 0
```

**三个场景**：
| 场景 | 模式 | 说明 |
|------|------|------|
| A. 缓存命中热点 | `hot` | 压单条已缓存有效短链，测最高 QPS |
| B. 混合 50% 无效 | `mixed` | 50% 有效 + 50% 无效，测真实场景 |
| C. 全无效 | `invalid` | 100% 无效，测 Bloom 拦截能力 |

**单独运行压测器**：
```bash
# 缓存命中热点
go run benchmark/loadgen/main.go -url http://localhost:8888 -mode hot -shortcode 0 -c 200 -d 30s

# 混合 50/50
go run benchmark/loadgen/main.go -url http://localhost:8888 -mode mixed -ratio 0.5 -c 200 -d 30s

# 全无效
go run benchmark/loadgen/main.go -url http://localhost:8888 -mode invalid -c 200 -d 30s

# 固定总请求数（用于指标一）
go run benchmark/loadgen/main.go -url http://localhost:8888 -mode mixed -ratio 0.5 -n 200000 -c 100
```

### 10.4 清理测试数据

```bash
go run benchmark/seed/main.go -mode cleanup
```
