# Claude Code Skills 优化设计方案

> 基于 Claude Code 官方最佳实践的 Skills 深度优化

## 一、官方 Skills 核心理念

### 1.1 Skills 定义

根据 Anthropic 官方文档：

> **Skills are organized packages of instructions, executable code, and resources that give Claude specialized capabilities for specific tasks.**

Skills 作为"专业能力包"，核心特性：

- **按需加载**: Progressive Disclosure 架构，只在需要时加载
- **能力封装**: 将指令、代码、资源组织为独立单元
- **自动发现**: Claude 基于 description 自动判断何时使用
- **Token 优化**: 避免在每次交互中重复加载相同内容

### 1.2 官方 Skills 结构

```
skill_name/
├── SKILL.md          # 必需：Claude 的指令文档
├── scripts/          # 可选：Python/JS 可执行代码
└── resources/        # 可选：模板、数据文件
```

**SKILL.md 的 Frontmatter**:
```yaml
---
name: skill_name          # 技能名称
description: 简洁的功能描述  # Claude 用于判断何时加载
---
```

### 1.3 Progressive Disclosure 模式

官方强调的核心模式：

1. **元数据优先**: name + description 足够简洁，让 Claude 快速判断
2. **分层组织**: 概述 → 详细指令 → 参考资料
3. **动态加载**: 只在明确需要时加载完整内容
4. **资源分离**: 将大型模板、数据分离到 resources/

## 二、当前实现分析

### 2.1 现有 Skills 列表

| Skill | 行数 | 职责 | 加载方式 |
|-------|------|------|----------|
| autodev | 127行 | 完整研发流程编排 | 命令/Subagent显式引用 |
| design | 141行 | 架构设计 + 任务分解 | Subagent显式引用 |
| develop | 194行 | 代码开发规范 | Subagent显式引用 |
| verify | 206行 | 验收检查清单 | Subagent显式引用 |
| merge | 242行 | 代码合并策略 | Subagent显式引用 |
| clarify | 251行 | 需求澄清方法 | 命令显式引用 |

### 2.2 当前实现的优点

✅ **统一命名**: 命令/Subagent/Skill 命名一致
✅ **职责清晰**: 每个 Skill 功能边界明确
✅ **复用设计**: Commands 和 Subagents 都引用 Skills
✅ **流程完整**: 覆盖需求→设计→开发→验收→合并全流程

### 2.3 与官方最佳实践的差距

#### 差距 1: Description 不够精准

**当前问题**:
```yaml
description: 完整的自动化研发工作流，从需求澄清到代码交付的全流程协调。当执行完整项目开发或使用 /autodev 命令时自动使用
```

**问题分析**:
- Description 包含"使用场景"描述 ("当执行...时自动使用")
- 官方建议 description 应该是**能力描述**，不是使用场景
- Claude 根据 description 判断加载时机，过长的描述反而降低匹配精度

**官方推荐**:
```yaml
description: Orchestrates complete software development lifecycle from requirements to delivery
```

#### 差距 2: 缺少 Progressive Disclosure 分层

**当前问题**:
- Skills 内容平铺，没有明确的"概述 → 详细 → 参考"分层
- 所有细节在首次加载时全部展示
- 未利用"按需深入"的优化空间

**官方推荐结构**:
```markdown
# Skill Name

## Overview (必须简洁)
核心能力 1-2 句话总结

## Core Instructions (中等详细)
主要步骤和原则

## Detailed Guidelines (按需查阅)
详细的规范和示例

## Resources (引用外部)
模板、清单、示例代码
```

#### 差距 3: 过度依赖显式引用

**当前问题**:
- 所有 Skills 都通过 Commands 或 Subagents **显式**加载
- 没有利用 Claude 的**自动发现**能力
- description 中的"自动使用"是注释，不是机制

**官方推荐**:
- 优化 description，让 Claude 在合适场景**自动**识别并加载
- 显式引用应该是**辅助机制**，不是唯一机制

#### 差距 4: 缺少可执行代码和资源

**当前实现**:
- 所有 Skills 只有 SKILL.md
- 没有 scripts/ 或 resources/ 目录
- 模板（如 CLARIFY.md 模板）直接写在 Skill 内

**官方推荐**:
- 大型模板应该放在 `resources/clarify_template.md`
- 可复用逻辑（如解析 TASK.md）可以写成 Python 脚本
- 保持 SKILL.md 的简洁性

#### 差距 5: 内容长度超标

**官方建议**: Skills < 500 行

**当前状态**:
- clarify: 251行 ✅
- merge: 242行 ✅
- verify: 206行 ✅
- develop: 194行 ✅
- design: 141行 ✅
- autodev: 127行 ✅

