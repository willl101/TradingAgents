#!/bin/bash
set -euo pipefail

# 并行研发工作流自动化脚本
# 用途: 自动执行从设计、并行开发、验收到合并的完整工作流
# 用法: bash .claude/scripts/auto-dev.sh <task_name>
# 注意: 必须在项目根目录下执行

# 验证是否在项目根目录
if [ ! -d ".claude" ] || [ ! -d ".git" ]; then
  echo "错误: 请在项目根目录下执行此脚本"
  echo "当前目录: $(pwd)"
  echo "用法: bash .claude/scripts/auto-dev.sh <task_name>"
  exit 1
fi

TASK_NAME="${1:-}"
DOCS_DIR=".claude/docs/${TASK_NAME}"
TASK_FILE="${DOCS_DIR}/TASK.md"
LOG_DIR=".logs/${TASK_NAME}"
WORKTREE_DIR=".worktrees"

# 颜色输出
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
  echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
  echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
  echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
  echo -e "${RED}[ERROR]${NC} $1"
}

# 参数检查
if [ -z "$TASK_NAME" ]; then
  log_error "用法: bash .claude/scripts/auto-dev.sh <task_name>"
  echo ""
  echo "示例:"
  echo "  bash .claude/scripts/auto-dev.sh user-auth"
  echo ""
  exit 1
fi

# 创建必要的目录
mkdir -p "$LOG_DIR" "$WORKTREE_DIR"

log_info "🚀 研发工作流启动: ${TASK_NAME}"
echo ""

# ============================================
# 第一步: 检查或生成任务文档
# ============================================
if [ ! -f "$TASK_FILE" ]; then
  log_info "未发现 TASK.md，自动执行 /design 生成..."

  # 检查是否有 CLARIFY.md
  if [ ! -f "${DOCS_DIR}/CLARIFY.md" ]; then
    log_error "未发现 CLARIFY.md，请先执行: claude /clarify ${TASK_NAME}"
    exit 1
  fi

  # 执行 design 命令（使用 --dangerously-skip-permissions 跳过权限确认）
  if ! claude --dangerously-skip-permissions "/design ${TASK_NAME}" > "${LOG_DIR}/design.log" 2>&1; then
    log_error "执行 /design 失败，请查看日志: ${LOG_DIR}/design.log"
    exit 1
  fi

  # 验证 TASK.md 是否真的生成了
  if [ ! -f "$TASK_FILE" ]; then
    # 检查是否生成了 DESIGN.md（说明 design 命令部分执行成功）
    if [ -f "${DOCS_DIR}/DESIGN.md" ]; then
      log_warning "DESIGN.md 已生成，但 TASK.md 未生成（可能在等待用户确认）"
      log_info "正在重新执行 /design 命令以完成 TASK.md 生成..."

      # 重新执行，使用 --dangerously-skip-permissions 跳过权限确认
      claude --dangerously-skip-permissions "/design ${TASK_NAME}" >> "${LOG_DIR}/design.log" 2>&1 || true

      # 再次检查
      if [ ! -f "$TASK_FILE" ]; then
        log_error "TASK.md 仍未生成，可能需要手动执行: claude /design ${TASK_NAME}"
        log_error "请查看日志: ${LOG_DIR}/design.log"
        exit 1
      fi
    else
      log_error "TASK.md 未生成，可能需要先完成 CLARIFY.md 中的问题"
      log_error "请查看日志获取详情: ${LOG_DIR}/design.log"
      exit 1
    fi
  fi

  log_success "TASK.md 生成成功"
fi

# ============================================
# 第二步: 解析任务列表
# ============================================
log_info "📋 解析任务列表..."

# 严格解析任务 ID（格式必须是 ## Task <num>:）
# 兼容 bash 3.x: 使用 while read 替代 mapfile
TASK_IDS=()
while IFS= read -r line; do
  TASK_IDS+=("$line")
done < <(grep -E '^## Task[[:space:]]+[0-9]+:' "$TASK_FILE" | sed -E 's/^## Task[[:space:]]+([0-9]+):.*/\1/' | sort -n)

