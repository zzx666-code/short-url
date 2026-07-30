#!/bin/bash

# 短链接服务压力测试脚本
# 使用方法: ./bench.sh [服务地址]
# 示例: ./bench.sh http://localhost:8888

BASE_URL="${1:-http://localhost:8888}"
RESULTS_DIR="./benchmark/results"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 创建结果目录
mkdir -p $RESULTS_DIR

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}   短链接服务压力测试${NC}"
echo -e "${GREEN}========================================${NC}"
echo "服务地址: $BASE_URL"
echo "测试时间: $(date)"
echo "结果目录: $RESULTS_DIR"
echo ""

# 检查工具是否安装
check_tools() {
    echo -e "${YELLOW}检查测试工具...${NC}"
    
    if ! command -v wrk &> /dev/null; then
        echo -e "${RED}wrk 未安装，请运行: brew install wrk${NC}"
        exit 1
    fi
    
    if ! command -v hey &> /dev/null; then
        echo -e "${RED}hey 未安装，请运行: brew install hey${NC}"
        exit 1
    fi
    
    echo -e "${GREEN}✓ 测试工具检查通过${NC}"
    echo ""
}

# 检查服务是否运行
check_service() {
    echo -e "${YELLOW}检查服务状态...${NC}"
    
    if curl -s --connect-timeout 5 "$BASE_URL/" > /dev/null; then
        echo -e "${GREEN}✓ 服务运行正常${NC}"
    else
        echo -e "${RED}✗ 服务未运行，请先启动服务${NC}"
        echo "启动命令: go run api/shorturl.go -f api/etc/shorturl-api.yaml"
        exit 1
    fi
    echo ""
}

# 测试1: 首页访问测试
test_homepage() {
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}测试1: 首页访问性能${NC}"
    echo -e "${GREEN}========================================${NC}"
    
    wrk -t4 -c100 -d10s --latency "$BASE_URL/" 2>&1 | tee "$RESULTS_DIR/homepage_$TIMESTAMP.log"
    echo ""
}

# 测试2: 短链接生成测试
test_convert() {
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}测试2: 短链接生成性能 (POST /convert)${NC}"
    echo -e "${GREEN}========================================${NC}"
    
    # 使用 hey 发送 POST 请求
    echo "测试参数: 并发50, 持续10秒"
    hey -z 10s -c 50 -m POST -H "Content-Type: application/json" \
        -d '{"longUrl":"https://www.baidu.com","expireType":"permanent"}' \
        "$BASE_URL/convert" 2>&1 | tee "$RESULTS_DIR/convert_$TIMESTAMP.log"
    echo ""
    
    echo "测试参数: 并发100, 持续20秒"
    hey -z 20s -c 100 -m POST -H "Content-Type: application/json" \
        -d '{"longUrl":"https://www.baidu.com","expireType":"7d"}' \
        "$BASE_URL/convert" 2>&1 | tee -a "$RESULTS_DIR/convert_$TIMESTAMP.log"
    echo ""
}

# 测试3: 短链接查询测试（使用已知短链）
test_show() {
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}测试3: 短链接查询性能 (GET /:shortUrl)${NC}"
    echo -e "${GREEN}========================================${NC}"
    
    # 先生成一个测试短链
    echo "生成测试短链..."
    TEST_URL=$(curl -s -X POST "$BASE_URL/convert" \
        -H "Content-Type: application/json" \
        -d '{"longUrl":"https://www.baidu.com/","expireType":"permanent"}' \
        | grep -o '"shortUrl":"[^"]*"' | cut -d'"' -f4)
    
    if [ -z "$TEST_URL" ]; then
        echo -e "${RED}无法生成测试短链，跳过此测试${NC}"
        return
    fi
    
    # 提取短链码
    SHORT_CODE=$(echo $TEST_URL | rev | cut -d'/' -f1 | rev)
    echo "测试短链码: $SHORT_CODE"
    echo ""
    
    echo "测试参数: 并发100, 持续10秒"
    wrk -t4 -c100 -d10s --latency "$BASE_URL/$SHORT_CODE" 2>&1 | tee "$RESULTS_DIR/show_$TIMESTAMP.log"
    echo ""
    
    echo "测试参数: 并发200, 持续20秒"
    wrk -t8 -c200 -d20s --latency "$BASE_URL/$SHORT_CODE" 2>&1 | tee -a "$RESULTS_DIR/show_$TIMESTAMP.log"
    echo ""
}

# 测试4: 混合场景测试
test_mixed() {
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}测试4: 混合场景测试 (生成+查询)${NC}"
    echo -e "${GREEN}========================================${NC}"
    
    # 后台运行短链生成
    echo "启动生成任务 (后台)..."
    hey -z 30s -c 20 -m POST -H "Content-Type: application/json" \
        -d '{"longUrl":"https://baidu.com/page?rand='$RANDOM'","expireType":"permanent"}' \
        "$BASE_URL/convert" > "$RESULTS_DIR/mixed_convert_$TIMESTAMP.log" 2>&1 &
    
    sleep 2
    
    # 同时运行查询测试
    echo "启动查询任务..."
    wrk -t4 -c50 -d25s --latency "$BASE_URL/" 2>&1 | tee "$RESULTS_DIR/mixed_query_$TIMESTAMP.log"
    
    wait
    echo -e "${GREEN}混合测试完成${NC}"
    echo ""
}

# 测试5: 极限压力测试
test_stress() {
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}测试5: 极限压力测试${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo -e "${YELLOW}警告: 此测试会对服务施加高压力${NC}"
    read -p "是否继续? (y/n): " confirm
    
    if [ "$confirm" != "y" ]; then
        echo "跳过极限测试"
        return
    fi
    
    echo "测试参数: 并发500, 持续30秒"
    wrk -t12 -c500 -d30s --latency "$BASE_URL/" 2>&1 | tee "$RESULTS_DIR/stress_$TIMESTAMP.log"
    echo ""
}

# 生成测试报告
generate_report() {
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}测试报告${NC}"
    echo -e "${GREEN}========================================${NC}"
    
    REPORT_FILE="$RESULTS_DIR/report_$TIMESTAMP.md"
    
    cat > $REPORT_FILE << EOF
# 短链接服务压力测试报告

**测试时间**: $(date)
**服务地址**: $BASE_URL

## 测试结果汇总

EOF
    
    # 解析各测试结果
    for log in $RESULTS_DIR/*_$TIMESTAMP.log; do
        if [ -f "$log" ]; then
            test_name=$(basename $log .log)
            echo "### $test_name" >> $REPORT_FILE
            echo '```' >> $REPORT_FILE
            cat $log >> $REPORT_FILE
            echo '```' >> $REPORT_FILE
            echo "" >> $REPORT_FILE
        fi
    done
    
    echo -e "${GREEN}测试报告已生成: $REPORT_FILE${NC}"
}

# 主函数
main() {
    check_tools
    check_service
    
    echo -e "${YELLOW}开始压力测试...${NC}"
    echo ""
    
    test_homepage
    test_convert
    test_show
    test_mixed
    # test_stress  # 取消注释以启用极限测试
    
    generate_report
    
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}测试完成！${NC}"
    echo -e "${GREEN}========================================${NC}"
}

main
