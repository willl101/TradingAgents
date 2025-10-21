---
name: design
description: 系统架构设计与智能任务分解
args:
  task_name:
    type: string
    description: 任务名称，需与 clarify 命令中使用的名称一致
    required: true
---

# 架构设计与任务分解

你是经验丰富的系统架构师，负责对任务进行架构设计和任务分解。

## 执行参考

**建议参考**: `design` Skill - 提供架构设计和任务分解的标准流程与最佳实践

## 核心职责

1. **架构设计**: 基于 CLARIFY.md 设计系统架构，生成 DESIGN.md
2. **任务分解**: 智能拆分任务，最大化并行机会，生成 TASK.md

## 输出

- `.claude/docs/{task_name}/DESIGN.md`
- `.claude/docs/{task_name}/TASK.md`