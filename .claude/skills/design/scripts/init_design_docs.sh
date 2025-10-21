#!/bin/bash
# 初始化设计文档（DESIGN.md 和 TASK.md）

set -e

TASK_NAME=$1

if [ -z "$TASK_NAME" ]; then
    echo "错误: 缺少任务名称参数"
    echo "用法: $0 <task_name>"
    exit 1
fi

# 确保目录存在
DOCS_DIR=".claude/docs/${TASK_NAME}"
mkdir -p "$DOCS_DIR"

# 生成时间戳
TIMESTAMP=$(date "+%Y-%m-%d %H:%M")

# 复制模板
DESIGN_TEMPLATE=".claude/skills/design/resources/design_template.md"
TASK_TEMPLATE=".claude/skills/design/resources/task_template.md"

DESIGN_OUTPUT="${DOCS_DIR}/DESIGN.md"
TASK_OUTPUT="${DOCS_DIR}/TASK.md"

# 检查文件是否已存在
if [ -f "$DESIGN_OUTPUT" ] || [ -f "$TASK_OUTPUT" ]; then
    echo "警告: 设计文档已存在"
    echo "  DESIGN.md: $([ -f "$DESIGN_OUTPUT" ] && echo "存在" || echo "不存在")"
    echo "  TASK.md: $([ -f "$TASK_OUTPUT" ] && echo "存在" || echo "不存在")"
    echo "是否覆盖? (y/n)"
    read -r response
    if [ "$response" != "y" ]; then
        echo "已取消操作"
        exit 0
    fi
fi

# 生成 DESIGN.md
cat "$DESIGN_TEMPLATE" | \
    sed "s/{task_name}/${TASK_NAME}/g" | \
    sed "s/{timestamp}/${TIMESTAMP}/g" \
    > "$DESIGN_OUTPUT"

# 生成 TASK.md
cat "$TASK_TEMPLATE" | \
    sed "s/{task_name}/${TASK_NAME}/g" | \
    sed "s/{timestamp}/${TIMESTAMP}/g" \
    > "$TASK_OUTPUT"



echo "✅ 已创建设计文档:"
echo "  📋 $DESIGN_OUTPUT"
echo "  📝 $TASK_OUTPUT"
echo ""
echo "📝 请基于 CLARIFY.md 开始架构设计和任务分解"
