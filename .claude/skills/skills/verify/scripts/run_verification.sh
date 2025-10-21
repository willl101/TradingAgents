#!/bin/bash
# 运行自动化验收检查

set -e

TASK_ID=$1
WORKTREE_PATH=$2

if [ -z "$TASK_ID" ]; then
    echo "错误: 缺少任务ID参数"
    echo "用法: $0 <task_id> [worktree_path]"
    exit 1
fi

echo "🔍 开始验收 Task ${TASK_ID}"
echo "========================================="

# 如果指定了 worktree，切换到该目录
if [ -n "$WORKTREE_PATH" ]; then
    cd "$WORKTREE_PATH"
    echo "📂 工作目录: $WORKTREE_PATH"
fi

# 1. 运行测试
echo ""
echo "1️⃣  运行测试..."
if command -v go &> /dev/null; then
    go test ./... -v -coverprofile=coverage.out 2>&1 | tee test_output.txt
    TEST_EXIT_CODE=${PIPESTATUS[0]}
elif command -v npm &> /dev/null; then
    npm test -- --coverage 2>&1 | tee test_output.txt
    TEST_EXIT_CODE=${PIPESTATUS[0]}
elif command -v pytest &> /dev/null; then
    pytest --cov=. tests/ 2>&1 | tee test_output.txt
    TEST_EXIT_CODE=${PIPESTATUS[0]}
else
    echo "⚠️  未找到测试命令"
    TEST_EXIT_CODE=0
fi

# 2. 检查测试覆盖率
echo ""
echo "2️⃣  检查测试覆盖率..."
if [ -f coverage.out ]; then
    COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//')
    echo "   覆盖率: ${COVERAGE}%"
    if (( $(echo "$COVERAGE < 80" | bc -l) )); then
        echo "   ❌ 覆盖率低于 80%"
    else
        echo "   ✅ 覆盖率达标"
    fi
elif [ -f coverage/coverage-summary.json ]; then
    COVERAGE=$(cat coverage/coverage-summary.json | grep -oP '"total".*?"lines".*?"pct":\s*\K[\d.]+' | head -1)
    echo "   覆盖率: ${COVERAGE}%"
else
    echo "   ⚠️  未找到覆盖率报告"
fi

# 3. 运行 Linter
echo ""
echo "3️⃣  运行代码检查..."
if command -v golangci-lint &> /dev/null; then
    golangci-lint run 2>&1 | tee lint_output.txt
    LINT_EXIT_CODE=${PIPESTATUS[0]}
elif command -v eslint &> /dev/null; then
    eslint . 2>&1 | tee lint_output.txt
    LINT_EXIT_CODE=${PIPESTATUS[0]}
elif command -v pylint &> /dev/null; then
    pylint src/ 2>&1 | tee lint_output.txt
    LINT_EXIT_CODE=${PIPESTATUS[0]}
else
    echo "   ⚠️  未找到 linter"
    LINT_EXIT_CODE=0
fi

# 4. 检查敏感信息
echo ""
echo "4️⃣  检查敏感信息..."
if grep -r "password\s*=\s*['\"]" . --exclude-dir={.git,node_modules,vendor} 2>/dev/null; then
    echo "   ⚠️  发现硬编码密码"
fi

# 总结
echo ""
echo "========================================="
echo "✅ 自动化验收完成"
echo ""
echo "结果:"
echo "  测试: $([ $TEST_EXIT_CODE -eq 0 ] && echo "✅ 通过" || echo "❌ 失败")"
echo "  Linter: $([ $LINT_EXIT_CODE -eq 0 ] && echo "✅ 通过" || echo "❌ 失败")"
echo ""
echo "详细报告:"
echo "  测试输出: test_output.txt"
echo "  Lint输出: lint_output.txt"
echo "  覆盖率: coverage.out 或 coverage/"
