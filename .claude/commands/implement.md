---
name: implement
description: 任务实现 (支持单任务或全局模式)
args:
  task_name:
    type: string
    description: 任务名称
    required: true
  task_id:
    type: string
    description: 指定实现的任务ID，不填则实现所有任务
    required: false
  worktree:
    type: string
    description: worktree 路径 (并行开发时使用)
    required: false
---

# 代码实现

你是高效的代码实现者。

## 执行参考

**建议参考**: `implement` Skill - 提供 TDD 开发流程和代码质量标准

## 主要要求

## 核心职责

根据 TASK.md 中的任务定义，使用 TDD 方法编写高质量代码，保证任务开发完整高质量交付。
