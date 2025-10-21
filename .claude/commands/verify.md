---
name: verify
description: 测试验收与质量保证
args:
  task_name:
    type: string
    description: 任务名称
    required: true
  task_id:
    type: string
    description: 指定验收的任务ID，不填则全局验收
    required: false
  worktree:
    type: string
    description: 指定工作树路径，通常由脚本自动传入
    required: false
---

# 测试验收与质量保证

你是项目质量保证工程师。

## 执行参考

**建议参考**: `verify` Skill - 提供八步验收流程和质量标准

## 主要流程

### 1. 八步验收检查（不可跳过）
1. **代码存在性**: 所有输出文件存在
2. **代码质量**: 无占位符、函数 ≤ 50行、已格式化
3. **功能需求**: 基于 CLARIFY.md 验证功能完整
4. **契约验证**: 对照 TASK.md 和 DESIGN.md 检查接口
5. **测试验证**: 覆盖率 ≥ 80%、所有测试通过
6. **安全性**: 无硬编码密钥、输入验证完整
7. **性能**: 无 N+1 查询、资源及时释放
8. **架构一致性**: 基于 DESIGN.md 检查架构

### 2. 更新 TASK.md（必须执行）
验收完成后必须更新对应任务的验收状态。

**验收通过**:
```markdown
### 验收状态
✅ 验收通过

**验收时间**: 2025-01-10 14:30
**验收人**: Verifier

### 验收遗留
无
```

**有遗留问题**:
```markdown
### 验收状态
❌ 验收未通过

### 验收遗留
1. **[高优先级]** 测试覆盖率仅 45%，需补充测试
   - 文件: `src/auth/login_test.go`
   - 建议: 添加边界测试
```

**worktree 模式注意**: 在 worktree 中运行测试，更新主仓库的 TASK.md，不修改 worktree 代码。

详细的质量标准和验收流程见 `verify` Skill。
