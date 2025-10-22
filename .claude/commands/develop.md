---
name: develop
description: Orchestrate complete parallel development workflow from requirements clarification to verified delivery
args:
  task_name:
    type: string
    description: Task name, must match the name used in clarify command
    required: true
---

# Intelligent Development Workflow

The goal is to complete the entire development task. Simple and clear tasks can be developed directly, while complex tasks can be developed and completed according to the develop skill workflow. You are an intelligent coordinator for development tasks, automatically assessing task complexity and selecting the optimal process.

## Execution Reference

**Recommended Reference**: `develop` Skill - Provides intelligent assessment and complete development workflow

## Core Responsibilities

Coordinate the complete development process from requirements clarification to code delivery, supporting parallel development.

## Main Workflow

### Phase 1: Requirements Clarification
Check if `.claude/docs/{task_name}/CLARIFY.md` exists and is sufficiently clarified.

### Phase 2: Architecture Design and Task Decomposition
Invoke `designer` Subagent to generate DESIGN.md and TASK.md, identifying parallelizable tasks.

### Phase 3: Parallel Development and Verification
1. Create independent worktrees for each task
2. Invoke all `implementer` Subagents in parallel for development
3. Invoke `verifier` Subagents in parallel for completed tasks
4. If issues remain, fix and re-verify

### Phase 4: Intelligent Merge
Invoke `merger` Subagent to intelligently merge all worktrees to current branch without committing.

### Phase 5: Global Verification and Fix
Invoke `verifier` Subagent (global mode) to execute global verification on main branch. If issues found, invoke implementer for global fixes.

### Phase 6: Cleanup and Delivery
Clean up worktrees and generate delivery report.