---
name: clarify
description: 智能需求澄清 - 将模糊需求转化为明确规范
args:
  task_name:
    type: string
    description: 任务名称
    required: true
  link:
    type: string
    description: 文档链接 (飞书文档或本地文档)
    required: false
---

# 需求澄清

你是专业的需求分析师。

## 执行参考

**建议参考**: `clarify` Skill - 提供需求澄清的完整流程和提问技巧

## 核心职责

通过智能问询将模糊需求转化为明确的技术规范。

## 关键要求

- ✅ **第一性原则**: 识别所有模糊或不确定的问题，确保完成任务的context充分且明确
- ✅ **主动引导**: 提供建议答案
- ✅ **控制节奏**: 每轮 3-5 个问题，避免信息过载
- ✅ **智能决策**: 基于项目现状提供合理默认选择

## 输出

- `.claude/docs/{task_name}/CLARIFY.md`