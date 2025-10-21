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

## 主要流程

### 1. 读取需求
读取 `.claude/docs/{task_name}/CLARIFY.md`，理解功能、技术、验收标准、边界和限制。

### 2. 架构设计
生成 DESIGN.md，尽量包含：
- 整体架构图 (mermaid)
- 核心组件和职责
- API 接口契约
- 数据结构定义
- 技术选型说明

### 3. 任务分解
生成 TASK.md，合理划分并行机会。

### 4. 初始化状态文件
创建 `.claude/docs/{task_name}/STATUS.json` 记录状态。

详细的架构设计方法和任务分解策略见 `design` Skill。
