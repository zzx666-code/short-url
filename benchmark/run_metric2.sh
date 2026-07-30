#!/bin/bash
# 指标二：QPS / P99 延迟压测
# 用法: ./benchmark/run_metric2.sh [shortCode]
set -e

BASE_URL="http://localhost:8888"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
REPORT_DIR="benchmark/results"
SHORTCODE="${1:-0}"

mkdir -p "$REPORT_DIR"

echo "=========================================="
echo "  指标二：QPS / P99 延迟压测"
echo "=========================================="
echo "服务地址: $BASE_URL"
echo "热点短链: $SHORTCODE"
echo "测试时间: $(date)"
echo ""

# 确保服务正常
if ! curl -s --connect-timeout 5 "$BASE_URL/debug/stats" > /dev/null; then
  echo "服务未运行，请先启动服务"
  exit 1
fi

# 场景 A: 缓存命中热点
echo "=========================================="
echo "场景 A: 缓存命中热点"
echo "=========================================="
echo "预热缓存..."
curl -s -o /dev/null "$BASE_URL/$SHORTCODE"
go run benchmark/loadgen/main.go \
  -url "$BASE_URL" -mode hot -shortcode "$SHORTCODE" \
  -c 200 -d 30s \
  -report "$REPORT_DIR/metric2_hot_${TIMESTAMP}.md"

echo ""

# 场景 B: 混合 50/50
echo "=========================================="
echo "场景 B: 混合 50% 无效"
echo "=========================================="
curl -s -X POST "$BASE_URL/debug/reset" > /dev/null
go run benchmark/loadgen/main.go \
  -url "$BASE_URL" -mode mixed -ratio 0.5 \
  -c 200 -d 30s \
  -report "$REPORT_DIR/metric2_mixed_${TIMESTAMP}.md"

echo ""

# 场景 C: 全无效
echo "=========================================="
echo "场景 C: 全无效请求"
echo "=========================================="
curl -s -X POST "$BASE_URL/debug/reset" > /dev/null
go run benchmark/loadgen/main.go \
  -url "$BASE_URL" -mode invalid \
  -c 200 -d 30s \
  -report "$REPORT_DIR/metric2_invalid_${TIMESTAMP}.md"

echo ""
echo "=========================================="
echo "压测完成！结果在 $REPORT_DIR/"
echo "=========================================="
