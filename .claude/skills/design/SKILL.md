---
name: design
description: Architecture design skill that creates modular designs and decomposes work into parallelizable tasks. Generates DESIGN.md with diagrams and API contracts, plus TASK.md with independent tasks for concurrent development. Use after requirements clarification.
---

# Architecture Design & Task Decomposition Skill

## Overview

This skill transforms clarified requirements into modular architecture designs and decomposes work into independent, parallelizable tasks for concurrent development.

## Capabilities

- **Modular architecture design** with high cohesion and low coupling
- **API contract definition** with explicit interfaces and data structures
- **Task decomposition** into independent 2-4 hour units
- **Parallel optimization** identifying tasks that can run concurrently
- **Architecture documentation** using mermaid diagrams and structured specifications

## How to Use

1. **Analyze requirements**: Review CLARIFY.md for functional and technical specifications
2. **Design architecture**: Create modular structure with clear component boundaries
3. **Define contracts**: Specify API signatures, data structures, and error handling
4. **Decompose tasks**: Break into independent 2-4 hour units with clear acceptance criteria
5. **Optimize for parallelism**: Identify tasks that can run concurrently in separate worktrees

## Input Requirements

**Required**:
- Task name matching CLARIFY.md document
- Completed CLARIFY.md with final requirements

**Optional**:
- Existing codebase analysis for integration points
- Architecture constraints or preferences

**Prerequisites**:
- `.claude/docs/{task_name}/` directory exists with CLARIFY.md

## Output Artifacts

**Generated files**:
- `.claude/docs/{task_name}/DESIGN.md` - Complete architecture specification
- `.claude/docs/{task_name}/TASK.md` - Parallelizable task breakdown

**Contents**:
- Architecture diagrams (mermaid syntax)
- Component responsibilities and boundaries
- API contracts (method signatures, REST endpoints)
- Data structures (models, schemas)
- Technology stack decisions with rationale
- Independent tasks with input/output contracts

## Architecture Principles

- **Modularity**: High cohesion, low coupling along business boundaries
- **Contracts**: Explicit input/output for each module
- **Testability**: Each module testable independently
- **Minimal Dependencies**: Avoid circular refs

## DESIGN.md Must Include

- Architecture diagram (use mermaid syntax)
- Component responsibilities
- API contracts (method signatures, REST endpoints)
- Data structures (request/response models, DB schemas)
- Tech stack decisions with rationale

## Task Decomposition Principles

- **Independence First**: Maximize parallel work (different files/modules)
- **Right-Size**: 2-4 hours per task
- **Verifiable**: Clear acceptance criteria
- **Clear Contracts**: Specify inputs (dependencies) and outputs (deliverables)

## Parallel Opportunities

Tasks can run parallel if they:
- Modify different files
- Work on different modules
- Share only read-only dependencies
- Have mocked interfaces

## Task Format (TASK.md)

```markdown
## Task N: [Description]

### Description
What needs to be built

### Input Contract
Dependencies: TASK.md sections or existing code

### Output Contract
Files to create/modify with interface specs

### Acceptance Criteria
- [ ] Testable condition 1
- [ ] Testable condition 2

### Verification Status
❌ Not Started
```

## Example Usage

### Scenario 1: Microservice Architecture Design
**User request**: "Design the payment processing system from CLARIFY.md"
**Skill action**:
- Analyzes requirements: payment methods, transaction flows, refund handling
- Creates DESIGN.md with:
  - Mermaid diagram showing Payment Service, Transaction Service, Notification Service
  - API contracts: `/api/payments/create`, `/api/transactions/status`
  - Data models: Payment, Transaction, RefundRequest
  - Tech stack: Node.js + PostgreSQL + Redis for idempotency
- Creates TASK.md with 5 parallel tasks:
  - Task 1: Payment Service API (independent)
  - Task 2: Transaction Service API (independent)
  - Task 3: Notification Service (independent)
  - Task 4: Database schemas (prerequisite for Tasks 1-3)
  - Task 5: Integration tests (depends on Tasks 1-3)

**Output**: Ready for parallel implementation in 5 worktrees

### Scenario 2: API Gateway Design
**User request**: "Design the authentication and rate limiting gateway"
**Skill action**:
- Designs modular gateway architecture
- Defines middleware contracts: AuthMiddleware, RateLimitMiddleware, LoggingMiddleware
- Decomposes into 4 independent tasks:
  - Task 1: JWT authentication middleware
  - Task 2: Redis-based rate limiter
  - Task 3: Request logging middleware
  - Task 4: Gateway routing configuration

**Output**: 4 tasks can be implemented in parallel worktrees

## Best Practices

1. **Design contracts first**: Define all interfaces before decomposing tasks
2. **Minimize dependencies**: Prefer read-only dependencies over write dependencies
3. **Right-size tasks**: Target 2-4 hours to balance granularity and overhead
4. **Document assumptions**: Make integration points and constraints explicit
5. **Validate parallelizability**: Ensure tasks truly modify different files/modules

## DESIGN.md Must Include

- Architecture diagram (use mermaid syntax)
- Component responsibilities
- API contracts (method signatures, REST endpoints)
- Data structures (request/response models, DB schemas)
- Tech stack decisions with rationale

## Task Decomposition Principles

- **Independence First**: Maximize parallel work (different files/modules)
- **Right-Size**: 2-4 hours per task
- **Verifiable**: Clear acceptance criteria
- **Clear Contracts**: Specify inputs (dependencies) and outputs (deliverables)

## Parallel Opportunities

Tasks can run parallel if they:
- Modify different files
- Work on different modules
- Share only read-only dependencies
- Have mocked interfaces

## Task Format (TASK.md)

```markdown
## Task N: [Description]

### Description
What needs to be built

### Input Contract
Dependencies: TASK.md sections or existing code

### Output Contract
Files to create/modify with interface specs

### Acceptance Criteria
- [ ] Testable condition 1
- [ ] Testable condition 2

### Verification Status
❌ Not Started
```

## Limitations

- Task decomposition quality depends on requirements clarity in CLARIFY.md
- Cannot guarantee perfect parallelism (some dependencies are unavoidable)
- Assumes git worktree workflow (tasks designed for isolated branches)
- Parallel task count limited by system worktree capacity (typically 4-8 concurrent)

## Resources

- `resources/design_template.md` - DESIGN.md structure
- `resources/task_template.md` - TASK.md structure
