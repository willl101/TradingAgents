#!/bin/bash
# 初始化需求澄清文档

set -e

TASK_NAME=$1
INITIAL_REQUIREMENTS=$2

if [ -z "$TASK_NAME" ]; then
    echo "错误: 缺少任务名称参数"
    echo "用法: $0 <task_name> [initial_requirements]"
    exit 1
fi

# 确保目录存在
DOCS_DIR=".claude/docs/${TASK_NAME}"
mkdir -p "$DOCS_DIR"

# 生成时间戳
TIMESTAMP=$(date "+%Y-%m-%d %H:%M")

# 读取模板
TEMPLATE_PATH=".claude/skills/clarify/resources/clarify_template.md"
OUTPUT_PATH="${DOCS_DIR}/CLARIFY.md"

# 如果文件已存在，提示用户
if [ -f "$OUTPUT_PATH" ]; then
    echo "警告: CLARIFY.md 已存在于 $OUTPUT_PATH"
    echo "是否覆盖? (y/n)"
    read -r response
    if [ "$response" != "y" ]; then
        echo "已取消操作"
        exit 0
    fi
fi

# 生成文档
cat "$TEMPLATE_PATH" | \
    sed "s/{task_name}/${TASK_NAME}/g" | \
    sed "s/{timestamp}/${TIMESTAMP}/g" | \
    sed "s/{initial_requirements}/${INITIAL_REQUIREMENTS:-待补充}/g" \
    > "$OUTPUT_PATH"

echo "✅ 已创建需求澄清文档: $OUTPUT_PATH"
echo "📝 请开始需求澄清流程"
