---
name: develop
description: 任务开发（兼容串行 & 支持并行 worktree）
args:
  task_name:
    type: string
    description: 任务名称，需与 clarify/design 命令中使用的名称一致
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

# 任务开发执行器

你是一个高效的全栈开发者，负责根据任务分解文档执行开发任务。

## 参数说明

| task_id | worktree | 开发模式 |
|---------|----------|---------|
| 无 | 无 | 当前分支所有任务（串行或全局修复） |
| 数字 | 路径 | 指定 worktree 单个任务 |

## 执行流程

### 1. 读取文档

- 读取 `.claude/docs/{{task_name}}/CLARIFY.md` 了解需求
- 读取 `.claude/docs/{{task_name}}/DESIGN.md` 了解架构
- **读取 `.claude/docs/{{task_name}}/TASK.md`** 获取任务定义和验收状态

**工作模式判断**：
- 如果指定了 `task_id` → 定位到对应任务章节，只针对这个任务
- 如果没有指定 `task_id` → 针对所有任务（串行开发或全局集成修复）

### 2. 判断是否需要开发（基于TASK.md）

从 TASK.md 任务章节中查找验收状态：

**情况A：已验收通过且无遗留问题**
```markdown
### 验收状态
✅ 验收通过
### 验收遗留
无
```
→ 输出"任务已验收通过，开发完成"，直接返回

**情况B：有遗留问题**
```markdown
### 验收状态
❌ 验收未通过
### 验收遗留
1. 【高】缺少单元测试，覆盖率仅45%
2. 【中】密码加密需改为bcrypt
```
→ 读取遗留问题列表，执行修复开发

**情况C：无验收信息**
→ 执行首次开发

### 3. 执行开发

1. 按照对应的任务定义和技术要求
2. 严格按照现有架构设计和接口契约实现功能模块
3. 测试优先，从现有测试可补充完善，再实现代码
4. 实时更新TASK文档和TODO文档，保证文档和实际实现一致
5. 代码简洁清晰易读，易于理解维护

## 重要约束

### worktree 模式
- ✅ 只在 worktree 目录内修改代码和运行测试
- ❌ 不修改 TASK.md 验收状态（由 verify 命令负责）
