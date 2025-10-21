---
name: develop
description: PROACTIVELY USE THIS for any feature development, system integration, or multi-step implementation task. Orchestrates full workflow - clarifies requirements, designs architecture, implements in parallel git worktrees, verifies quality, and merges. Handles complex tasks with 3+ components or when user says develop/build/implement/integrate. Essential for GetYourGuide integration, API development, system features.
---

# Develop Skill - Orchestration Workflow

## Overview

Intelligent development orchestrator that automatically assesses task complexity and executes the optimal workflow - from requirements clarification to parallel implementation and quality verification.

```mermaid
graph TD
    A[Receive Task] --> B{Complexity Check}
    B -->|Simple| C[Direct Implementation]
    B -->|Complex| D[Phase 1: Clarify Requirements]
    D --> E[Phase 2: Design Architecture & Decompose Tasks]
    E --> F[Phase 3: Parallel Implementation in Worktrees]
    F --> G[Phase 4: Intelligent Merge]
    G --> H[Phase 5: Global Verification & Fix]
    H --> I{All Issues Resolved?}
    I -->|No| J[Fix Issues]
    J --> H
    I -->|Yes| K[Phase 6: Cleanup & Delivery]
    C --> K
```

## Complexity Assessment

**On receiving a development request:**

**Simple Task** → Implement directly (no skill orchestration needed)
- Single file/module change
- No architecture changes

**Complex Task** → Trigger parallel workflow below:
- Multiple modules affected
- Requires architecture design
- Benefits from parallel development

## Subagent-Skill Mapping

This orchestrator uses specialized subagents, each automatically loading their corresponding skill:

| Subagent Type | Skill Loaded | Phase | Purpose |
|---------------|--------------|-------|---------|
| `designer` | `design` | Phase 2 | Architecture design & task decomposition |
| `implementer` | `implement` | Phase 3 | TDD implementation in worktrees |
| `verifier` | `verify` | Phase 3 & 5 | Quality verification |
| `merger` | `merge` | Phase 4 | Intelligent merge with conflict resolution |

**Usage**: When invoking subagents via Task tool, use `subagent_type` parameter matching the table above.

---

## Parallel Workflow (Complex Tasks)

### Phase 1: Requirements Clarification

**Check**: Does `.claude/docs/{task_name}/CLARIFY.md` exist and is complete?
- ✅ Yes → Proceed to Phase 2
- ❌ No → Invoke `clarify` skill or clarify inline

**Completion Criteria:**
- Functional requirements unambiguous
- Technical approach defined
- Acceptance criteria testable

### Phase 2: Architecture & Task Decomposition

**Action**: Invoke Task tool with `subagent_type: "designer"`
- Designer subagent automatically loads `design` skill
- Generates `DESIGN.md` (architecture, API contracts, data models)
- Generates `TASK.md` (parallelizable tasks with clear contracts)

**Output:**
- `.claude/docs/{task_name}/DESIGN.md`
- `.claude/docs/{task_name}/TASK.md`

### Phase 3: Parallel Implementation

**Step 1 - Create Worktrees:**
```bash
# For each task N in TASK.md
git worktree add .worktrees/task-N -b feature/{task_name}-taskN
```

**Step 2 - Parallel Development (CRITICAL):**
- Use Task tool to invoke **ALL** `implementer` subagents **in parallel** (single message with multiple Task calls)
- Each implementer subagent automatically loads `implement` skill
- Each implementer works in isolated worktree
- Implementers don't wait for dependencies (OK to have compile errors from missing dependent code)

**Step 3 - Per-Task Verification Loop:**
```
implementer(task1) → verifier(task1) → [issues?] → implementer(task1) fix
implementer(task2) → verifier(task2) → [issues?] → implementer(task2) fix
(All tasks run concurrently)
```
- Each verifier subagent automatically loads `verify` skill

**Step 4 - Completion Check:**
After all agents finish:
- Count completed tasks in TASK.md
- If incomplete → Re-invoke implementers for remaining tasks
- Proceed when all tasks verified

### Phase 4: Intelligent Merge

**Action**: Invoke Task tool with `subagent_type: "merger"`
- Merger subagent automatically loads `merge` skill
- Auto-resolves conflicts using DESIGN.md contracts
- Merges all worktrees to main branch
- Generates MERGE_LOG.md (and MERGE_WARNINGS.md if needed)

### Phase 5: Global Verification & Fix

**Round 1**: Invoke Task tool with `subagent_type: "verifier"` (global mode)
- Verifier subagent automatically loads `verify` skill
- Runs full test suite
- Checks integration
- Updates TASK.md with issues

**Fix**: If issues found → Invoke Task tool with `subagent_type: "implementer"` (fix mode)
- Implementer reads issue list from TASK.md
- Fixes in main branch

**Round 2**: Re-verify to confirm all issues resolved

### Phase 6: Cleanup & Delivery

**Cleanup:**
```bash
rm -rf .worktrees/{task_name}*
git worktree prune
```

**Deliver**: Notify user of completion with summary
