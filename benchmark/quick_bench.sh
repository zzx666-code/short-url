#!/bin/bash

# 快速压力测试脚本 - 一键测试
# 使用方法: ./quick_bench.sh

BASE_URL="http://localhost:8888"

echo "=========================================="
echo "  短链接服务 - 快速压力测试"
echo "=========================================="
echo ""

# 检查 wrk
if ! command -v wrk &> /dev/null; then
    echo "❌ wrk 未安装"
    echo "安装: brew install wrk"
    exit 1
fi

# 检查服务
echo "检查服务状态..."
if ! curl -s --connect-timeout 3 "$BASE_URL/" > /dev/null 2>&1; then
    echo "❌ 服务未运行"
    echo "请先启动: go run api/shorturl.go -f api/etc/shorturl-api.yaml"
    exit 1
fi
echo "✅ 服务运行正常"
echo ""

# 测试1: 首页
echo "=========================================="
echo "📊 测试1: 首页访问 (并发100, 10秒)"
echo "=========================================="
wrk -t4 -c100 -d10s --latency "$BASE_URL/"
echo ""

# 测试2: 短链生成
echo "=========================================="
echo "📊 测试2: 短链生成 (并发50, 10秒)"
echo "=========================================="
if command -v hey &> /dev/null; then
    hey -z 10s -c 50 -m POST -H "Content-Type: application/json" \
        -d '{"longUrl":"https://example.com/test","expireType":"permanent"}' \
        "$BASE_URL/convert"
else
    echo "❌ hey 未安装，跳过此测试"
    echo "安装: brew install hey"
fi
echo ""

# 测试3: 短链查询
echo "=========================================="
echo "📊 测试3: 短链查询 (并发200, 10秒)"
echo "=========================================="
# 使用首页作为测试目标（实际应使用真实短链）
wrk -t8 -c200 -d10s --latency "$BASE_URL/"
echo ""

echo "=========================================="
echo "✅ 快速测试完成"
echo "=========================================="
