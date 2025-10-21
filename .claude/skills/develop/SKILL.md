---
name: develop
description: TDD-based code development standards and workflow - test-first approach with 80%+ coverage, code quality checks, and contract compliance
---

# 代码开发 Skill

## 概述

基于测试驱动开发 (TDD) 的代码实现流程，强调代码质量、契约遵守、完善的错误处理。

**核心能力**:
- TDD 测试优先开发
- 自动检查任务验收状态
- 代码质量标准检查
- 契约遵守验证

### 开发流程
```
理解任务 → 检查状态 → 编写测试 → 实现功能 → 重构优化 → 自我验证
```

## 核心规范

### 1. 测试优先 (TDD)

```
1. 读取 TASK.md 验收标准
2. 编写测试用例（应该失败）
3. 实现功能代码（让测试通过）
4. 运行测试验证
5. 重构优化
```

**测试覆盖要求**:
- 单元测试覆盖率 >= 80%
- 主要业务场景
- 边界条件
- 异常情况

### 2. 代码质量

- **函数长度**: ≤ 50 行
- **圈复杂度**: ≤ 10
- **注释**: 关键逻辑必须注释
- **命名**: 清晰表达意图

详见: `resources/code_standards.md`

### 3. 契约遵守

- 严格按照 TASK.md 的输入输出契约
- 接口签名与 DESIGN.md 一致
- 数据结构符合定义

### 4. 错误处理

- 所有错误必须处理
- 错误信息清晰
- 不吞没异常
- 合理使用 panic/error

## 详细流程

<details>
<summary>第一步: 理解任务</summary>

1. 读取 TASK.md 中的任务描述
2. 理解输入契约和依赖
3. 明确输出契约和产物
4. 确认验收标准

</details>

<details>
<summary>第二步: 检查任务状态</summary>

→ 执行首次开发

</details>

<details>
<summary>第三步: 准备环境</summary>

1. 确认工作在正确的 worktree (如果是并行模式)
2. 检查依赖是否满足
3. 创建必要的目录结构

</details>

<details>
<summary>第四步: 编写测试</summary>

1. **基于验收标准编写测试用例**
2. **覆盖主要场景和边界情况**
3. **测试应该失败** (红灯)


</details>

<details>
<summary>第五步: 实现功能</summary>

1. 编写最小可用代码
2. 让测试通过（绿灯）
3. 保持代码简洁
4. 遵循团队代码规范

</details>

<details>
<summary>第六步: 重构优化</summary>

1. 消除重复代码
2. 提取可复用函数
3. 优化性能
4. 补充注释和文档

</details>

<details>
<summary>第七步: 自我验证</summary>


</details>

## worktree 模式特别注意

在 worktree 中开发时:

- ✅ **只修改 worktree 中的代码**
- ✅ **在 worktree 中运行测试**
- ✅ **提交到 worktree 的分支**
- ❌ **不修改主仓库文件**
- ❌ **不修改 TASK.md 的验收状态** (由 verifier 负责)

## 质量检查清单

提交代码前必须检查:

- [ ] 所有测试通过
- [ ] 测试覆盖率 >= 80%
- [ ] 无 linter 错误
- [ ] 无 TODO 或 FIXME
- [ ] 代码已格式化
- [ ] 关键逻辑有注释
- [ ] 符合团队规范
- [ ] 输入输出契约满足
- [ ] 验收标准达成

## 资源文件

- **代码规范**: `resources/code_standards.md` - 详细的代码质量标准
- **状态检查**: `scripts/check_task_status.py` - 任务状态检查脚本

## 常见语言规范速查

### Go
- 错误处理: `if err != nil { return fmt.Errorf("failed: %w", err) }`
- 参数化查询: `db.Query("SELECT * FROM users WHERE id = ?", id)`
- 测试: `func TestXxx(t *testing.T) { ... }`

### JavaScript
- 错误处理: `try { await op() } catch (e) { throw new Error(...) }`
- Promise: `.then().catch(err => { ... })`
- 测试: `describe('功能', () => { it('场景', () => { ... }) })`

### Python
- 错误处理: `try: ... except Exception as e: raise ValueError(...)`
- with 语句: `with open('file') as f: ...`
- 测试: `def test_xxx(self): ...`

完整规范见 `resources/code_standards.md`

## 输出产物

- 功能代码文件
- 测试文件 (覆盖率 >= 80%)
- 必要的文档和注释
