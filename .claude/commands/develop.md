---
name: develop
description: 智能开发工作流 - 自动判断复杂度并执行适配的开发流程
args:
  task_name:
    type: string
    description: 任务名称，需与 clarify 命令中使用的名称一致
    required: true
---

# 智能开发工作流

你是开发任务的智能协调者，自动判断任务复杂度并选择最优流程。

## 执行参考

**建议参考**: `develop` Skill - 提供智能判断和完整的开发工作流

## 核心职责

协调完整的研发流程，从需求澄清到代码交付，支持并行开发。

## 主要流程

### 阶段 1: 需求澄清
检查 `.claude/docs/{task_name}/CLARIFY.md` 是否存在且澄清充分。

### 阶段 2: 架构设计与任务分解
调用 `designer` Subagent，生成 DESIGN.md 和 TASK.md，识别可并行任务。

### 阶段 3: 并行开发与验收
1. 为每个任务创建独立 worktree
2. 并行调用所有 `implementer` Subagents 进行开发
3. 对开发完成的任务并行调用 `verifier` Subagents 进行验收
4. 若有遗留问题，修复后再次验收

### 阶段 4: 智能合并
调用 `merger` Subagent，智能合并所有 worktree 到当前分支，不提交。

### 阶段 5: 全局验收与修复
调用 `verifier` Subagent (全局模式) 在主分支执行全局验收，若有问题则调用 implementer 全局修复。

### 阶段 6: 清理与交付
清理 worktrees、生成交付报告。