---
name: verify
description: Eight-step quality verification checklist - validates code existence, quality, functionality, contracts, tests, security, performance, and architecture alignment
---

# 质量验收 Skill

## 概述

八步验收流程，确保代码质量、功能完整、架构一致。验收完成后更新 TASK.md 记录结果和遗留问题。

**核心能力**:
- 系统化的八步验收流程
- 自动化工具集成
- 标准化的问题记录格式
- TASK.md 状态自动更新

## 快速使用

### 运行自动化验收
```bash
bash .claude/skills/verify/scripts/run_verification.sh <task_id> [worktree_path]
```

自动执行:
- 运行所有测试
- 检查测试覆盖率
- 运行 Linter
- 检查敏感信息

### 验收流程
```
存在性 → 质量 → 功能 → 契约 → 测试 → 安全 → 性能 → 架构
```

## 验收原则

1. **客观公正**: 严格按标准判定
2. **详细记录**: 清晰描述所有问题
3. **建设性**: 提供具体改进建议
4. **可重复**: 验收过程可重现

## 八步验收流程

<details>
<summary>第一步: 代码存在性检查</summary>

- [ ] 所有声明的输出文件存在
- [ ] 文件路径正确
- [ ] 无遗漏的代码文件

基于 TASK.md 的"输出契约"检查。

</details>

<details>
<summary>第二步: 代码质量检查</summary>

- [ ] 无占位符代码 (TODO, FIXME, placeholder)
- [ ] 无伪代码或未实现函数
- [ ] 函数长度合理 (≤ 50行)
- [ ] 命名清晰易懂
- [ ] 关键逻辑有注释
- [ ] 代码已格式化

**自动化检查**:
```bash
# 搜索 TODO/FIXME
grep -r "TODO\|FIXME" src/

# Linter 检查
golangci-lint run  # Go
eslint .           # JavaScript
pylint src/        # Python
```

</details>

<details>
<summary>第三步: 功能需求验证</summary>

基于 CLARIFY.md 逐项检查:

- [ ] 所有功能需求已实现
- [ ] 业务逻辑正确
- [ ] 边界情况已处理
- [ ] 错误处理完善

**方法**: 对照 CLARIFY.md 的功能需求，逐项验证代码。

</details>

<details>
<summary>第四步: 契约验证</summary>

- [ ] **输入契约**: 依赖的接口使用正确
- [ ] **输出契约**: 产生的接口符合定义
- [ ] **数据结构**: 与 DESIGN.md 一致
- [ ] **接口签名**: 参数和返回值正确

**方法**: 对照 TASK.md 的输入输出契约和 DESIGN.md 的接口定义。

</details>

<details>
<summary>第五步: 测试验证</summary>

- [ ] 单元测试存在
- [ ] 测试覆盖率 >= 80%
- [ ] 所有测试通过
- [ ] 测试覆盖主要场景
- [ ] 边界情况有测试

**自动化检查**:
```bash
# Go
go test ./... -v
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# JavaScript
npm test -- --coverage

# Python
pytest --cov=src tests/
```

</details>

<details>
<summary>第六步: 安全性检查</summary>

- [ ] 无硬编码密钥或敏感信息
- [ ] 用户输入经过验证
- [ ] SQL 查询使用参数化
- [ ] 错误信息不泄露敏感数据

**自动化检查**:
```bash
# 敏感信息扫描
trufflehog git file://. --fail

# 代码安全扫描
semgrep --config auto
```

</details>

<details>
<summary>第七步: 性能检查</summary>

- [ ] 无明显性能问题
- [ ] 无 N+1 查询
- [ ] 大数据集使用分页
- [ ] 资源及时释放

**方法**: 代码审查，识别常见性能问题模式。

</details>

<details>
<summary>第八步: 架构一致性</summary>

基于 DESIGN.md 检查:

- [ ] 遵循架构设计
- [ ] 模块划分合理
- [ ] 技术选型一致
- [ ] 组件交互正确

**方法**: 对照 DESIGN.md 的架构图和组件定义。

</details>

## 验收结果更新

**必须更新 TASK.md 对应任务的"验收状态"和"验收遗留"章节**。

### 情况 A: 验收通过

```markdown
### 验收状态
✅ 验收通过

**验收时间**: 2025-01-10 14:30
**验收人**: Verifier Agent

### 验收遗留
无
```

### 情况 B: 有遗留问题

```markdown
### 验收状态
❌ 验收未通过

**验收时间**: 2025-01-10 14:30
**验收人**: Verifier Agent

### 验收遗留

1. **[高优先级]** 测试覆盖率仅 45%，需补充测试
   - 文件: `src/auth/login_test.go`
   - 建议: 添加边界情况和异常场景测试

2. **[中优先级]** 密码加密使用 MD5，需改为 bcrypt
   - 文件: `src/auth/password.go:42`
   - 建议: 使用 `bcrypt.GenerateFromPassword()`

3. **[低优先级]** 函数 validateUser 过长 (85行)
   - 文件: `src/auth/validator.go:15`
   - 建议: 拆分为多个小函数
```

## 遗留问题格式

每个问题必须包含:
1. **优先级标签**: [高优先级] / [中优先级] / [低优先级]
2. **问题描述**: 清晰具体
3. **文件位置**: 具体文件和行号
4. **改进建议**: 可操作的修复方案

## worktree 模式特别注意

- ✅ **在 worktree 中运行测试**
- ✅ **更新主仓库的 TASK.md**
- ❌ **不修改 worktree 中的代码**
- ❌ **不执行 git commit 或 merge**

## 资源文件

- **质量标准**: `resources/quality_standards.md` - 详细的质量标准定义
- **验收脚本**: `scripts/run_verification.sh` - 自动化验收脚本

## 输出产物

- 更新后的 TASK.md（包含验收状态和遗留问题）
- 测试报告和覆盖率报告
- Lint 检查报告
