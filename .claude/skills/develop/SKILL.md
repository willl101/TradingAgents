---
name: develop
description: PROACTIVE - Primary skill for implementing features, building systems, writing code, and developing functionality. Automatically judges task complexity - fast-tracks simple implementations while orchestrating parallel development for complex multi-module features. TRIGGER KEYWORDS (中英文): implement/实现, build/构建, create/创建, develop/开发, code/编码, add/添加, integrate/集成, 接入, write/编写, new/新增. Use when user requests any development work including new features, API integrations, system components, or multi-file changes. DO NOT use for simple file reads, searches, or Q&A about existing code.
---

# Develop Skill - 智能开发工作流

**首先判断**：
- 接收开发任务时，自动判断复杂度，简单任务：直接开发，不用看后续
- 复杂任务：按照后续复杂任务并行模式工作流


---

## 复杂任务并行模式工作流

**核心能力**:
- 智能判断任务复杂度
- 复杂任务：并行开发 + worktree 隔离
- 简单任务：直接开发 + 快速交付

完整的并行研发流程协调，支持复杂任务的并行开发。

<details>
<summary>阶段 1: 需求澄清</summary>

**检查**: `.claude/docs/{task_name}/CLARIFY.md` 是否存在

- 存在 → 验证完整性，继续
- 不存在 → 引导用户使用 `/clarify` 或在对话中澄清

**质量标准**:
- 功能需求明确无歧义
- 技术方案已确定
- 验收标准清晰可验证

</details>

<details>
<summary>阶段 2: 架构设计与任务分解</summary>

**目标**: 生成 DESIGN.md 和 TASK.md

**执行**:
1. 调用 `designer` Subagent
2. Designer 自动读取 `design` Skill
3. 生成完整的架构设计和任务分解

**输出**:
- `.claude/docs/{task_name}/DESIGN.md`
- `.claude/docs/{task_name}/TASK.md`

</details>

<details>
<summary>阶段 3: 并行开发所有任务</summary>

1. 解析 TASK.md，提取所有任务 ID，不能遗漏，
2. 为每个任务创建独立 worktree:
   ```bash
   git worktree add .worktrees/task-{id} -b feature/{task_name}-task{id}
   ```


**第三步：并行开发单个task**
**并行执行**（关键）：
- 使用 Task 工具**一次性并行调用所有** `implementer` Subagent
- 每个 Implementer 在独立 worktree 中工作
- subagent开发任务时不用考虑依赖关系，可以有因为依赖其它任务的报错

**开发-验收循环**:
```
Implementer(task1) → Verifier(task1) → [如有问题] → Implementer(task1)
Implementer(task2) → Verifier(task2) → [如有问题] → Implementer(task2)
...
(所有任务并行执行)
```

**第四步：完成度检测**

**在所有task开发完成后**：
```
1. 检查 TASK.md 中所有任务的状态
2. 统计：已完成 X / 总共 Y 个任务
3. 如果还有未完成任务继续并行开发
```

</details>

<details>
<summary>阶段 4: 智能合并</summary>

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
- 调用 `implementer` Subagent (修复模式)
- Implementer 读取验收遗留问题并修复

**第二轮全局验收**:
- 再次调用 `verifier` 更新文档状态

</details>

<details>
<summary>阶段 6: 清理与交付</summary>

**清理工作**:
1. 清理 worktrees: `rm -rf .worktrees/{task_name}*`
2. 修剪 worktree 列表: `git worktree prune`

**完成交付**

</details>
