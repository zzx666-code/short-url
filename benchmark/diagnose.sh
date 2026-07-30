#!/bin/bash

# 压力测试诊断脚本
# 用于诊断短链生成接口返回400的原因

BASE_URL="http://localhost:8888"

echo "=========================================="
echo "  短链接服务诊断测试"
echo "=========================================="
echo ""

# 1. 测试服务是否运行
echo "【1】检查服务状态..."
if curl -s --connect-timeout 3 "$BASE_URL/" > /dev/null 2>&1; then
    echo "✅ 服务运行正常"
else
    echo "❌ 服务未运行"
    echo "请先启动: go run api/shorturl.go -f api/etc/shorturl-api.yaml"
    exit 1
fi
echo ""

# 2. 测试短链生成接口
echo "【2】测试短链生成接口..."
echo "请求URL: $BASE_URL/convert"
echo ""

# 测试不同的URL
TEST_URLS=(
    "https://www.baidu.com"
    "https://www.qq.com"
    "https://www.taobao.com"
)

for url in "${TEST_URLS[@]}"; do
    echo "--- 测试长链接: $url ---"
    RESPONSE=$(curl -v -X POST "$BASE_URL/convert" \
        -H "Content-Type: application/json" \
        -d "{\"longUrl\":\"$url\",\"expireType\":\"permanent\"}" 2>&1)
    
    echo ""
    echo "响应内容:"
    echo "$RESPONSE" | tail -n 20
    echo ""
    echo "----------------------------------------"
    echo ""
done

# 3. 检查请求格式
echo "【3】请求格式检查..."
echo "正确的请求格式:"
echo 'curl -X POST http://localhost:8888/convert \'
echo '  -H "Content-Type: application/json" \'
echo '  -d '"'"'{"longUrl":"https://www.baidu.com","expireType":"permanent"}'"'"
echo ""

# 4. 测试短链查询
echo "【4】测试短链查询接口..."
echo "请手动输入一个已存在的短链码（如 abc123）:"
read -p "短链码: " SHORT_CODE

if [ -n "$SHORT_CODE" ]; then
    echo ""
    echo "--- 测试短链: $SHORT_CODE ---"
    curl -v "$BASE_URL/$SHORT_CODE" 2>&1 | tail -n 10
    echo ""
fi

echo "=========================================="
echo "  诊断完成"
echo "=========================================="
