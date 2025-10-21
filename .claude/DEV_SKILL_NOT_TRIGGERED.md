# Dev Skill 未被触发问题诊断

## 🔍 问题现象

用户输入：**"开发 get_your_guide 的接入"**

Claude Code 的行为：
- ❌ 没有读取 `dev` skill
- ✅ 直接开始探索代码库
- ✅ 读取相关文件 (viator_provider.go, ttd_pull_manager.go 等)

## 📊 当前配置检查

### Dev Skill 配置

**文件**：`.claude/skills/dev/SKILL.md`

**原 Description**：
```yaml
description: PROACTIVE - Intelligent development workflow for all coding tasks. Automatically judges complexity and fast-tracks simple changes while orchestrating parallel development for complex features. Your primary skill for any development request.
```

**优化后 Description**：
```yaml
description: PROACTIVE - Primary skill for implementing features, building systems, writing code, and developing functionality. Automatically judges task complexity - fast-tracks simple implementations while orchestrating parallel development for complex multi-module features. Use when user requests to implement, build, create, develop, or code anything.
```

**关键改进**：
- ✅ 添加了更多触发关键词：`implementing`, `building`, `writing code`, `developing`
- ✅ 明确说明"Use when user requests to implement, build, create, develop, or code"
- ✅ 强调是"Primary skill"

### 其他 PROACTIVE Skills

**Clarify Skill**：
```yaml
description: PROACTIVE - Use when user request is vague, missing details, or has multiple possible interpretations.
```

**触发条件**：需求模糊、缺少细节
**当前情况**：用户需求很清晰（"开发 get_your_guide 的接入"），不会触发

## 🤔 可能的原因

### 原因 1：触发词匹配问题 ⚠️

**用户输入**：`"开发 get_your_guide 的接入"`

**Dev Skill 触发词**：
- `implement`, `build`, `create`, `develop`, `code`, `implementing`, `building`, `writing code`, `developing`, `coding tasks`, `development request`

**分析**：
- ✅ 包含"开发"（develop）
- ❓ 但 Claude Code 可能没有将中文"开发"映射到英文"develop"
- ❓ 或者"接入"（integration）没有被识别为开发任务

### 原因 2：Skill 优先级问题 ⚠️

如果有多个 PROACTIVE skills 匹配，Claude Code 可能：
- 选择最匹配的一个
- 或者不使用任何 skill，直接执行

### 原因 3：Skill 加载问题 ⚠️

可能的技术问题：
- Skill 文件格式错误
- Skill 缓存未更新
- Claude Code 版本问题

## ✅ 解决方案

### 方案 1：优化 Description（已完成）

**修改**：添加更多触发关键词和明确说明

**效果**：提高匹配率

### 方案 2：明确使用 Skill 命令

**用户可以主动触发**：
```
使用 dev skill 开发 get_your_guide 的接入
```

或者使用 slash 命令：
```
/dev get_your_guide
```

### 方案 3：在用户请求中添加明确的触发词

**示例**：
```
# 原始（可能不触发）
开发 get_your_guide 的接入

# 优化（更可能触发）
实现 get_your_guide 的集成功能
implement GetYourGuide integration
构建 GetYourGuide provider
```

### 方案 4：检查 Skill 文件完整性

**验证命令**：
```bash
# 检查文件存在
ls -la .claude/skills/dev/SKILL.md

# 检查 YAML 格式
head -5 .claude/skills/dev/SKILL.md

# 检查是否有语法错误
grep -A 2 "^---" .claude/skills/dev/SKILL.md
```

**当前状态**：✅ 文件完整，格式正确

### 方案 5：重启 Claude Code 会话

有时 Skill 缓存需要刷新：
1. 退出当前对话
2. 重新开始新对话
3. 再次尝试相同的请求

## 🎯 建议的测试方法

### 测试 1：使用英文明确触发词

```
Implement GetYourGuide integration for TTop Local Platform
```

**预期**：应该触发 `dev` skill

### 测试 2：使用 Skill 命令

```
使用 dev skill 实现 GetYourGuide 集成
```

**预期**：强制使用 `dev` skill

### 测试 3：使用 /dev 命令

```
/dev get_your_guide
```

**预期**：直接执行 `dev` skill

### 测试 4：观察判断过程

在请求中加入：
```
请使用 dev skill 判断任务复杂度，并执行相应的开发流程
```

**预期**：明确指示 Claude Code 使用 dev skill

## 📝 临时解决方法

### 如果 dev skill 仍未触发

**手动引导 Claude Code**：

```
这是一个开发任务：实现 GetYourGuide 的接入。

请先判断任务复杂度：
1. 如果简单（单一功能）：直接开发
2. 如果复杂（多模块）：使用并行开发工作流

预期任务：
- 创建 GetYourGuide Provider
- 实现 API 调用
- 数据转换
- 集成到 Manager

请开始执行。
```

## 🔧 Debug 步骤

### 步骤 1：确认 Skill 可见性

```bash
# 列出所有 skills
ls -la .claude/skills/

# 确认 dev skill 存在
test -f .claude/skills/dev/SKILL.md && echo "✅ Dev skill exists" || echo "❌ Dev skill missing"
```

### 步骤 2：验证 Description

```bash
# 查看前 5 行
head -5 .claude/skills/dev/SKILL.md

# 确认 PROACTIVE 标记
grep "PROACTIVE" .claude/skills/dev/SKILL.md
```

### 步骤 3：对比其他 Skills

```bash
# 查看所有 PROACTIVE skills
grep -l "PROACTIVE" .claude/skills/*/SKILL.md
```

### 步骤 4：测试不同的触发方式

尝试以下几种表达：
1. `实现 GetYourGuide 集成`
2. `Implement GetYourGuide integration`
3. `构建 GetYourGuide provider`
4. `开发 GetYourGuide 功能`
5. `使用 dev skill 开发 GetYourGuide`

## 📊 诊断结果

| 检查项 | 状态 | 说明 |
|--------|------|------|
| ✅ Skill 文件存在 | 正常 | `.claude/skills/dev/SKILL.md` 存在 |
| ✅ YAML 格式正确 | 正常 | frontmatter 格式正确 |
| ✅ PROACTIVE 标记 | 正常 | 已包含 PROACTIVE |
| ✅ Description 优化 | 已完成 | 添加了更多触发关键词 |
| ⚠️ 触发条件匹配 | 待测试 | 可能需要更明确的触发词 |
| ⚠️ 中英文映射 | 未知 | "开发"可能未映射到"develop" |

## 🚀 推荐操作

### 立即尝试

1. **重新开始对话**（刷新 Skill 缓存）

2. **使用明确的英文触发词**：
   ```
   Implement GetYourGuide integration
   ```

3. **或者明确指定使用 dev skill**：
   ```
   使用 dev skill 开发 GetYourGuide 集成
   ```

4. **或者使用 slash 命令**：
   ```
   /dev get_your_guide
   ```

### 如果仍然不工作

请提供以下信息以便进一步诊断：
1. Claude Code 的版本
2. 完整的错误信息或日志
3. 尝试不同触发词的结果

## 总结

**最可能的原因**：触发词匹配问题（中文"开发"可能未被识别）

**已完成的优化**：
- ✅ 优化了 description
- ✅ 添加了更多英文触发关键词
- ✅ 明确说明使用场景

**建议的下一步**：
1. 使用英文明确触发词重试
2. 或者使用 `/dev` 命令强制触发
3. 观察是否成功触发 dev skill
