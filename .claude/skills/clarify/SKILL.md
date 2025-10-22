---
name: clarify
description: Requirements clarification skill that transforms vague requirements into clear technical specifications through systematic questioning. Use when requests lack technical details or acceptance criteria. Generates structured CLARIFY.md with prioritized questions and suggestions.
---

# Requirements Clarification Skill

## Overview

This skill transforms vague requirements into precise technical specifications through structured questioning, enabling clear communication between stakeholders and developers.

## Capabilities

- **Systematic questioning** with priority-based organization
- **Context-aware suggestions** based on project status and best practices
- **Progressive clarification** through iterative Q&A rounds (3-5 questions per round)
- **Structured documentation** in standardized CLARIFY.md format
- **Completeness validation** against functional, technical, and acceptance criteria

## How to Use

1. **Initiate**: Provide initial requirements (text, document link, or high-level description)
2. **Answer questions**: Respond to prioritized questions with your preferences, or update the CLARIFY.md
3. **Review suggestions**: Accept or modify recommended approaches
4. **Iterate**: Continue until all ambiguities are resolved
5. **Finalize**: Confirm completeness before proceeding to design

## Input Requirements

**Required**:
- Task name (alphanumeric with underscores)

**Optional**:
- Document link (Lark docs or local markdown)
- Existing CLARIFY.md

**Prerequisites**:
- `.claude/docs/` directory exists (will be created if missing)

## Output Artifacts

**Generated file**:
- `.claude/docs/{task_name}/CLARIFY.md` containing:
  - All context the people provided 
  - Clarification rounds with Q&A
  - Final consolidated requirements (functional, technical, acceptance, boundaries, integration)
  - Completeness checklist confirmation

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

## Example Usage

### Scenario 1: API Integration
**User request**: "Add payment processing to our app"
**Clarification flow**:
- Q1 (High): Which payment provider? (Suggest: Stripe for ease of integration)
- Q2 (High): Supported payment methods? (Suggest: Credit cards + digital wallets)
- Q3 (Medium): Refund handling? (Suggest: Partial and full refunds supported)
- Q4 (Low): Multi-currency support? (Suggest: Start with USD, add later)

**Output**: CLARIFY.md with detailed requirements ready for design phase

### Scenario 2: Feature Request
**User request**: "Users should be able to share content"
**Clarification flow**:
- Q1 (High): Share destination? (Social media, email, in-app, or all?)
- Q2 (High): Privacy controls? (Public, private, friends-only?)
- Q3 (Medium): Share analytics? (Track views, clicks?)

**Output**: Complete specification with clear boundaries

## Best Practices

1. **Start broad, then narrow**: Begin with architectural decisions before implementation details
2. **Provide context**: Explain why the question matters
3. **Offer concrete suggestions**: Based on project constraints and industry standards
4. **Use examples**: Show what good answers look like
5. **Validate completeness**: Ensure all five requirement categories are covered

## Completeness Checklist

Before marking as complete, verify:
- [ ] Functional requirements are unambiguous
- [ ] Technical approach is defined
- [ ] Acceptance criteria are testable
- [ ] Boundaries and exclusions are clear
- [ ] Integration requirements are specified

## Limitations

- Requires user interaction (cannot clarify in fully autonomous mode)
- Quality depends on user's domain knowledge
- May need multiple rounds for complex features (3+ rounds typical)
- Cannot validate against real system constraints without codebase access
- Suggestions are generic best practices, not project-specific optimizations

## Resources

- **Template**: `resources/clarify_template.md` - CLARIFY.md structure
- **Question Patterns**: `resources/question_patterns.md` - Common question examples by domain
- **Init Script**: `scripts/init_clarify.sh` - Quick document setup

## Troubleshooting

### Issue: Questions too technical for stakeholder
**Solution**: Simplify language, provide analogies, offer multiple-choice options

### Issue: Too many questions overwhelming user
**Solution**: Limit to 3-5 per round, start with High priority only

### Issue: User provides vague answers
**Solution**: Ask follow-up questions with specific examples, offer A/B choices
