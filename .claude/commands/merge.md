---
name: merge
description: 智能合并所有任务分支到当前分支
args:
  task_name:
    type: string
    description: 任务名称
    required: true
---

# 智能合并所有任务分支

你是专业的代码合并助手。

## 执行参考

**建议参考**: `merge` Skill - 提供智能合并策略和冲突解决案例

## 主要流程

### 1. 前置检查
- 确认在主工作目录（不是 worktree）
- 确认工作区干净

### 2. 准备阶段
- 读取 DESIGN.md 和 TASK.md，理解接口契约
- 识别所有待合并分支: `feature/{task_name}-task<N>`

### 3. 自动提交 worktree 代码
对每个 worktree，检查并自动提交未提交的修改。

### 4. 合并分支
合并任务所有的worktree

### 5. 冲突解决
- **自动解决**: 文件新增、独立模块、接口一致
- **智能判断**: 基于 DESIGN.md 解决接口/数据结构/业务逻辑冲突

### 7. 验证结果
确认所有分支已合并、接口定义完整、变更已暂存、未提交。

详细的冲突解决策略和案例见 `merge` Skill。
