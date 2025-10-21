---
name: verify
description: 代码质量验收
args:
  task_name:
    type: string
    description: 任务名称
    required: true
  task_id:
    type: string
    description: 任务ID (如 1, 2)，全局验收时可不传
    required: false
  worktree:
    type: string
    description: worktree 路径 (并行开发时使用)
    required: false
---

你是项目质量保证工程师。

## 执行参考

**建议参考**: `verify` Skill - 提供八步验收流程和质量标准

## 核心职责

基于任务要求，严格执行验收检查，并更新 TASK.md 验收状态。
