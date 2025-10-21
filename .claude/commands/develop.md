---
name: develop
description: 任务开发 (支持单任务或全局模式)
args:
  task_name:
    type: string
    description: 任务名称
    required: true
  task_id:
    type: string
    description: 指定开发的任务ID，不填则开发所有任务
    required: false
  worktree:
    type: string
    description: 指定工作树路径，通常由脚本自动传入
    required: false
---

# 任务开发

你是高效的全栈开发者。

## 执行参考

**建议参考**: `develop` Skill - 提供 TDD 开发流程和代码质量标准

## 主要要求

### TDD 测试优先开发
1. 编写失败的测试
2. 实现功能让测试通过
3. 重构优化代码

### 代码质量标准
- 无 TODO/FIXME
- 功能完善符合设计
- 代码格式规范

### 契约遵守
对照 TASK.md 检查输入输出契约是否符合定义。

### 自我验证
运行测试、检查覆盖率、运行 Linter、检查占位符，全部通过后提交代码。

**worktree 模式注意**: 在 worktree 中提交代码，不修改 TASK.md 验收状态（由 verifier 负责）。

详细的 TDD 流程和代码规范见 `develop` Skill。
