---
name: clarify
description: PROACTIVE - Use when user request is vague, missing details, or has multiple possible interpretations. Automatically transforms unclear needs into clear specifications through intelligent Q&A. TRIGGER SIGNALS: generic terms (optimize/优化, improve/改进, system/系统), missing tech stack/API details (e.g., "接入XXX" without specs), unclear scope, no acceptance criteria, ambiguous requirements. ALWAYS use before dev skill if requirements are incomplete or underspecified.
---

# 需求澄清 Skill

## 概述

系统化的需求澄清流程，通过第一性原则识别问题、主动引导用户、提供建议答案，将模糊需求转化为明确的技术规范。

**核心能力**:
- 自动初始化需求文档
- 智能识别高/中/低优先级问题
- 提供基于项目现状的建议答案
- 渐进式深入，避免信息过载

## 快速使用

### 初始化文档
```bash
bash .claude/skills/clarify/scripts/init_clarify.sh <task_name> "<初始需求描述>"
```

生成文件: `.claude/docs/{task_name}/CLARIFY.md`

### 澄清流程

```
文档初始化 → 问题识别 → 智能问询 → 完整性检查 → 最终确认
```

## 核心原则

1. **第一性原则**: 识别所有模糊或不确定的问题
2. **主动引导**: 不被动等待，主动提出具体问题并提供建议
3. **控制节奏**: 每轮 3-5 个问题，避免信息过载
4. **智能决策**: 基于项目现状提供合理的默认选择

## 详细流程

<details>
<summary>第一步: 文档初始化</summary>

1. 确保目录存在: `.claude/docs/{task_name}/`
2. 执行初始化脚本或手动创建 CLARIFY.md
3. 读取用户提供的文档链接（如有）
4. 设置文档状态为 "澄清中"

**模板位置**: `resources/clarify_template.md`

</details>

<details>
<summary>第二步: 需求分析和问题识别</summary>

基于第一性原则分析:
- ✅ 功能需求是否明确无歧义?
- ✅ 技术实现方案是否确定?
- ✅ 验收标准是否清晰可验证?
- ✅ 边界和限制是否明确?
- ✅ 集成要求是否完整?

**问题优先级排序**:
1. **高优先级**: 影响架构设计的核心决策（如技术选型、架构模式）
2. **中优先级**: 影响实现细节的技术选择（如数据验证、性能指标）
3. **低优先级**: 优化和扩展相关（如国际化、主题定制）

**参考资料**: `resources/question_patterns.md` 包含常见问题模式库

</details>

<details>
<summary>第三步: 智能问询</summary>

**问题记录格式**:
```markdown
#### N. [问题标题] (高/中/低优先级)
**问题**: [具体问题描述]
**建议答案**: [基于项目现状的合理建议，说明理由]
**用户回答**: [等待用户填写]
```

**提问技巧**:
- ✅ 具体明确: "Token 有效期设置为多久?（建议: 15分钟 access + 7天 refresh）"
- ✅ 提供选项: "数据库选择: A) PostgreSQL  B) MySQL  C) MongoDB（建议PostgreSQL，理由...）"
- ✅ 给出理由: "建议使用JWT，因为它支持无状态扩展，适合前后端分离架构"
- ❌ 避免宽泛: "你想要什么功能?"
- ❌ 避免术语堆砌: "需要OAuth 2.0的Authorization Code Flow吗?"

**渐进式深入**:
- 第 1 轮: 3-5 个高优先级问题
- 根据用户回答继续提出后续问题
- 逐步完善需求细节

</details>

<details>
<summary>第四步: 完整性检查</summary>

**检查清单**:
- [ ] 功能需求明确
- [ ] 技术方案确定
- [ ] 验收标准清晰
- [ ] 边界明确
- [ ] 集成要求完整

**文档状态更新**:
- 更新 CLARIFY.md 完整性确认部分
- 设置状态为 "已完成"
- 记录最终确认时间

</details>

## 处理未回答的问题

如果用户未回答某些问题:
1. 检查是否有 "建议答案"
2. 如果有，默认采用建议答案
3. 在最终需求中注明 "基于建议答案"
4. 继续后续流程

## 资源文件

- **模板**: `resources/clarify_template.md` - CLARIFY.md 完整模板
- **问题库**: `resources/question_patterns.md` - 常见问题模式和提问技巧
- **脚本**: `scripts/init_clarify.sh` - 快速初始化文档

## 常见场景处理

### 场景 1: 需求模糊
**用户**: "我想要一个用户系统"

**澄清**:
1. 功能范围: 注册/登录/权限管理？
2. 用户类型: 单一角色还是多角色？
3. 认证方式: 账号密码还是第三方登录？

### 场景 2: 技术不确定
**用户**: "帮我实现一个认证系统"

**澄清**:
1. 技术栈: JWT、Session、OAuth？
2. 存储方案: 数据库类型？
3. 安全要求: 密码策略、Token 过期时间？

### 场景 3: 验收标准缺失
**用户**: "做一个登录功能"

**澄清**:
1. 成功标准: 什么样算登录成功？
2. 失败处理: 密码错误如何提示？
3. 性能要求: 响应时间要求？

## 输出产物

- `.claude/docs/{task_name}/CLARIFY.md` - 完整的需求澄清文档
  - 包含所有问题和答案
  - 最终需求（功能、技术、验收、边界、集成）
  - 完整性确认清单