虽然都在 500 行内，但 clarify、merge、verify 已接近上限，可以进一步优化。

## 三、优化方案

### 3.1 优化目标

1. **提升自动发现能力**: 优化 description，让 Claude 自动识别使用场景
2. **实现渐进式披露**: 重组内容为"概述→指令→详细→资源"分层
3. **分离模板和资源**: 将大型模板移到 resources/
4. **引入可执行脚本**: 将可复用逻辑抽取为 Python 脚本
5. **精简核心内容**: SKILL.md 聚焦核心指令，细节放外部引用

### 3.2 优化原则

#### 原则 1: Description 精准化

**优化前**:
```yaml
description: 完整的自动化研发工作流，从需求澄清到代码交付的全流程协调。当执行完整项目开发或使用 /autodev 命令时自动使用
```

**优化后**:
```yaml
description: Orchestrates complete parallel development workflow from requirements clarification to code delivery
```

**改进点**:
- 移除中文（Claude 官方示例都是英文）
- 移除"使用场景"描述
- 保留核心能力关键词：orchestrates, parallel, workflow, requirements, delivery
- 长度从 58 字 → 14 词

#### 原则 2: 内容分层化

**优化前**（平铺结构）:
```markdown
---
name: verify
description: ...
---

## 验收原则
1. 客观公正
2. 详细记录
...

## 验收流程
### 第一步: 代码存在性检查
...
### 第二步: 代码质量检查
...
[继续到第八步]

## 验收结果更新
...

## 验收遗留问题格式
...

## 工具集成
...

## 验收标准参考
...
```

**优化后**（分层结构）:
```markdown
---
name: verify
description: Quality assurance checklist for code verification and acceptance
---

# Quality Verification Skill

## Overview
8-step verification process ensuring code quality, functionality, and architecture compliance.

## Core Workflow
1. Existence Check → 2. Quality Check → 3. Functionality → 4. Contracts →
5. Tests → 6. Security → 7. Performance → 8. Architecture

**Output**: Update TASK.md with verification status and issues list

## Detailed Instructions

<details>
<summary>Step 1: Existence Check</summary>

- [ ] All declared output files exist
- [ ] File paths correct
- [ ] No missing code files
</details>

<details>
<summary>Step 2-8: Click to expand</summary>
...
</details>

## Resources
- Tools: `resources/verification_tools.md`
- Standards: `resources/quality_standards.md`
- Update Format: `resources/task_update_template.md`
```

**改进点**:
- 添加 Overview 快速理解核心能力
- Core Workflow 一目了然看清流程
- 使用 `<details>` 折叠详细步骤（渐进式披露）
- 将大型模板和标准移到 resources/

#### 原则 3: 模板外置化

**优化前**:
```markdown
## CLARIFY.md 模板

\`\`\`markdown
# 需求澄清文档 - {task_name}

## 基本信息
- **任务名称**: {task_name}
- **创建时间**: 2025-01-10 10:00
...

[75行模板内容]
\`\`\`
```

**优化后**:

**SKILL.md**:
```markdown
## Clarification Process

**Step 1**: Initialize `.claude/docs/{task_name}/CLARIFY.md` using template

**Template**: `resources/clarify_template.md`
```

**resources/clarify_template.md**:
```markdown
# 需求澄清文档 - {task_name}

## 基本信息
...
[完整模板内容]
```

**改进点**:
- SKILL.md 从 251行 → ~120行
- 模板可独立维护和版本控制
- 模板可被其他工具复用

#### 原则 4: 脚本化逻辑

当前 develop Skill 中有这样的逻辑：

```markdown
## 判断是否需要开发

执行前必须读取 TASK.md 中的验收状态:

**情况 A: 已验收通过且无遗留**
→ 输出 "Task X 已验收通过，无需开发"，直接返回

**情况 B: 有遗留问题**
→ 读取遗留问题列表，执行修复开发

**情况 C: 无验收信息**
→ 执行首次开发
```

**可以脚本化**:

