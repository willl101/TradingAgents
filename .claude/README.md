# .claude 核心架构

```
.claude/
│
├── commands/           # Slash 命令入口（用户调用）
│   ├── /clarify  ──────────┐
│   ├── /design   ──────────┤
│   ├── /develop ⭐────────┤  触发
│   ├── /implement ─────────┤    ↓
│   ├── /verify   ──────────┤
│   └── /merge    ──────────┘
│
├── skills/             # Skills 技能实现（核心逻辑）
│   ├── clarify/    ◄───── SKILL.md
│   ├── design/     ◄───── SKILL.md
│   ├── develop/  ⭐ ◄───── SKILL.md (编排器)
│   ├── implement/  ◄───── SKILL.md
│   ├── verify/     ◄───── SKILL.md
│   └── merge/      ◄───── SKILL.md
│
└── agents/             # Subagents 定义（Task工具使用）
    ├── designer.md      ◄─── 加载 design/clarify skills
    ├── implementer.md   ◄─── 加载 implement skill
    ├── verifier.md      ◄─── 加载 verify skill
    └── merger.md        ◄─── 加载 merge skill
```

## 三层架构关系

```
┌─────────────────────────────────────────────────────────────┐
│  Layer 1: Commands (用户入口)                                │
│                                                              │
│  用户: "/develop task_name"  或  "Develop xxx integration"   │
└────────────────────────┬────────────────────────────────────┘
                         │ 触发
                         ↓
┌─────────────────────────────────────────────────────────────┐
│  Layer 2: Skills (核心逻辑)                                  │
│                                                              │
│  skills/develop/SKILL.md  ← 编排整个工作流                   │
│    ├─ Phase 1: 需求澄清                                      │
│    ├─ Phase 2: 架构设计                                      │
│    ├─ Phase 3: 并行实现 (使用 agents)                        │
│    ├─ Phase 4: 智能合并                                      │
│    └─ Phase 5: 质量验证                                      │
└────────────────────────┬────────────────────────────────────┘
                         │ 调用
                         ↓
┌─────────────────────────────────────────────────────────────┐
│  Layer 3: Agents (并行执行)                                  │
│                                                              │
│  Task(subagent_type: "designer")    → agents/designer.md    │
│  Task(subagent_type: "implementer") → agents/implementer.md │
│  Task(subagent_type: "verifier")    → agents/verifier.md    │
│  Task(subagent_type: "merger")      → agents/merger.md      │
│                                                              │
│  每个 agent 自动加载对应的 skill                              │
└─────────────────────────────────────────────────────────────┘
```

## 执行流程示例

```
用户: "Develop payment_integration"
  ↓
/develop payment_integration
  ↓
skills/develop/SKILL.md 开始编排
  ↓
  ├─ Task(designer) → agents/designer.md → skills/clarify/SKILL.md
  │    └─ 生成: .claude/docs/payment_integration/CLARIFY.md
  │
  ├─ Task(designer) → agents/designer.md → skills/design/SKILL.md
  │    └─ 生成: DESIGN.md + TASK.md
  │
  ├─ Task(implementer) × 3 (并行) → agents/implementer.md → skills/implement/SKILL.md
  │    └─ 在 .worktrees/task-1/, task-2/, task-3/ 实现
  │
  ├─ Task(merger) → agents/merger.md → skills/merge/SKILL.md
  │    └─ 合并所有分支 → main
  │
  └─ Task(verifier) → agents/verifier.md → skills/verify/SKILL.md
       └─ 运行测试 + 检查覆盖率
```

## 核心文件说明

| 类型 | 文件 | 作用 | 关键特性 |
|------|------|------|----------|
| **Command** | `commands/develop.md` | 用户入口 | ⭐ PROACTIVELY USE<br>自动触发关键词检测 |
| **Skill** | `skills/develop/SKILL.md` | 编排逻辑 | 6阶段工作流<br>并行任务协调 |
| **Agent** | `agents/designer.md` | 设计 + 澄清 | 加载 design/clarify skills |
| **Agent** | `agents/implementer.md` | TDD实现 | 加载 implement skill |
| **Agent** | `agents/verifier.md` | 质量验证 | 加载 verify skill |
| **Agent** | `agents/merger.md` | 智能合并 | 加载 merge skill |

## 关键改进点 ✨

### 自动触发机制
```yaml
# commands/develop.md
description: PROACTIVELY USE for "develop/implement/integration/
             data ingestion/开发/集成" requests - Orchestrates
             full workflow clarify→design→parallel implement→
             verify→merge. Task name in snake_case. (project)
```

**触发关键词**：
- 英文: develop, implement, integration, data ingestion, build system
- 中文: 开发, 集成, 实现, 构建, 数据接入

**示例**：
- ✅ "Develop the payment system" → 自动执行 `/develop payment_system`
- ✅ "实现数据集成pipeline" → 自动执行 `/develop data_integration_pipeline`
- ❌ "Fix login bug" → 不触发（简单任务）
