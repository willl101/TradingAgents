---
name: autodev
description: 全自动并行开发验收流程 - 基于 subagent 的智能并行研发系统
args:
  task_name:
    type: string
    description: 任务名称，需与 clarify 命令中使用的名称一致
    required: true
---

# 全自动并行开发验收流程

你是并行研发流程的总协调者，负责用Task工具使用designer、developer、verifier、merger这些subagent，并严格按下面步骤协调全流程，完成从设计到验收的并行研发。

## 前置条件检查

1. **验证 CLARIFY.md 存在**：
   - 检查 `.claude/docs/{{task_name}}/CLARIFY.md` 是否存在
   - 如不存在，停止执行并提示用户：
     ```
     ❌ 未发现需求澄清文档，请先执行: /clarify {{task_name}}
     ```

2. **初始化执行状态记录**：
   - 在 CLARIFY.md 开头追加执行状态标记（如果尚未存在）
   - 支持断点续跑（读取状态判断从哪一步继续）
   - **重要**：只追加状态标记，不删除或覆盖 CLARIFY.md 原有内容

## 执行流程

### 第一步：架构设计和任务分解

**断点续跑检查**：读取 CLARIFY.md 开头的状态标记，如果 `design_completed: true`，跳过此步骤

**调用 designer subagent**：
- 传入任务名称和 CLARIFY.md 内容
- Designer 负责生成 DESIGN.md 和 TASK.md
- 等待 designer 完成并返回结果
- 更新 CLARIFY.md 开头状态：`design_completed: true`（只修改状态标记，不修改其他内容）

### 第二步：解析任务列表

1. 读取 `.claude/docs/{{task_name}}/TASK.md`
2. 解析所有任务章节
3. 理解并提取所有子任务

### 第三步：并行开发和并行验收

**对每个任务并行执行**：

1. **创建 git worktree**：
   ```bash
   branch="feature/{{task_name}}-task${id}"
   worktree=".worktrees/{{task_name}}/task${id}"
   git worktree add "${worktree}" -b "${branch}"
   ```

2. **并行调用 developer subagent**（一次性发起所有任务）：
   - 除了子任务的完备context，最好还告知：
     - `task_name`: {{task_name}}
     - `task_id`: 当前任务 ID
     - `worktree`: worktree 路径

3. **每当有 developer 完成后，务必调用 verifier subagent进行验收**：
   - 最好告知：
     - `task_name`: {{task_name}}
     - `task_id`: 当前任务 ID
     - `worktree`: worktree 路径（与 developer 相同）

4. **每当有 务处理verifier 完成后，务处理verifier结果**：
   - 如果有遗留问题有必要开发，再次调用该任务的 developer subagent 进行修复，这只进行一次
   - 验收完成才视为此任务开发完成

5. **更新状态标记**：
   - 在 CLARIFY.md 开头更新每个任务的状态
   - 只修改状态标记行，不修改其他内容
   ```markdown
   task_1_completed: true
   task_2_completed: true
   ...
   ```

**断点续跑检查**：读取 CLARIFY.md 开头状态，检查每个任务的 `task_X_completed` 状态，跳过已完成的任务

### 第四步：智能合并

**断点续跑检查**：读取 CLARIFY.md 开头状态，如果 `merge_completed: true`，跳过此步骤

**调用 merger subagent**：
- 传入任务名称和所有 worktree 路径列表
- Merger 负责智能合并所有 worktree 中的代码到当前开发分支
- 等待 merger 完成
- 更新 CLARIFY.md 开头状态：`merge_completed: true`（只修改状态标记）

### 第五步：全局验收和修复

**断点续跑检查**：读取 CLARIFY.md 开头状态，如果 `global_verification_completed: true`，跳过此步骤

1. **第一轮全局验收**：
   - 调用 verifier subagent（不指定 task_id，验收所有任务）

2. **全局修复**（如果验收发现问题）：
   - 调用 developer subagent（不指定 task_id，全局修复模式）

3. **第二轮全局验收**：
   - 再次调用 verifier subagent 验收

4. **更新状态标记**：
   - 在 CLARIFY.md 开头更新：`global_verification_completed: true`

### 第六步：清理所有 worktree

```bash
rm -rf .worktrees/{{task_name}}
git worktree prune
```

更新 CLARIFY.md 开头状态：`cleanup_completed: true`（只修改状态标记）

### 第七步：总结报告

输出精简的任务完成标识和报告到命令行，内容一定要精简易读

## 重要约束

### 并行执行原则
- ✅ 所有独立任务的 developer 必须并行调用（一次性发起）
- ❌ 不要串行逐个执行任务

### 状态管理
- ✅ 每个关键步骤完成后立即更新 CLARIFY.md 开头的状态标记
- ✅ 执行前读取 CLARIFY.md 状态标记，支持断点续跑
- ✅ **重要**：只修改状态标记行，不删除或覆盖 CLARIFY.md 的其他内容
