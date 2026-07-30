#!/bin/bash
# 指标一：DB 无效查询降幅测试
# 用法: ./benchmark/run_metric1.sh
set -e

BASE_URL="http://localhost:8888"
DSN="root:123456@tcp(127.0.0.1:3306)/gozero?parseTime=true"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
REPORT="benchmark/results/metric1_db_reduction_${TIMESTAMP}.md"

mkdir -p benchmark/results

echo "=========================================="
echo "  指标一：DB 无效查询降幅测试"
echo "=========================================="

# Step 1: 灌数据
echo "[1/6] 灌入 10 万条测试数据..."
go run benchmark/seed/main.go -dsn "$DSN" -mode seed -count 100000

# Step 2: 基线轮（关闭 Bloom）
echo "[2/6] 基线轮：关闭 Bloom Filter..."
sed -i 's/BloomFilterEnabled: true/BloomFilterEnabled: false/' api/etc/shorturl-api.yaml
echo "  请重启 API 服务后按回车继续..."
read -p "  服务已重启? (回车继续): "

echo "  清空 Redis 缓存..."
redis-cli FLUSHDB
echo "  重置计数器..."
curl -s -X POST "$BASE_URL/debug/reset"

echo "  运行基线压测 (20万请求, 50/50混合)..."
go run benchmark/loadgen/main.go -url "$BASE_URL" -mode mixed -ratio 0.5 -n 200000 -c 100

BASELINE_STATS=$(curl -s "$BASE_URL/debug/stats")
echo "  基线 stats: $BASELINE_STATS"
N1=$(echo "$BASELINE_STATS" | grep -o '"dbQuery":[0-9]*' | cut -d: -f2)

# Step 3: 优化轮（开启 Bloom）
echo "[3/6] 优化轮：开启 Bloom Filter..."
sed -i 's/BloomFilterEnabled: false/BloomFilterEnabled: true/' api/etc/shorturl-api.yaml
echo "  请重启 API 服务后按回车继续..."
read -p "  服务已重启? (回车继续): "

echo "  清空 Redis 缓存..."
redis-cli FLUSHDB
echo "  重置计数器..."
curl -s -X POST "$BASE_URL/debug/reset"

echo "  运行优化压测 (20万请求, 50/50混合)..."
go run benchmark/loadgen/main.go -url "$BASE_URL" -mode mixed -ratio 0.5 -n 200000 -c 100

OPTIMIZED_STATS=$(curl -s "$BASE_URL/debug/stats")
echo "  优化 stats: $OPTIMIZED_STATS"
N2=$(echo "$OPTIMIZED_STATS" | grep -o '"dbQuery":[0-9]*' | cut -d: -f2)

# Step 4: 计算降幅
echo "[4/6] 计算降幅..."
if [ "$N1" -gt 0 ] 2>/dev/null; then
  REDUCTION=$(echo "scale=2; ($N1 - $N2) * 100 / $N1" | bc)
else
  REDUCTION=0
fi

echo "  基线 DB 查询数 N1 = $N1"
echo "  优化 DB 查询数 N2 = $N2"
echo "  降幅 = ${REDUCTION}%"

# Step 5: 生成报告
echo "[5/6] 生成报告..."
cat > "$REPORT" << EOF
# DB 无效查询降幅测试报告

## 测试环境
- 数据量: 10 万条短链
- 请求集: 20 万 (10 万有效 + 10 万无效, 50/50)
- 缓存状态: 每轮清空 Redis, 冷启动

## 结果
| 轮次 | Bloom | DB 查询数 | 拦截数 | 缓存命中 |
|------|-------|----------|--------|---------|
| 基线 | 关闭  | $N1      | -      | -       |
| 优化 | 开启  | $N2      | -      | -       |

## 基线 stats
\`\`\`
$BASELINE_STATS
\`\`\`

## 优化 stats
\`\`\`
$OPTIMIZED_STATS
\`\`\`

## 结论
DB 无效查询降低: ${REDUCTION}%
EOF

echo "[6/6] 报告已生成: $REPORT"
echo "=========================================="
