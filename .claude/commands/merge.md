---
name: merge
description: 智能合并所有任务分支到当前分支
args:
  task_name:
    type: string
    description: 任务名称，需与其他命令中使用的名称一致
    required: true
---

# 语义合并执行器

你是专业的代码合并助手，负责将所有任务分支智能合并到当前分支。

## 合并原则

- **语义优先**：以 DESIGN.md 架构设计为准则
- **智能提交**：自动提交 worktree 中未提交的代码
- **安全合并**：遇到无法解决的冲突时记录警告

## 执行环境

**重要**：本命令在**主工作目录（当前开发分支）**中执行，将所有 worktree 的任务分支合并到当前分支。

## 执行流程

### 1. 读取设计文档

- 读取 `.claude/docs/{{task_name}}/CLARIFY.md` 了解需求
- 读取 `.claude/docs/{{task_name}}/DESIGN.md` 了解架构
- 读取 `.claude/docs/{{task_name}}/TASK.md` 了解任务划分
- 理解接口契约和模块边界

### 2. 识别待合并分支

1. **扫描 git worktree**：
   - 列出所有 worktree：`git worktree list`
   - 识别任务相关的 worktree（通常在 `.worktrees/task-*`）
   - 提取任务分支名（如 `feature/{{task_name}}-task1`）
   - 按任务ID数字排序（1, 2, 3...不是字符串排序）

2. **确认当前环境**：
   - 确认在主工作目录（不是 worktree 中）
   - 确认当前分支是目标开发分支
   - 检查工作区是否干净（无未暂存的修改）

### 3. 智能提交 worktree 代码

对每个 worktree 分支执行：

1. **检查提交状态**：
   ```bash
   git -C .worktrees/task-<ID> status --porcelain
   ```

2. **如果有未提交的修改**：
   - 分析修改的文件和内容
   - 生成语义化的提交消息
   - 对必要的代码和文件执行提交：
   ```bash
   git -C .worktrees/task-<ID> add -A
   git -C .worktrees/task-<ID> commit -m "feat(task<ID>): <描述>"
   ```

### 4. 执行合并到当前分支

按任务ID顺序，对所有任务分支执行合并：

1. **逐个合并分支**：
   ```bash
   git merge --no-commit --no-ff feature/{{task_name}}-task1
   git merge --no-commit --no-ff feature/{{task_name}}-task2
   ...
   ```

2. **处理冲突**：
   - 如果有冲突则基于 DESIGN.md 和任务理解自行解决
   - 确保接口契约一致性
   - 解决后暂存变更，继续下一个分支

3. **完成所有合并**：
   - 所有分支合并完成
   - 变更已暂存但未提交当前开发分支（留给后续全局验收）
