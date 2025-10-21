---
name: autodev
description: Complete parallel development workflow for complex multi-module projects requiring 3+ independent tasks, architecture design, and worktree-based development
---

# 自动化研发 Skill

## 概述

完整的并行研发流程协调，支持复杂任务的并行开发。

**核心能力**:
- 智能判断任务复杂度
- 复杂任务：并行开发 + worktree 隔离
- 简单任务：直接开发 + 快速交付
- 断点续跑支持

## 复杂任务工作流

<details>
<summary>阶段 1: 需求澄清</summary>

**检查**: `.claude/docs/{task_name}/CLARIFY.md` 是否存在

- 存在 → 验证完整性，继续
- 不存在 → 引导用户使用 `/clarify` 或在对话中澄清

**质量标准**:
- 功能需求明确无歧义
- 技术方案已确定
- 验收标准清晰可验证

**完成后判断**:
- 根据需求复杂度决定使用"并行模式"还是"简单模式"

</details>

<details>
<summary>阶段 2: 架构设计与任务分解（仅复杂任务）</summary>

**目标**: 生成 DESIGN.md 和 TASK.md

**执行**:
1. 调用 `designer` Subagent
2. Designer 自动读取 `design` Skill
3. 生成完整的架构设计和任务分解

**输出**:
- `.claude/docs/{task_name}/DESIGN.md`
- `.claude/docs/{task_name}/TASK.md`
- `.claude/docs/{task_name}/STATUS.json`

**简单任务跳过此阶段**，直接进入开发。

</details>

<details>
<summary>阶段 3: 并行开发（复杂任务）</summary>

**前置准备**:
1. 解析 TASK.md，提取所有任务 ID
2. 为每个任务创建独立 worktree:
   ```bash
   git worktree add .worktrees/task-{id} -b feature/{task_name}-task{id}
   ```

**并行执行** (关键):
- 使用 Task 工具一次性并行调用所有 `developer` Subagent
- 每个 Developer 在独立 worktree 中工作

**开发-验收循环**:
```
Developer(task1) → Verifier(task1) → [如有问题] → Developer(task1)
Developer(task2) → Verifier(task2) → [如有问题] → Developer(task2)
...
(所有任务并行执行)
```

</details>

<details>
<summary>阶段 4: 智能合并（仅复杂任务）</summary>

**执行**:
1. 调用 `merger` Subagent
2. Merger 自动读取 `merge` Skill
3. 智能合并所有 worktree 到主分支

</details>

<details>
<summary>阶段 5: 全局验收与修复</summary>

**第一轮全局验收**:
- 调用 `verifier` Subagent (全局模式)
- Verifier 自动读取 `verify` Skill

**全局修复** (如有遗留问题):
- 调用 `developer` Subagent (修复模式)
- Developer 读取验收遗留问题并修复

**第二轮全局验收**:
- 再次调用 `verifier` 更新文档状态

</details>

<details>
<summary>阶段 6: 清理与交付</summary>

**复杂任务**:
1. 清理 worktrees: `rm -rf .worktrees/{task_name}*`
2. 修剪 worktree 列表: `git worktree prune`

</details>

## 断点续跑支持

**状态文件**: `.claude/docs/{task_name}/STATUS.json`

```json
{
  "task_name": "user-auth",
  "mode": "complex" | "simple",
  "status": "in_progress",
  "stages": {
    "clarify": {"status": "completed", "timestamp": "..."},
    "design": {"status": "completed", "timestamp": "..."},
    "development": {
      "status": "in_progress",
      "tasks": {
        "task_1": {"status": "completed", "verification": "passed"},
        "task_2": {"status": "in_progress"}
      }
    }
  }
}
```

执行前检查状态，跳过已完成阶段。

## 重要原则

1. **智能模式选择**: 根据任务复杂度选择合适模式
2. **并行开发**: 复杂任务优先使用并行开发保证速度和质量

## 使用示例

### 复杂任务
```
用户: "帮我实现一个完整的用户认证系统，包括注册、登录、Token管理和权限验证"

Claude:
1. 判断为复杂任务（4个独立模块）
2. 使用并行模式
3. 调用 designer → 生成 4 个任务
4. 并行调用 4 个 developer
5. 智能合并
6. 全局验收
```

### 简单任务
```
用户: "给User模型添加一个Email字段"

Claude:
1. 判断为简单任务（单一改动）
2. 使用简单模式
3. 直接调用 developer 在当前分支开发
4. 调用 verifier 验收
5. 交付
```