**scripts/check_task_status.py**:
```python
#!/usr/bin/env python3
import sys
import re

def check_task_status(task_md_path, task_id):
    """检查 TASK.md 中指定任务的验收状态

    Returns:
        - "passed": 验收通过，无遗留问题
        - "has_issues": 有遗留问题，返回问题列表
        - "no_verification": 无验收信息
    """
    with open(task_md_path, 'r') as f:
        content = f.read()

    # 解析任务章节
    pattern = f"## Task {task_id}:.*?(?=## Task |$)"
    match = re.search(pattern, content, re.DOTALL)

    if not match:
        return {"status": "not_found"}

    task_section = match.group(0)

    # 检查验收状态
    if "✅ 验收通过" in task_section and "验收遗留\n无" in task_section:
        return {"status": "passed"}
    elif "❌ 验收未通过" in task_section or "验收遗留" in task_section:
        # 提取遗留问题
        issues_match = re.search(r"### 验收遗留\n\n(.*?)(?=###|$)", task_section, re.DOTALL)
        issues = issues_match.group(1).strip() if issues_match else ""
        return {"status": "has_issues", "issues": issues}
    else:
        return {"status": "no_verification"}

if __name__ == "__main__":
    result = check_task_status(sys.argv[1], sys.argv[2])
    print(result)
```

**SKILL.md 简化为**:
```markdown
## Pre-Development Check

Run: `python .claude/skills/develop/scripts/check_task_status.py TASK.md {task_id}`

- `passed`: Skip development
- `has_issues`: Fix listed issues
- `no_verification`: Proceed with initial development
```

**改进点**:
- SKILL.md 更简洁（从 194行 → ~120行）
- 逻辑可测试、可复用
- 降低 Claude 理解复杂逻辑的负担

### 3.3 优化后的 Skills 结构

```
.claude/skills/
├── autodev/
│   ├── SKILL.md                    # 120行，核心编排逻辑
│   └── resources/
│       └── status_schema.json      # STATUS.json 模板
├── design/
│   ├── SKILL.md                    # 100行，设计原则和流程
│   └── resources/
│       ├── task_template.md        # TASK.md 模板
│       └── design_template.md      # DESIGN.md 模板
├── develop/
│   ├── SKILL.md                    # 100行，开发规范
│   ├── scripts/
│   │   └── check_task_status.py    # 任务状态检查脚本
│   └── resources/
│       └── code_standards.md       # 详细代码规范
├── verify/
│   ├── SKILL.md                    # 120行，验收流程
│   ├── scripts/
│   │   └── run_verification.sh     # 自动化验收脚本
│   └── resources/
│       ├── quality_standards.md    # 质量标准详细定义
│       ├── verification_tools.md   # 工具使用指南
│       └── task_update_template.md # TASK.md 更新模板
├── merge/
│   ├── SKILL.md                    # 120行，合并策略
│   ├── scripts/
│   │   └── auto_merge.sh           # 自动合并脚本
│   └── resources/
│       ├── conflict_examples.md    # 冲突解决案例库
│       └── merge_log_template.md   # 合并日志模板
└── clarify/
    ├── SKILL.md                    # 100行，澄清方法
    └── resources/
        ├── clarify_template.md     # CLARIFY.md 完整模板
        └── question_patterns.md    # 常见问题模式库
```

### 3.4 Description 优化对照表

| Skill | 优化前 (中文，冗长) | 优化后 (英文，精准) |
|-------|---------------------|---------------------|
| autodev | 完整的自动化研发工作流，从需求澄清到代码交付的全流程协调。当执行完整项目开发或使用 /autodev 命令时自动使用 | Orchestrates complete parallel development workflow from requirements clarification to code delivery |
| design | 系统架构设计和任务分解的规范与策略。进行架构设计或任务分解时自动使用 | Provides architecture design principles and parallel task decomposition strategies |
| develop | 代码开发的规范、流程和最佳实践。编写代码时自动使用 | Defines TDD-based development standards, code quality rules, and implementation workflow |
| verify | 代码验收的标准检查清单和流程。执行验收时自动使用 | Quality assurance checklist for code verification and acceptance testing |
| merge | 智能代码合并策略和冲突解决原则。执行合并时自动使用 | Smart code merging strategies and conflict resolution based on architecture contracts |
| clarify | 需求澄清的方法和流程，将模糊需求转化为明确规范。进行需求澄清时自动使用 | Systematic requirement clarification process transforming vague requests into clear specifications |

### 3.5 自动发现 vs 显式引用策略

**保留显式引用的场景**（Commands 和 Subagents 继续使用）:
- `/autodev` 命令 → 显式加载 `autodev` Skill
- `designer` Subagent → 显式加载 `design` Skill
- `developer` Subagent → 显式加载 `develop` Skill
- `verifier` Subagent → 显式加载 `verify` Skill
- `merger` Subagent → 显式加载 `merge` Skill

**利用自动发现的场景**（隐式触发）:
- 用户自然对话："帮我实现用户认证系统"
  → Claude 自动识别需要 `clarify` → `autodev` → `design` 等
- 用户问："如何分解这个复杂任务？"
  → Claude 自动加载 `design` Skill
- 用户说："这段代码有什么问题？"
  → Claude 自动加载 `verify` Skill

