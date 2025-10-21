#!/bin/bash
# 智能合并所有任务分支到当前分支

set -e

TASK_NAME=$1

if [ -z "$TASK_NAME" ]; then
    echo "错误: 缺少任务名称参数"
    echo "用法: $0 <task_name>"
    exit 1
fi

echo "🔀 开始智能合并: $TASK_NAME"
echo "========================================="

# 确保在主工作目录
if [ -d ".worktrees" ]; then
    echo "📂 当前在主工作目录"
else
    echo "❌ 错误: 必须在主工作目录执行合并"
    exit 1
fi

# 读取 DESIGN.md 和 TASK.md
DOCS_DIR=".claude/docs/${TASK_NAME}"
if [ ! -f "${DOCS_DIR}/DESIGN.md" ] || [ ! -f "${DOCS_DIR}/TASK.md" ]; then
    echo "❌ 错误: 未找到设计文档"
    echo "  DESIGN.md: ${DOCS_DIR}/DESIGN.md"
    echo "  TASK.md: ${DOCS_DIR}/TASK.md"
    exit 1
fi

echo "✅ 已读取设计文档"

# 识别待合并分支
echo ""
echo "🔍 识别待合并分支..."
BRANCHES=$(git worktree list | grep "feature/${TASK_NAME}" | awk '{print $3}' | sed 's/\[//' | sed 's/\]//' | sort)

if [ -z "$BRANCHES" ]; then
    echo "⚠️  未找到待合并分支"
    echo "   模式: feature/${TASK_NAME}-task*"
    exit 0
fi

echo "📋 待合并分支:"
echo "$BRANCHES" | nl

# 自动提交 worktree 代码
echo ""
echo "💾 自动提交 worktree 代码..."
for BRANCH in $BRANCHES; do
    WORKTREE_PATH=$(git worktree list | grep "\[$BRANCH\]" | awk '{print $1}')

    if [ -n "$(git -C "$WORKTREE_PATH" status --porcelain)" ]; then
        TASK_ID=$(echo "$BRANCH" | grep -oP 'task\K\d+')
        echo "  提交 $BRANCH (Task $TASK_ID)..."

        (cd "$WORKTREE_PATH" && \
         git add -A && \
         git commit -m "feat(task${TASK_ID}): 完成任务${TASK_ID}的开发" || true)
    else
        echo "  $BRANCH: 无需提交"
    fi
done

# 顺序合并
echo ""
echo "🔀 开始顺序合并..."
MERGE_LOG="${DOCS_DIR}/MERGE_LOG.md"
MERGE_WARNINGS="${DOCS_DIR}/.MERGE_WARNINGS.md"

# 初始化日志
echo "# 合并日志 - ${TASK_NAME}" > "$MERGE_LOG"
echo "" >> "$MERGE_LOG"
echo "## 合并时间" >> "$MERGE_LOG"
echo "$(date '+%Y-%m-%d %H:%M')" >> "$MERGE_LOG"
echo "" >> "$MERGE_LOG"
echo "## 合并分支" >> "$MERGE_LOG"
echo "$BRANCHES" | sed 's/^/- /' >> "$MERGE_LOG"
echo "" >> "$MERGE_LOG"
echo "## 合并过程" >> "$MERGE_LOG"
echo "" >> "$MERGE_LOG"

CONFLICT_COUNT=0

for BRANCH in $BRANCHES; do
    echo "  合并 $BRANCH..."

    if git merge --no-commit --no-ff "$BRANCH" 2>&1 | tee merge_output.txt; then
        echo "    ✅ 合并成功"
        echo "### $BRANCH" >> "$MERGE_LOG"
        echo "- 状态: ✅ 成功" >> "$MERGE_LOG"
        echo "" >> "$MERGE_LOG"
    else
        echo "    ⚠️  发现冲突"
        CONFLICT_COUNT=$((CONFLICT_COUNT + 1))

        echo "### $BRANCH" >> "$MERGE_LOG"
        echo "- 状态: ⚠️  冲突" >> "$MERGE_LOG"
        echo "- 冲突文件:" >> "$MERGE_LOG"
        git diff --name-only --diff-filter=U | sed 's/^/  - /' >> "$MERGE_LOG"
        echo "" >> "$MERGE_LOG"

        # 记录冲突警告
        if [ ! -f "$MERGE_WARNINGS" ]; then
            echo "# 合并警告 - ${TASK_NAME}" > "$MERGE_WARNINGS"
            echo "" >> "$MERGE_WARNINGS"
            echo "## 需要人工检查的冲突" >> "$MERGE_WARNINGS"
            echo "" >> "$MERGE_WARNINGS"
        fi

        echo "### $BRANCH 冲突" >> "$MERGE_WARNINGS"
        git diff --name-only --diff-filter=U | sed 's/^/- /' >> "$MERGE_WARNINGS"
        echo "" >> "$MERGE_WARNINGS"
    fi
done

rm -f merge_output.txt

# 暂存所有变更（但不提交）
git add -A

echo ""
echo "========================================="
if [ $CONFLICT_COUNT -eq 0 ]; then
    echo "✅ 合并完成，无冲突"
else
    echo "⚠️  合并完成，发现 $CONFLICT_COUNT 个分支有冲突"
    echo "   请查看: $MERGE_WARNINGS"
fi

echo ""
echo "📄 合并日志: $MERGE_LOG"
echo "⚠️  变更已暂存，未提交（留待全局验收后提交）"
echo ""
echo "下一步: 运行全局验收"
