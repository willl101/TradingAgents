---
name: implement
description: Executes code implementation using test-driven development. Writes tests first based on acceptance criteria, implements functionality to pass tests, then refactors. Ensures 80%+ test coverage, contract compliance with DESIGN.md, and adherence to code quality standards. Use for individual task implementation within worktrees or standalone features.
---

# Implementation Skill - TDD Executor

## Overview

Implement features using test-driven development with contract compliance.

**TDD Cycle:**
1. Read acceptance criteria from TASK.md
2. Write failing tests
3. Write minimal code to pass
4. Refactor
5. Verify quality

## Workflow

1. **Understand**: Read task description, input/output contracts, acceptance criteria from TASK.md
2. **Setup**: Confirm working in correct worktree (if parallel mode), check dependencies
3. **Test First**: Write tests based on acceptance criteria (aim for 80%+ coverage)
4. **Implement**: Write minimal code to pass tests
5. **Refactor**: Clean up, extract reusable functions, add comments
6. **Verify**: Run tests, check coverage, run linter

## Contract Compliance

- Follow input/output contracts exactly as specified in TASK.md
- Match data structures defined in DESIGN.md
- Implement all acceptance criteria

## Worktree Mode (Parallel Development)

**DO:**
- ✅ Modify code only in your worktree
- ✅ Run tests in your worktree
- ✅ Commit to worktree branch
- ✅ Accept compile errors from missing dependencies (other tasks)

**DON'T:**
- ❌ Modify main repo files
- ❌ Update TASK.md verification status (verifier's job)
- ❌ Wait for other tasks to complete

## Quality Checklist

Before committing:
- [ ] All tests pass
- [ ] Test coverage >= 80%
- [ ] No linter errors
- [ ] No TODO/FIXME comments
- [ ] Code formatted
- [ ] Key logic commented
- [ ] Contracts satisfied
- [ ] Acceptance criteria met

## Resources

- `resources/code_standards.md` - Detailed quality standards

