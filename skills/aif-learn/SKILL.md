---
name: aif-learn
description: Analyze a user correction for preventable gaps in tests, rules, documentation or agent instructions. Recommend improvements without applying them.
---

# Learn from a correction

## Step 1. Establish what escaped

For a read-only question, answer without changing files. For a requested fix, follow [aif-implement](../aif-implement/SKILL.md) Step 1 before editing. Analyze the correction once the fix is understood, before finishing the task.

Compare the request with the approved scope, original change, tests, check results and prior reviews in `aif context PARENT --full`. Distinguish an overlooked requirement from a new preference. State what is unknown if the original evidence is missing.

## Step 2. Check existing prevention

Inspect the affected component, relevant instructions, tool configuration, exclusions and CI. Compare `aif check --list` with `aif check --event task_finish --task TASK --explain` and the relevant integration or CI events. Check whether the file, component and event were covered. Selection alone does not prove a check ran.

For example, for Ruff B008 inspect the reported default, configured selectors, ignores, checked paths and actual lint command. If the check already catches it but was skipped, address the skipped step. If the approved fix and regression test cover the risk, no further change may be needed.

## Step 3. Choose the smallest useful recommendation

- For a reproducible policy gap, use the read-only analysis in [aif-suggest-rules](../aif-suggest-rules/SKILL.md). Prefer fixing existing coverage over duplicating a check.
- For a missed instruction, identify the exact step in the relevant SKILL.md or the project-wide AGENTS.md or CLAUDE.md. Show proposed wording and how to verify it. Use component documentation for a local convention and the ADR process for architecture decisions.
- Consider recurrence, false positives and cost. Skip unsupported, redundant or previously declined suggestions unless new evidence changes the assessment.

## Step 4. Record and report

Return the correction, root cause or uncertainty, prevention recommendation if any and outcome to the implementer for the task notes. Keep the analysis read-only. Report a meaningful proposal with evidence and affected paths at handoff. Do not delay the fix waiting for an optional recommendation.

Require explicit human approval before applying a prevention change. Route accepted work through task tracking and normal plan approval. For selected rules follow [aif-create-rule](../aif-create-rule/SKILL.md) for a concrete proposal and confirmation. Approval of the correction alone does not authorize policy, documentation or prompt changes beyond its scope.