if [ ${#TASK_IDS[@]} -eq 0 ]; then
  log_error "未发现有效任务标题"
  log_error "任务标题必须符合格式: ## Task <number>: 描述"
  log_error "例如: ## Task 1: 实现用户认证"
  exit 1
fi

log_success "发现 ${#TASK_IDS[@]} 个任务: ${TASK_IDS[*]}"
echo ""

# ============================================
# 第三步: 创建 Git Worktrees
# ============================================
log_info "🌿 创建独立工作树（worktrees）..."

for id in "${TASK_IDS[@]}"; do
  branch="feature/${TASK_NAME}-task${id}"
  worktree="${WORKTREE_DIR}/task-${id}"

  if [ -d "${worktree}" ]; then
    log_warning "工作树已存在: ${worktree}，跳过创建"
    continue
  fi

  # 创建新分支和 worktree
  if git worktree add "${worktree}" -b "${branch}" >/dev/null 2>&1; then
    log_success "✓ ${worktree} ← ${branch}"
  else
    # 可能分支已存在，尝试直接使用
    if git worktree add "${worktree}" "${branch}" >/dev/null 2>&1; then
      log_success "✓ ${worktree} ← ${branch} (使用已有分支)"
    else
      # 两次尝试都失败，显示详细错误并退出
      log_error "创建工作树失败: ${worktree}"
      log_error "尝试手动创建以查看详细错误:"
      log_error "  git worktree add ${worktree} -b ${branch}"
      exit 1
    fi
  fi
done

echo ""

# ============================================
# 第四步: 并行开发和验收
# ============================================
log_info "⚡ 并行开发 + 任务验收..."
echo ""

# 存储后台进程的 PID
declare -a PIDS=()

for id in "${TASK_IDS[@]}"; do
  worktree="${WORKTREE_DIR}/task-${id}"
  log_file="${LOG_DIR}/task-${id}.log"

  # 清空旧日志
  : > "$log_file"

  # 在子shell中执行开发和验收循环
  (
    # 保存项目根目录的绝对路径（在切换目录之前）
    project_root="$(pwd)"
    log_file_abs="${project_root}/${log_file}"
    worktree_abs="${project_root}/${worktree}"

    # 注意：Claude 命令必须在项目根目录执行，不能在 worktree 目录中执行
    # worktree 路径作为参数传递给命令

    # 固定循环：develop → verify → develop → verify
    # develop 命令内部会读取 TASK.md 验收状态并决定是否跳过
    # verify 命令将验收结果写入 TASK.md

    log_info "[Task ${id}] 执行第1轮开发..."
    claude --dangerously-skip-permissions "/develop ${TASK_NAME} --task-id=${id} --worktree=${worktree_abs}" >> "$log_file_abs" 2>&1

    log_info "[Task ${id}] 执行第1轮验收..."
    claude --dangerously-skip-permissions "/verify ${TASK_NAME} --task-id=${id} --worktree=${worktree_abs}" >> "$log_file_abs" 2>&1

    log_info "[Task ${id}] 执行第2轮开发..."
    claude --dangerously-skip-permissions "/develop ${TASK_NAME} --task-id=${id} --worktree=${worktree_abs}" >> "$log_file_abs" 2>&1

    log_info "[Task ${id}] 执行第2轮验收..."
    claude --dangerously-skip-permissions "/verify ${TASK_NAME} --task-id=${id} --worktree=${worktree_abs}" >> "$log_file_abs" 2>&1

    log_success "[Task ${id}] 开发验收流程完成"
  ) &

  PIDS+=($!)
done

# 等待所有并行任务完成
log_info "等待所有任务完成..."
for pid in "${PIDS[@]}"; do
  wait "$pid" || true
done

log_success "所有任务执行完毕"
echo ""

# ============================================
# 第五步: 检查任务执行日志
# ============================================
log_info "📊 检查任务执行日志..."

for id in "${TASK_IDS[@]}"; do
  log_file="${LOG_DIR}/task-${id}.log"
  if [ -f "$log_file" ]; then
    log_success "Task ${id}: 日志文件生成完成"
  else
    log_warning "Task ${id}: 日志文件未生成"
  fi
done

echo ""
log_info "任务执行完成，验收结果已记录在 TASK.md 中"
echo ""

# ============================================
# 第六步: 自动语义合并
# ============================================
log_info "🔀 自动合并所有任务分支..."

if claude --dangerously-skip-permissions "/merge ${TASK_NAME}" > "${LOG_DIR}/merge.log" 2>&1; then
  log_success "合并完成"

  # 检查是否有合并警告
  if [ -f ".MERGE_WARNINGS.md" ]; then
    log_warning "存在合并警告，请查看: .MERGE_WARNINGS.md"
  fi
else
  log_error "合并失败，请查看日志: ${LOG_DIR}/merge.log"
  exit 1
fi

echo ""

# ============================================
# 第七步: 全局验收和修复
# ============================================
# 固定执行：verify → develop → verify
# task_id 不填表示所有任务（全局模式）
# develop 命令内部会读取 TASK.md 验收状态并决定是否跳过
# verify 命令将验收结果写入 TASK.md

log_info "🧪 执行第1轮全局验收（所有任务）..."
claude --dangerously-skip-permissions "/verify ${TASK_NAME}" > "${LOG_DIR}/verify-full-1.log" 2>&1

log_info "🛠  执行全局开发（读取 TASK.md 验收状态）..."
claude --dangerously-skip-permissions "/develop ${TASK_NAME}" > "${LOG_DIR}/develop-full.log" 2>&1

log_info "🧪 执行第2轮全局验收（所有任务）..."
claude --dangerously-skip-permissions "/verify ${TASK_NAME}" > "${LOG_DIR}/verify-full-2.log" 2>&1

log_success "全局验收流程完成，结果已记录在 TASK.md 中"

echo ""

# ============================================
# 第八步: 清理工作树
# ============================================
log_info "🧹 清理工作树..."

# 删除物理目录
rm -rf "$WORKTREE_DIR"

# 清理 git worktree 列表
git worktree prune

log_success "工作树清理完成"
echo ""

# ============================================
# 完成总结
# ============================================
log_success "🎯 并行研发流程完成！"
echo ""
echo "📋 摘要:"
echo "  - 任务总数: ${#TASK_IDS[@]}"
echo "  - 验收结果: 详见 ${DOCS_DIR}/TASK.md"
echo ""
echo "📁 相关文件:"
echo "  - 日志目录: ${LOG_DIR}/"
echo "  - 设计文档: ${DOCS_DIR}/"
if [ -f ".MERGE_WARNINGS.md" ]; then
  echo "  - 合并警告: .MERGE_WARNINGS.md"
fi
echo ""
echo "💡 下一步:"
echo "  - 查看代码变更: git diff --staged"
echo "  - 提交变更: git commit"
echo "  - 创建 PR: gh pr create"
echo ""
