---
name: clarify
description: Transforms vague requirements into clear technical specifications through systematic questioning. Use when user requests lack technical details, implementation approaches are unclear, or acceptance criteria are ambiguous. Generates structured CLARIFY.md documents with prioritized questions and suggested answers. Skip if CLARIFY.md already exists and is complete.
---

# Requirements Clarification Skill

## Overview

Transform vague requirements into precise technical specifications through structured questioning.

**Core Approach:**
- Ask 3-5 prioritized questions per round (high → medium → low priority)
- Provide suggested answers based on project context
- Build CLARIFY.md progressively until all ambiguities are resolved
- Default to suggestions if user doesn't respond

## Workflow

1. **Initialize**: Create `.claude/docs/{task_name}/CLARIFY.md` using template
2. **Analyze**: Identify unclear areas (functions, tech stack, acceptance criteria, boundaries)
3. **Question**: Ask prioritized questions with suggestions
4. **Document**: Record answers and update final requirements
5. **Verify**: Ensure completeness before proceeding

## Questioning Principles

- ✅ Specific with options: "Token expiry? (Suggest: 15min access + 7day refresh)"
- ✅ Justified suggestions: "Recommend JWT for stateless scaling"
- ❌ Avoid: "What features do you want?" (too vague)
- ❌ Avoid: Technical jargon without context

## Question Format

Use this structure in CLARIFY.md:

```markdown
#### N. [Question Title] (Priority: High/Medium/Low)
**Question**: Specific question with context
**Suggested Answer**: Recommendation with rationale
**User Answer**: [To be filled]
```

## Priority Guidelines

- **High**: Affects architecture (tech stack, auth method, database choice)
- **Medium**: Affects implementation (validation rules, API design, error handling)
- **Low**: Affects optimization (i18n, themes, advanced features)

## Completeness Checklist

Before marking as complete, verify:
- [ ] Functional requirements are unambiguous
- [ ] Technical approach is defined
- [ ] Acceptance criteria are testable
- [ ] Boundaries and exclusions are clear
- [ ] Integration requirements are specified

## Resources

- **Template**: `resources/clarify_template.md` - CLARIFY.md structure
- **Question Patterns**: `resources/question_patterns.md` - Common question examples
- **Init Script**: `scripts/init_clarify.sh` - Quick document setup

## Output

`.claude/docs/{task_name}/CLARIFY.md` containing:
- Prioritized questions and answers
- Final consolidated requirements (functional, technical, acceptance, boundaries, integration)
- Completeness confirmation
