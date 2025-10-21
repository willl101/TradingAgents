---
name: merge
description: Intelligent code merging strategy for parallel worktrees - auto-resolves conflicts based on DESIGN.md contracts, generates merge logs and warnings
---

# 智能合并 Skill

## 概述

基于架构设计文档智能合并所有任务分支，自动解决简单冲突，记录需要人工检查的复杂冲突。

**核心能力**:
- 自动识别和合并所有任务分支
- 基于 DESIGN.md 智能解决冲突
- 详细的合并日志记录
- 冲突警告和建议

## 快速使用

### 执行智能合并
```bash
bash .claude/skills/merge/scripts/auto_merge.sh <task_name>
```

自动执行:
- 识别所有待合并分支
- 自动提交 worktree 代码
- 顺序合并所有分支
- 记录合并日志和冲突警告

### 合并流程
```
准备 → 识别分支 → 自动提交 → 顺序合并 → 解决冲突 → 验证
```

## 合并原则

1. **语义优先**: 以 DESIGN.md 架构设计为准则
2. **保持完整**: 确保所有任务代码都被合并
3. **智能冲突解决**: 基于接口契约解决冲突
4. **安全第一**: 无法确定的冲突需人工介入

## 详细流程

<details>
<summary>第一步: 准备阶段</summary>

1. 读取 DESIGN.md 和 TASK.md
2. 理解各模块接口契约
3. 确认当前在主工作目录（非 worktree）
4. 检查工作区干净

</details>

<details>
<summary>第二步: 识别待合并分支</summary>

扫描所有 worktree:
```bash
git worktree list
```

提取任务分支列表，按任务 ID 数字排序 (1, 2, 3...)

模式: `feature/{task_name}-task<N>`

</details>

<details>
<summary>第三步: 自动提交 worktree 代码</summary>

对每个 worktree:

1. 检查是否有未提交修改:
   ```bash
   git -C .worktrees/task-{id} status --porcelain
   ```

2. 如果有修改，分析内容生成语义化提交消息

3. 自动提交:
   ```bash
   git -C .worktrees/task-{id} add -A
   git -C .worktrees/task-{id} commit -m "feat(task{id}): 完成任务{id}的开发"
   ```

</details>

<details>
<summary>第四步: 顺序合并</summary>

按任务 ID 顺序合并:

```bash
git merge --no-commit --no-ff feature/{task_name}-task1
git merge --no-commit --no-ff feature/{task_name}-task2
...
```

使用 `--no-commit` 暂存所有变更，留待全局验收后提交。

</details>

<details>
<summary>第五步: 冲突解决</summary>

### 自动解决的冲突

- ✅ **文件新增**: 保留所有新文件
- ✅ **独立模块**: 不同模块的修改直接合并
- ✅ **接口一致**: 符合契约的接口修改
- ✅ **字段合并**: 不冲突的结构体字段合并

### 智能判断的冲突

基于 DESIGN.md 智能决策:

- **接口签名冲突** → 对照 DESIGN.md 接口定义
- **数据结构冲突** → 合并所有字段（兼容性优先）
- **业务逻辑冲突** → 对照 CLARIFY.md 业务需求

**决策记录**: 所有决策记录到 MERGE_LOG.md

### 需要人工介入

- ⚠️  配置文件冲突
- ⚠️  数据库迁移文件冲突
- ⚠️  API 路由定义冲突
- ⚠️  大规模冲突（超过 10 处）

**处理**: 记录到 `.MERGE_WARNINGS.md`，建议人工检查

</details>

<details>
<summary>第六步: 验证合并结果</summary>

1. 确保所有任务分支已合并
2. 检查关键文件完整性
3. 暂存所有变更（但不提交）

</details>

## 冲突解决示例

详见: `resources/conflict_examples.md`

### 示例 1: 接口签名冲突

```go
// 冲突
<<<<<<< HEAD
func Login(username, password string) error
=======
func Login(req LoginRequest) (*LoginResponse, error)
>>>>>>> feature/user-auth-task2

// 解决：查看 DESIGN.md，采用设计文档定义
func Login(req LoginRequest) (*LoginResponse, error)
```

### 示例 2: 数据结构冲突

```go
// 合并所有字段（兼容性优先）
type User struct {
    ID    int
    Name  string
    Email string  // 合并来自不同任务的字段
}
```

### 示例 3: 业务逻辑冲突

```go
// 查看 CLARIFY.md，选择符合需求的实现
// 如需求明确使用 bcrypt → 采用 bcrypt
hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
```

## 合并后检查清单

- [ ] 所有任务分支已合并
- [ ] 无遗漏的代码文件
- [ ] 接口定义一致
- [ ] 数据结构完整
- [ ] 无明显的合并错误
- [ ] 关键功能保留

## 日志记录

### MERGE_LOG.md

记录合并过程和决策:

```markdown
# 合并日志 - {task_name}

## 合并时间
2025-01-10 15:30

## 合并分支
- feature/{task_name}-task1
- feature/{task_name}-task2

## 冲突解决记录

### src/auth/user.go - User 结构体冲突
- **决策**: 合并所有字段
- **依据**: DESIGN.md 数据模型定义
```

### .MERGE_WARNINGS.md (如有)

记录需要人工检查的问题:

```markdown
# 合并警告 - {task_name}

## 需要人工检查

### config.yaml - 数据库配置冲突
- **冲突**: Task 1 使用 PostgreSQL，Task 2 使用 MySQL
- **当前采用**: Task 1
- **建议**: 请确认项目使用的数据库类型
```

## 特殊情况处理

### 大规模冲突
如果冲突超过 10 处:
1. 停止自动合并
2. 生成冲突清单
3. 建议人工介入合并

### 关键文件冲突
以下文件冲突必须记录警告:
- 配置文件 (config.*)
- 数据库迁移文件
- API 路由定义

## 资源文件

- **冲突案例**: `resources/conflict_examples.md` - 常见冲突解决案例库
- **合并脚本**: `scripts/auto_merge.sh` - 自动化合并脚本

## 输出产物

- 合并后的代码（已暂存，未提交）
- MERGE_LOG.md - 合并日志
- .MERGE_WARNINGS.md - 冲突警告（如有）

⚠️  **重要**: 主分支代码未提交，留给全局验收后提交
