---
name: implement
description: Code implementation skill that executes test-driven development. Writes tests first, implements functionality, then refactors. Ensures 80%+ coverage and contract compliance with DESIGN.md. Use for individual tasks in worktrees or standalone features.
---

# Implementation Skill - TDD Executor

## Overview

This skill implements features using test-driven development with strict contract compliance and quality standards, designed for parallel development in git worktrees.

## Capabilities

- **Test-first development** following red-green-refactor TDD cycle
- **Contract compliance** ensuring adherence to DESIGN.md specifications
- **Quality assurance** with 80%+ test coverage and code standards

## How to Use

1. **Read task specification**: Review TASK.md for acceptance criteria and input/output contracts
2. **Write tests first**: Create failing tests covering all acceptance criteria,
3. **Implement functionality**: Write minimal code to pass tests. Allow errors due to task splitting, temporary dependencies, and missing idl
4. **Refactor code**: Clean up, extract functions, add documentation
5. **Verify quality**: Run tests and check the code

## Input Requirements

**Required**:
- Task specification in TASK.md with acceptance criteria
- DESIGN.md with API contracts and data structures

**Optional**:
- Existing code to integrate with
- Mock implementations for dependencies

## Output Artifacts

**Generated files**:
- Implementation code (new files or modified existing)
- Git commits in worktree branch

**Quality metrics**:
- Allow errors due to task splitting, temporary dependencies, and missing idl
- Contract compliance verified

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
- `resources/test_patterns.md` - Common test patterns and examples

