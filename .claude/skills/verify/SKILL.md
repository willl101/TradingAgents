---
name: verify
description: Quality verification skill that performs systematic eight-step checks including code quality, functional requirements, contract compliance, test coverage, security, performance, and architecture. Updates TASK.md with status and issues. Use after implementation or before merge.
---

# Verification Skill - Quality Assurance

## Overview

This skill performs comprehensive quality verification through eight systematic checks, ensuring code meets all requirements, contracts, and quality standards before integration.

## Capabilities

- **Automated checks** running tests, coverage analysis, linters, and security scans
- **TASK.md integration** updating verification status and issues in standardized format
- **Worktree support** verifying isolated implementations before merge

## How to Use

1. **Locate task**: Identify worktree path or task specification in TASK.md
2. **Run verification**: Execute checklist systematically
3. **Document issues**: Record all findings with priority and remediation steps
4. **Update TASK.md**: Write verification status (✅ Passed or ❌ Failed) with issues list

## Input Requirements

**Required**:
- TASK.md with task specification and acceptance criteria
- DESIGN.md with contracts and architecture specification
- Implemented code in worktree or main repository

**Optional**:
- CLARIFY.md for full requirements context
- Automated testing tools (pytest, jest, go test, etc.)
- Static analysis tools (eslint, pylint, sonarqube)

**Prerequisites**:
- Test framework configured and runnable
- Code coverage tools available
- Linter and formatter installed

## Output Artifacts

**Updated file**:
- `.claude/docs/{task_name}/TASK.md` with verification section:
  - Verification Status: ✅ Passed or ❌ Failed with timestamp
  - Issues: Prioritized list of problems found (or "None")

## Eight-Step Checklist

**1. Code Existence**
- [ ] All output files from TASK.md exist
- [ ] File paths correct
- [ ] No missing deliverables

**2. Code Quality**
- [ ] No TODO/FIXME/placeholder code
- [ ] No pseudocode or unimplemented functions
- [ ] Functions ≤ 50 lines
- [ ] Clear naming, key logic commented
- [ ] Code formatted (run linter)

**3. Functional Requirements**
- [ ] All requirements from CLARIFY.md implemented
- [ ] Business logic correct
- [ ] Edge cases handled
- [ ] Error handling complete

**4. Contract Compliance**
- [ ] Input contracts: Dependencies used correctly
- [ ] Output contracts: Interfaces match spec
- [ ] Data structures match DESIGN.md
- [ ] Method signatures correct (params, returns)

**5. Test Verification**
- [ ] Unit tests exist
- [ ] Coverage >= 80%
- [ ] All tests pass
- [ ] Main scenarios + edge cases covered

**6. Security**
- [ ] No hardcoded secrets
- [ ] User input validated
- [ ] SQL parameterized
- [ ] Errors don't leak sensitive data

**7. Performance**
- [ ] No obvious bottlenecks
- [ ] No N+1 queries
- [ ] Large datasets paginated
- [ ] Resources released properly

**8. Architecture Alignment**
- [ ] Follows DESIGN.md architecture
- [ ] Module boundaries respected
- [ ] Tech stack consistent
- [ ] Component interactions correct

## Updating TASK.md

**Must update** verification status and issues in TASK.md.

**Pass Example:**
```markdown
### Verification Status
✅ Passed

### Issues
None
```

**Fail Example:**
```markdown
### Verification Status
❌ Failed

### Issues

1. **[HIGH]** Test coverage only 45% (need 80%+)
   - File: `src/auth/login_test.go`
   - Fix: Add edge case and error scenario tests

2. **[MED]** Using MD5 for passwords, should use bcrypt
   - File: `src/auth/password.go:42`
   - Fix: Use `bcrypt.GenerateFromPassword()`
```

## Issue Format

Each issue must have:
- Priority: [HIGH] / [MED] / [LOW]
- Description: Clear and specific
- Location: File path and line number
- Fix: Actionable remediation

## Worktree Mode

- ✅ Run tests in worktree
- ✅ Update main repo TASK.md
- ❌ Don't modify worktree code
- ❌ Don't commit/merge

## Resources

- `resources/quality_standards.md` - Detailed standards
- `scripts/run_verification.sh` - Automation script
