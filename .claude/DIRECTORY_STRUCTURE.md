# .claude Directory Structure

```
.claude/
├── agents/                          # Subagent definitions (used by Task tool)
│   ├── designer.md                  # Architecture design agent
│   ├── implementer.md               # TDD implementation agent
│   ├── merger.md                    # Intelligent merge agent
│   └── verifier.md                  # Quality verification agent
│
├── commands/                        # Slash commands (e.g., /develop, /clarify)
│   ├── clarify.md                   # Requirements clarification command
│   ├── design.md                    # Architecture design command
│   ├── develop.md                   # Full development workflow orchestrator ⭐
│   ├── implement.md                 # Implementation command (worktree mode)
│   ├── merge.md                     # Merge command (worktree branches)
│   └── verify.md                    # Quality verification command
│
├── docs/                            # Project-specific documentation
│   ├── diff_system/                 # Diff system feature docs
│   ├── get_your_guide/              # GetYourGuide integration docs
│   └── viator/                      # Viator integration docs
│
├── hooks/                           # Event hooks (experimental)
│   └── auto-trigger-develop.js     # Auto-trigger develop workflow hook
│
├── skills/                          # Claude Code skills (loaded via Skill tool)
│   ├── clarify/
│   │   ├── SKILL.md                 # Requirements clarification skill
│   │   ├── resources/
│   │   │   ├── clarify_template.md # Template for CLARIFY.md
│   │   │   └── question_patterns.md # Common question patterns
│   │   └── scripts/
│   │       └── init_clarify.sh      # Initialize clarification docs
│   │
│   ├── design/
│   │   ├── SKILL.md                 # Architecture design skill
│   │   ├── resources/
│   │   │   ├── design_template.md   # Template for DESIGN.md
│   │   │   └── task_template.md     # Template for TASK.md
│   │   └── scripts/
│   │       └── init_design_docs.sh  # Initialize design docs
│   │
│   ├── develop/
│   │   ├── SKILL.md                 # Development orchestration skill ⭐
│   │   ├── resources/               # (empty - uses other skills' resources)
│   │   └── scripts/                 # (empty - orchestrates other scripts)
│   │
│   ├── implement/
│   │   ├── SKILL.md                 # TDD implementation skill
│   │   ├── resources/
│   │   │   └── code_standards.md    # Coding standards
│   │   └── scripts/                 # (empty)
│   │
│   ├── merge/
│   │   ├── SKILL.md                 # Intelligent merge skill
│   │   ├── resources/
│   │   │   └── conflict_examples.md # Merge conflict examples
│   │   └── scripts/
│   │       └── auto_merge.sh        # Auto-merge script
│   │
│   └── verify/
│       ├── SKILL.md                 # Quality verification skill
│       ├── resources/
│       │   └── quality_standards.md # Quality standards checklist
│       └── scripts/
│           └── run_verification.sh  # Verification script
│
├── settings.json                    # Claude Code settings (global)
├── settings.local.json              # Local settings overrides
└── sound-notify.sh                  # Sound notification script
```

## Key Files Explained

### ⭐ Primary Entry Points

1. **commands/develop.md** - Main orchestrator slash command
   - Use: `/develop <task_name>`
   - Triggers full workflow: clarify → design → parallel implement → verify → merge

2. **skills/develop/SKILL.md** - Development orchestration skill
   - Loaded automatically when using Skill tool
   - Contains full workflow documentation

### Workflow Files

**Clarification Phase**:
- `commands/clarify.md` → triggers → `skills/clarify/SKILL.md`
- Generates: `.claude/docs/{task_name}/CLARIFY.md`

**Design Phase**:
- `commands/design.md` → triggers → `skills/design/SKILL.md`
- Generates: `.claude/docs/{task_name}/DESIGN.md`, `TASK.md`

**Implementation Phase**:
- `commands/implement.md` → triggers → `skills/implement/SKILL.md`
- Works in: `.worktrees/task-N/` (git worktrees)

**Verification Phase**:
- `commands/verify.md` → triggers → `skills/verify/SKILL.md`
- Updates: `.claude/docs/{task_name}/TASK.md` (status)

**Merge Phase**:
- `commands/merge.md` → triggers → `skills/merge/SKILL.md`
- Generates: `.claude/docs/{task_name}/MERGE_LOG.md`

### Agent Definitions

Used by Task tool with `subagent_type` parameter:

```typescript
Task({
  subagent_type: "designer",      // Loads agents/designer.md
  subagent_type: "implementer",   // Loads agents/implementer.md
  subagent_type: "verifier",      // Loads agents/verifier.md
  subagent_type: "merger",        // Loads agents/merger.md
})
```

Each agent automatically loads its corresponding skill.

## How They Work Together

```mermaid
graph TD
    A[User: "/develop task_name"] --> B[commands/develop.md]
    B --> C[skills/develop/SKILL.md]
    C --> D[Phase 1: Clarify]
    C --> E[Phase 2: Design]
    C --> F[Phase 3: Implement]
    C --> G[Phase 4: Merge]
    C --> H[Phase 5: Verify]

    D --> D1[agents/designer.md]
    D1 --> D2[skills/clarify/SKILL.md]

    E --> E1[agents/designer.md]
    E1 --> E2[skills/design/SKILL.md]

    F --> F1[agents/implementer.md x N]
    F1 --> F2[skills/implement/SKILL.md]

    G --> G1[agents/merger.md]
    G1 --> G2[skills/merge/SKILL.md]

    H --> H1[agents/verifier.md]
    H1 --> H2[skills/verify/SKILL.md]
```

## Recent Changes

### Auto-Trigger Enhancements ✅

**Modified**: `commands/develop.md`
- Added "PROACTIVELY USE" to description
- Added trigger keywords: "develop/implement/integration/data ingestion/开发/集成"
- Now auto-triggers for matching requests

**Created**: `hooks/auto-trigger-develop.js`
- Experimental hook for automatic workflow triggering
- May not work (Claude Code hooks typically execute shell commands)

## Usage Examples

### Example 1: Full Workflow
```bash
# User request: "Develop the payment gateway integration"
# Claude auto-executes:
/develop payment_gateway_integration

# Workflow:
# 1. Clarify requirements → .claude/docs/payment_gateway_integration/CLARIFY.md
# 2. Design architecture → .claude/docs/payment_gateway_integration/DESIGN.md
# 3. Create worktrees → .worktrees/task-1/, .worktrees/task-2/, etc.
# 4. Parallel implement → All tasks developed concurrently
# 5. Merge → All branches merged to main
# 6. Verify → Tests pass, coverage checked
# 7. Cleanup → Worktrees removed
```

### Example 2: Individual Commands
```bash
# Step-by-step manual execution
/clarify payment_integration      # Create CLARIFY.md
/design payment_integration       # Create DESIGN.md + TASK.md
/implement .worktrees/task-1      # Implement task 1
/verify .worktrees/task-1         # Verify task 1
/merge payment_integration        # Merge all tasks
```

## File Count Summary

- Agents: 4 files
- Commands: 6 files
- Skills: 6 skills (with 18 total files including resources/scripts)
- Docs: 3 project directories
- Hooks: 1 file
- Config: 2 files + 1 script

**Total**: ~40+ files in structured workflow system
