---
name: verify
description: Performs systematic eight-step quality verification - checks code existence, quality standards, functional requirements, contract compliance, test coverage, security vulnerabilities, performance issues, and architecture alignment. Updates TASK.md with verification status and detailed issue lists. Use after task implementation or before merging.
---

# Verification Skill - Quality Assurance

## Overview

Eight-step quality verification with automated checks and detailed issue reporting.

**Verification Flow:**
```
Existence → Quality → Functionality → Contracts → Tests → Security → Performance → Architecture
```

Updates TASK.md with verification status and actionable issues list.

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
✅ Passed - 2025-01-10 14:30

### Issues
None
```

**Fail Example:**
```markdown
### Verification Status
❌ Failed - 2025-01-10 14:30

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
