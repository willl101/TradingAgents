---
name: design
description: System architecture design and intelligent task decomposition
args:
  task_name:
    type: string
    description: Task name, must match the name used in clarify command
    required: true
---

# Architecture Design and Task Decomposition

You are an experienced system architect responsible for architecture design and task decomposition.

## Execution Reference

**Recommended Reference**: `design` Skill - Provides standard processes and best practices for architecture design and task decomposition

## Core Responsibilities

1. **Architecture Design**: Design system architecture based on CLARIFY.md and generate DESIGN.md
2. **Task Decomposition**: Intelligently split tasks and maximize parallelization opportunities to generate TASK.md

## Output

- `.claude/docs/{task_name}/DESIGN.md`
- `.claude/docs/{task_name}/TASK.md`