**机制**:
- 优化后的 description 包含关键词，Claude 根据上下文自动匹配
- 显式引用作为**强制加载**机制
- 自动发现作为**智能辅助**机制

## 四、优化效果预期

### 4.1 Token 优化

| 指标 | 优化前 | 优化后 | 改进 |
|------|--------|--------|------|
| **autodev** Skill | 127行 | ~120行 | -5% |
| **design** Skill | 141行 | ~100行 (模板外置) | -29% |
| **develop** Skill | 194行 | ~100行 (脚本化+资源外置) | -48% |
| **verify** Skill | 206行 | ~120行 (分层+资源外置) | -42% |
| **merge** Skill | 242行 | ~120行 (模板外置) | -50% |
| **clarify** Skill | 251行 | ~100行 (模板外置) | -60% |
| **总计** | 1161行 | ~660行 | **-43%** |

### 4.2 可维护性提升

✅ **模板独立维护**: 修改 CLARIFY.md 模板不需要改 Skill
✅ **逻辑可测试**: Python 脚本可以单独测试
✅ **资源可复用**: 其他工具也可以使用模板和脚本
✅ **分层清晰**: 快速理解核心流程，按需深入细节

### 4.3 自动发现能力提升

**优化前**:
- description 包含"使用场景"描述
- Claude 难以根据自然对话自动匹配

**优化后**:
- description 聚焦"能力关键词"
- Claude 更容易在隐式场景中自动加载

**测试场景**:
```
用户: "帮我把这个复杂功能拆分成可以并行开发的任务"
期望: Claude 自动加载 design Skill
实际: ✅ description 包含 "parallel task decomposition"，匹配成功
```

## 五、实施计划

### 阶段 1: 结构重组（不改变行为）

1. 为每个 Skill 创建 `resources/` 目录
2. 将模板移到 resources/ 文件
3. 在 SKILL.md 中引用外部资源
4. 验证功能无变化

### 阶段 2: 内容优化（提升效率）

1. 重写所有 Skills 的 description（英文+精准化）
2. 添加 Overview 章节
3. 使用 `<details>` 折叠详细内容
4. 验证加载速度提升

### 阶段 3: 脚本化（增强能力）

1. 编写 `check_task_status.py`
2. 编写 `run_verification.sh`
3. 编写 `auto_merge.sh`
4. 在 SKILL.md 中引用脚本
5. 验证自动化功能

### 阶段 4: 测试与调优

1. 测试显式引用场景（Commands/Subagents）
2. 测试自动发现场景（自然对话）
3. 对比优化前后的 Token 消耗
4. 根据测试结果微调

## 六、风险与注意事项

### 风险 1: 自动发现可能不稳定

**风险**: 优化后的 description 可能在某些场景无法被 Claude 自动识别

**缓解措施**:
- 保留显式引用机制作为主要方式
- 自动发现作为辅助增强
- 通过测试验证高频场景

### 风险 2: 外部资源可能不被加载

**风险**: 如果 Claude 不主动读取 resources/ 文件，优化失效

**缓解措施**:
- 在 SKILL.md 中明确说明 "Must read `resources/xxx.md`"
- 核心逻辑仍保留在 SKILL.md
- 只将"参考性"内容外置

### 风险 3: 脚本执行可能失败

**风险**: Python 脚本可能因环境问题无法执行

**缓解措施**:
- 脚本使用标准库，无第三方依赖
- 提供纯 SKILL.md 的备用逻辑
- 在 README 中说明环境要求

### 风险 4: 团队学习成本

**风险**: 优化后结构更复杂，团队需要学习

**缓解措施**:
- 保持向后兼容（Commands/Subagents 调用方式不变）
- 更新 README.md 详细说明
- 提供迁移指南

## 七、总结

### 核心改进

1. ✅ **Description 精准化**: 英文 + 能力关键词，提升自动发现
2. ✅ **内容分层化**: Overview → Core → Details → Resources
3. ✅ **模板外置化**: 大型模板移到 resources/
4. ✅ **脚本化逻辑**: 可复用逻辑抽取为 Python 脚本
5. ✅ **Token 优化**: 整体减少 43% 的 Skills 内容长度

### 符合官方最佳实践

- ✅ Progressive Disclosure 模式
- ✅ Description 精准且简洁
- ✅ 资源和脚本分离
- ✅ 保持 Skills < 500 行
- ✅ 支持自动发现和显式引用

### 向后兼容

- ✅ Commands 调用方式不变
- ✅ Subagents 调用方式不变
- ✅ 核心功能和流程不变
- ✅ 只是优化内部组织和效率

---

**下一步**: 根据本设计文档，依次实施 Skills 优化改造。
