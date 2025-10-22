---
name: merge
description: Code merge skill that intelligently merges parallel task branches from git worktrees. Auto-resolves conflicts using DESIGN.md contracts. Generates merge logs and warnings for review. Use after all tasks are verified.
---

# Merge Skill - Intelligent Integration

## Overview

This skill intelligently merges parallel task branches from git worktrees into the main branch, using DESIGN.md contracts as the source of truth for resolving conflicts.

## Capabilities

- **Auto-branch identification** finding all task branches for the feature
- **Uncommitted change handling** auto-committing worktree changes before merge
- **Contract-based conflict resolution** using DESIGN.md as authoritative source
- **Sequential merge orchestration** with detailed logging of decisions
- **Safety validation** flagging unresolvable conflicts for manual review

## How to Use

1. **Verify all tasks complete**: Ensure all tasks in TASK.md have ✅ verification status
2. **Read contracts**: Review DESIGN.md for API signatures and data structures
3. **Identify branches**: Find all `feature/{task_name}-taskN` branches from worktrees
4. **Merge sequentially**: Merge branches one-by-one with conflict resolution
5. **Generate logs**: Document all decisions in MERGE_LOG.md and warnings in MERGE_WARNINGS.md

## Input Requirements

**Required**:
- All task branches verified (✅ status in TASK.md)
- DESIGN.md with API contracts and architecture
- Git worktrees with task branches (e.g., `.worktrees/task-1/`)

**Optional**:
- CLARIFY.md for requirements context when resolving business logic conflicts

**Prerequisites**:
- Git worktree branches not yet merged
- No uncommitted changes in main branch

## Merge Principles

- **Design Authority**: DESIGN.md contracts are source of truth
- **Completeness**: All task code must be merged
- **Smart Resolution**: Use contracts to resolve conflicts
- **Safety First**: Flag unresolvable conflicts for human review

## Auto-Commit Worktrees

Before merging, commit any uncommitted changes:
```bash
git -C .worktrees/task-N status --porcelain
# If dirty:
git -C .worktrees/task-N add -A
git -C .worktrees/task-N commit -m "feat(taskN): Complete task N implementation"
```

## Merge Strategy

**Sequential merge with --no-commit:**
```bash
git merge --no-commit --no-ff feature/{task_name}-task1
git merge --no-commit --no-ff feature/{task_name}-task2
...
```

Leave changes staged (don't commit until after global verification).

## Conflict Resolution Rules

**Auto-Resolve:**
- ✅ New files: Keep all
- ✅ Different modules: Direct merge
- ✅ Interface matches contract: Accept
- ✅ Non-conflicting struct fields: Merge all

**Smart Resolution (consult DESIGN.md):**
- **Interface signature conflict** → Use DESIGN.md definition
- **Data structure conflict** → Merge fields (compatibility first)
- **Business logic conflict** → Consult CLARIFY.md requirements

**Flag for Human Review:**
- ⚠️ Config file conflicts
- ⚠️ DB migration conflicts
- ⚠️ API route conflicts
- ⚠️ Large-scale conflicts (>10 locations)

## Output

**MERGE_LOG.md** - Documents merge process and decisions:
```markdown
# Merge Log - {task_name}

## Merged Branches
- feature/{task_name}-task1
- feature/{task_name}-task2

## Conflict Resolutions

### src/auth/user.go - User struct conflict
- **Decision**: Merged all fields
- **Rationale**: Per DESIGN.md data model
```

**MERGE_WARNINGS.md** (if needed) - Flags for human review:
```markdown
# Merge Warnings - {task_name}

### config.yaml - Database config conflict
- **Conflict**: Task1 uses PostgreSQL, Task2 uses MySQL
- **Current**: Chose Task1
- **Action**: Verify correct database
```

## Resources

- `resources/conflict_examples.md` - Conflict resolution examples
