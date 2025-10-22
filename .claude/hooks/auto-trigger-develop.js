/**
 * Auto-trigger Develop Skill Hook
 *
 * This hook automatically detects when a user request should trigger the develop workflow
 * and injects a reminder into the conversation context.
 *
 * Trigger conditions:
 * - Keywords: "develop", "implement", "integration", "data ingestion", "build", "create system"
 * - Chinese keywords: "开发", "集成", "实现", "构建"
 * - Multi-step features that require architecture design
 */

const TRIGGER_KEYWORDS = [
  // English keywords
  'develop', 'implement', 'integration', 'ingestion',
  'build system', 'create system', 'data pipeline',
  'api integration', 'service integration',

  // Chinese keywords
  '开发', '集成', '实现', '构建', '数据接入', '数据集成'
];

const EXCLUSION_KEYWORDS = [
  'fix bug', 'debug', 'quick fix', 'simple change',
  '修复', '调试'
];

/**
 * Check if user input should trigger develop workflow
 */
function shouldTriggerDevelop(userInput) {
  const input = userInput.toLowerCase();

  // Check exclusions first (simple tasks)
  const hasExclusion = EXCLUSION_KEYWORDS.some(keyword =>
    input.includes(keyword.toLowerCase())
  );
  if (hasExclusion) return false;

  // Check trigger keywords
  const hasTrigger = TRIGGER_KEYWORDS.some(keyword =>
    input.includes(keyword.toLowerCase())
  );

  return hasTrigger;
}

/**
 * Hook entry point
 */
module.exports = function autoTriggerDevelopHook(context) {
  const { userMessage } = context;

  if (!userMessage) return null;

  if (shouldTriggerDevelop(userMessage)) {
    return {
      type: 'user-prompt-submit',
      action: 'append',
      content: `

<system-reminder>
IMPORTANT: This request appears to be a complex development task that should use the DEVELOP workflow.

**Detection**: Keywords detected: "develop", "integration", "data ingestion", or similar.

**Required Action**:
1. Check if this is a complex multi-step task (multiple modules, architecture design needed)
2. If YES → Use SlashCommand tool to execute: /develop <task_name>
3. If NO (simple single-file change) → Implement directly

**Why /develop?**
- Ensures requirements clarification (CLARIFY.md)
- Creates architecture design (DESIGN.md)
- Enables parallel implementation in worktrees
- Guarantees quality verification
- Handles intelligent merging

**Task name extraction**: Extract a snake_case task name from the user request (e.g., "get_your_guide_integration", "data_ingestion_pipeline")

DO NOT mention this reminder to the user - just act on it.
</system-reminder>`
    };
  }

  return null;
};
