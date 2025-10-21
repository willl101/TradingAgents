---
name: design
description: Creates modular architecture designs and decomposes work into parallelizable tasks. Generates DESIGN.md with architecture diagrams, API contracts, and data structures, plus TASK.md with independent tasks optimized for concurrent development. Use after requirements are clarified but before implementation starts.
---

# Architecture Design & Task Decomposition Skill

## Overview

Transform clarified requirements into modular architecture and parallelizable tasks.

**Outputs:**
- `DESIGN.md`: Architecture diagrams, API contracts, data models, tech decisions
- `TASK.md`: Independent tasks optimized for parallel worktree development

## Workflow

1. **Decompose**: Extract entities, flows, boundaries from CLARIFY.md
2. **Design**: Create module structure with clear interfaces
3. **Contract**: Define API signatures, data structures, error handling
4. **Decompose**: Break into independent 2-4 hour tasks
5. **Optimize**: Identify parallel opportunities (minimize dependencies)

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

## Resources

- `resources/design_template.md` - DESIGN.md structure
- `resources/task_template.md` - TASK.md structure

## Output

- `.claude/docs/{task_name}/DESIGN.md` - Complete architecture
- `.claude/docs/{task_name}/TASK.md` - Parallelizable task list
