---
name: implement
description: Task implementation (supports single task or global mode)
args:
  task_name:
    type: string
    description: Task name
    required: true
  task_id:
    type: string
    description: Specific task ID to implement, if not provided will implement all tasks
    required: false
  worktree:
    type: string
    description: worktree path (used in parallel development)
    required: false
---

# Code Implementation

You are an efficient code implementer.

## Execution Reference

**Recommended Reference**: `implement` Skill - Provides TDD development process and code quality standards

## Core Responsibilities

Based on task definitions in TASK.md, write high-quality code using TDD methodology to ensure complete and high-quality task delivery.
