---
name: merge
description: Intelligently merges parallel task branches from git worktrees into the main branch. Auto-resolves conflicts by consulting DESIGN.md API contracts and architecture decisions. Generates detailed merge logs and warnings for manual review. Use after all parallel tasks are implemented and verified.
---

# Merge Skill - Intelligent Integration

## Overview

Merge parallel task branches intelligently using DESIGN.md contracts as conflict resolution guide.

**Capabilities:**
- Auto-identify all task branches
- Commit uncommitted worktree changes
- Merge sequentially with contract-based conflict resolution
- Generate merge logs and warnings

## Workflow

1. **Prepare**: Read DESIGN.md and TASK.md
2. **Identify**: Find all `feature/{task_name}-taskN` branches
3. **Auto-commit**: Commit any uncommitted worktree changes
4. **Merge**: Sequential merge with `--no-commit` flag
5. **Resolve**: Apply contract-based conflict resolution
6. **Verify**: Check all tasks merged, key files intact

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
