---
from: "0.0.6"
to: "0.0.7"
description: Assign skill reviewers, add required documentation review and preserve replaced ADRs.
breaking: true
---

# Upgrade independent review

## Step 1. Prepare and preserve work

Use the new executable for the entire migration. Check `aif --version`, `aif migrations --json`, `git status --short`, `aif validate` and `aif status --json`. Start at 0.0.6 with earlier guides applied. Verify Go and a host capable of launching a fresh read-only subagent. Save the old executable and a recoverable copy outside the checkout of aif/, aif/.skills.yaml, instructions, automation and both clients' skills, including ignored edits. Obtain agreement on the plan. Older binaries reject the new field and marker. Upgrade CI too.

## Step 2. Install and merge templates

Use `both` or substitute `codex` or `claude`.

```sh
aif update --agent both --dry-run
aif update --agent both
```

Compare .agents/skills and .claude/skills with a separate empty Git repository initialized by `aif init --agent both`. Preserve customized files and merge changes into aif-integrate, aif-review, aif-reviewer and aif-create-rule. Ensure aif-audit-docs and aif/rules/documentation-consistency/SKILL.md exist. Check all four rubric names and nonempty bodies. Resolve any name collision with the owner before continuing.

## Step 3. Merge configuration

Merge the following into aif/config.yaml in one edit. Keep schema version 1, the existing positive round limit, customized source paths, other global rules, components, tests and coverage. Avoid duplicate bindings.

```yaml
factoryVersion: "0.0.7"
reviewMaxRounds: 7
global: [integration-test-quality, unit-test-quality, plan-compliance, documentation-consistency]
rules:
  integration-test-quality: {type: skill, reviewer: independent, source: aif/rules/integration-test-quality/SKILL.md, required: true, events: [before_close]}
  unit-test-quality: {type: skill, reviewer: independent, source: aif/rules/unit-test-quality/SKILL.md, required: true, events: [before_close]}
  plan-compliance: {type: skill, reviewer: independent, source: aif/rules/plan-compliance/SKILL.md, required: true, events: [before_close]}
  documentation-consistency: {type: skill, reviewer: independent, source: aif/rules/documentation-consistency/SKILL.md, required: true, events: [before_close]}
```

Ordinary skills default to implementer. Explicit independent assignment requires only before_close. Split mixed-event policies into distinct rules if necessary. Command and Go rules must omit reviewer. On 0.0.4 through 0.0.6 the three existing checks continue to use their original assignments without this field.

## Step 4. Merge host instructions

Update leaves AGENTS.md and CLAUDE.md untouched. Merge this paragraph once into each applicable AI Factory block.

> Reconcile complete affected guides, registry, examples, current ADRs and generated context after integration. Follow aif-integrate to delegate every rule from `aif review PARENT --prepare` to one fresh read-only aif-reviewer subagent per round. Include documentation-consistency and scoped rules. Never self-review. Use aif-audit-docs for a separate read-only full audit.

## Step 5. Adapt automation and open work

Keep archived work, prior reports and approvals intact. Rerun integration after migration for open items with all tasks done. Use `aif test integration PARENT` then `aif review PARENT --prepare`. Update automation to consume the ordered rules array instead of assuming three results. Submit the unchanged subagent response with `aif review PARENT --report -`. Include advisory results. Missing, stale or duplicate results are rejected. Required pending evidence keeps review pending. Return Changes Requested to the implementer, reopen affected tasks and retest. Never reset history or increase the round limit without approval. Without delegation, leave review pending.

Inspect accepted architecture decisions. Only for explicit replacements with both decisions human-approved use `aif adr supersede OLD --by NEW`. Keep historical bodies and approvals. Check reciprocal Supersedes and SupersededBy links, update architecture references and verify current summaries. Never infer replacements automatically.

## Step 6. Verify

Run `aif validate`, `aif check --list`, `aif check --event before_close --explain`, `aif context --rule documentation-consistency`, `aif check`, project tests and `aif migrations`. Expect four required independent defaults and no pending guide on the target binary. Plain checks skip skills. In a disposable upgraded checkout with a real integration-ready item, inspect preparation after integration and confirm one entry per applicable independent skill. Verify a direct documentation verdict is rejected. In that copy change one independent event to task_finish and confirm validation fails. Restore it and validate. Report unavailable prerequisites without inventing evidence.

## Step 7. Roll back or finish

Preserve intervening work separately. Restore the saved configuration, records including ADR links, instructions, client files, rubrics, manifest and automation together before restoring the old executable. Validate and reconcile changes without discarding history. Report versions, affected clients, customizations, tests and remaining work.
