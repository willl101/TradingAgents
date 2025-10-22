---
name: develop
description: PROACTIVELY USE THIS SKILL for any feature development, data integration, system implementation, or multi-step development task (including 开发/集成/实现/构建 requests). Orchestrates full workflow - clarifies requirements, designs architecture, implements in parallel git worktrees, verifies quality, and merges. Essential for data ingestion pipelines, API integrations, and complex features. Use /develop for explicit control. (project)
---

# Develop Skill - Orchestration Workflow

## Overview

This skill orchestrates the complete development lifecycle for complex features, coordinating requirements clarification, architecture design, parallel implementation in git worktrees, quality verification, and intelligent merging.

## Capabilities

- **Complexity assessment** to determine simple vs. complex development approach
- **Requirements clarification** ensuring specifications are complete before design
- **Parallel task orchestration** managing multiple concurrent implementations
- **Quality verification loops** ensuring each task and final integration meets standards
- **Intelligent merging** resolving conflicts using architecture contracts
- **Worktree lifecycle management** creating, using, and cleaning up isolated branches

## How to Use

1. **Assess complexity**: Determine if task is simple (direct implementation) or complex (full workflow)
2. **Clarify requirements**: Ensure CLARIFY.md exists and is complete, or create it
3. **Orchestrate phases**: Execute 6-phase workflow using specialized subagents
4. **Monitor progress**: Track task completion and verification status
5. **Deliver results**: Clean up worktrees and summarize completion

## Input Requirements

**Required**:
- Task name (alphanumeric with underscores)

**Optional**:
- High-level feature description or requirements
- Existing CLARIFY.md (will be created if missing)
- Architecture constraints or preferences

**Prerequisites**:
- Git repository initialized
- `.claude/docs/` directory exists (created if needed)
- All required development tools (tests, linter) configured

## Output Artifacts

**Generated files**:
- `.claude/docs/{task_name}/CLARIFY.md` - Requirements specification
- `.claude/docs/{task_name}/DESIGN.md` - Architecture and API contracts
- `.claude/docs/{task_name}/TASK.md` - Task breakdown with verification status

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

## Task Completion Requirements

**MANDATORY COMPLETION RULE**: All tasks in TASK.md must be completed to 100% unless explicitly marked.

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

**Step 1 - Create ALL Worktrees:**
```bash
# Create worktrees for all tasks in TASK.md
TASK_COUNT=$(grep -c "^## Task" .claude/docs/{task_name}/TASK.md)
for i in $(seq 1 $TASK_COUNT); do
  git worktree add .worktrees/task-$i -b feature/{task_name}-task$i
done
```

**Step 2 - Parallel Development (CRITICAL):**
- **MUST** invoke **ALL** `implementer` subagents in **one message** (N Task calls)
- Do NOT batch or delay tasks due to dependencies
- Each implementer works in isolated worktree
- IDL/import/type errors from missing dependencies are acceptable

**Step 3 - Per-Task Verification Loop:**
```
implementer(task1) → verifier(task1) → [issues?] → implementer(task1) fix
implementer(task2) → verifier(task2) → [issues?] → implementer(task2) fix
(All tasks run concurrently)
```
- Each verifier subagent automatically loads `verify` skill

**Step 4 - Completion Check:**
- Count completed tasks in TASK.md
- **REQUIREMENT**: ALL tasks must be completed (100%)
- If any task incomplete → Re-invoke implementers for failed/incomplete tasks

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

**Deliver**: Notify user of completion with concise summary

## Example Usage

### Scenario 1: GetYourGuide Integration (Complex Feature)
**User request**: "Develop the GetYourGuide integration system"
**Workflow execution**:

**Phase 1 - Clarify Requirements**:
- Check: No existing CLARIFY.md found
- Create CLARIFY.md with questions:
  - Q1: Which GetYourGuide APIs needed? (Activities search, Booking, Reviews)
  - Q2: Authentication method? (API key)
  - Q3: Data synchronization? (Real-time vs batch)
- User answers, finalize requirements

**Phase 2 - Design Architecture**:
- Invoke `designer` subagent
- Generate DESIGN.md:
  - Components: APIClient, ActivityService, BookingService, SyncService
  - API contracts: `searchActivities()`, `createBooking()`, `syncData()`
  - Data models: Activity, Booking, SyncStatus
- Generate TASK.md with 5 parallel tasks:
  - Task 1: GetYourGuide API client (HTTP wrapper)
  - Task 2: Activity search service
  - Task 3: Booking service
  - Task 4: Data sync service
  - Task 5: Integration tests

**Phase 3 - Parallel Implementation**:
- Create 5 worktrees: `.worktrees/task-1/` through `.worktrees/task-5/`
- Invoke ALL 5 `implementer` subagents
- Each implementer:
  - Writes tests first (TDD)
  - Implements functionality
  - Commits to worktree branch
- Invoke 5 `verifier` subagents in parallel
- All tasks verified ✅

**Phase 4 - Intelligent Merge**:
- Invoke `merger` subagent
- Merge all 5 branches:
  - Tasks 1-4: Clean merge (different files)
  - Task 5: Minor conflict in test configuration (resolved using DESIGN.md)
- Generate MERGE_LOG.md

**Phase 5 - Global Verification**:
- Invoke `verifier` subagent (global mode)
- Run full integration test suite: ✅ All tests pass
- Check coverage: 88% (exceeds 80% requirement)
- No issues found

**Phase 6 - Cleanup**:
- Remove worktrees
- Notify user: "GetYourGuide integration complete. 5 services implemented with 88% test coverage."

### Scenario 2: Simple Bug Fix (Direct Implementation)
**User request**: "Fix the login button alignment"
**Complexity assessment**: Simple (single file CSS change)
**Workflow**: Skip orchestration, implement directly:
1. Edit `src/styles/login.css`
2. Run tests

## Best Practices

1. **Assess complexity first**: Don't over-engineer simple tasks with full workflow
2. **Ensure requirements clarity**: Better to spend time in Phase 1 than rework in Phase 5
3. **Trust parallel execution**: IDL/import/type errors in worktrees are expected, merge resolves them
4. **Invoke ALL implementers at once**
5. **Don't skip verification**: Every task must be verified before merge

## Subagent-Skill Mapping

This orchestrator uses specialized subagents, each automatically loading their corresponding skill:

| Subagent Type | Skill Loaded | Phase | Purpose |
|---------------|--------------|-------|---------|
| `designer` | `design` | Phase 2 | Architecture design & task decomposition |
| `implementer` | `implement` | Phase 3 | TDD implementation in worktrees |
| `verifier` | `verify` | Phase 3 & 5 | Quality verification |
| `merger` | `merge` | Phase 4 | Intelligent merge with conflict resolution |

**Usage**: When invoking subagents via Task tool, use `subagent_type` parameter matching the table above.
