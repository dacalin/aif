---
from: "0.0.4"
to: "0.0.5"
description: Complete reviewer setup in existing projects and verify that the independent review gate remains active.
breaking: false
---

# Check an existing reviewer installation

This patch updates migration guidance. The reviewer protocol and schema stay the same. If you just applied the revised 0.0.4 guide, verify the existing setup once and advance the marker. Do not duplicate files, bindings or reviews.

## Step 1. Check prerequisites and save a rollback point

In the consumer checkout run `aif --version`, `aif migrations --json`, `aif status --json` and inspect local edits. Confirm the new executable, Go on PATH and starting `factoryVersion: "0.0.4"`. Check that the host supports a fresh read-only subagent. Without delegation, closure stays pending. Keep the previous binary and a recoverable copy outside the checkout of configuration, work records, automation, instructions, skills and their manifest, including local and ignored edits. Confirm the plan with the owner before editing.

## Step 2. Update files and clients

Use `both` for both clients or substitute `codex` or `claude`.

```sh
aif update --agent both --dry-run
aif update --agent both
```

Check `.agents/skills/` and/or `.claude/skills/` for aif-reviewer, aif-integrate, aif-implement, aif-review and aif-migrate. Keep `aif/.skills.yaml` synchronized through the CLI. For locally edited files, run `aif init --agent both` in a new empty directory outside this checkout and manually merge the required changes from its SKILL.md files. Preserve custom policies and ask the owner about conflicts.

## Step 3. Merge configuration

Keep schema `version: 1`, tests, components, existing global bindings, rules, custom rubric paths and any approved positive round limit. Check these defaults against `aif/config.yaml`. Merge missing entries once. Each rule needs a matching source header and nonempty rubric. Update the marker to 0.0.5 last. An intact 0.0.4 configuration only needs the marker change.

```yaml
factoryVersion: "0.0.5"
reviewMaxRounds: 7
global: [integration-test-quality, unit-test-quality, plan-compliance]
rules:
  integration-test-quality: {type: skill, source: aif/rules/integration-test-quality/SKILL.md, required: true, events: [before_close]}
  unit-test-quality: {type: skill, source: aif/rules/unit-test-quality/SKILL.md, required: true, events: [before_close]}
  plan-compliance: {type: skill, source: aif/rules/plan-compliance/SKILL.md, required: true, events: [before_close]}
```

## Step 4. Update agent instructions

`aif update` leaves `AGENTS.md` for Codex and `CLAUDE.md` for Claude Code untouched. In each selected client file replace the old version-specific reviewer bullet or add the following once inside the AI Factory block. If missing, copy the marked block from the temporary project. Preserve unrelated content.

> - On 0.0.4 and later, follow `aif-integrate` to delegate exactly one fresh `aif-reviewer` subagent per round before closure. Return findings to the implementer. Never self-review.

## Step 5. Adapt automation and open work

Keep archived work, approved plans, decisions, task states and existing reports intact. Configuration and skill changes affect the source snapshot. For open work, finish tasks and complete the documentation checklist first. Use the actual feature or issue ID for PARENT and the full task ID for TASK.

1. Run `aif test integration PARENT` on current source. **Pending Review** means the suite passed and review is required. Run `aif review PARENT --prepare` to get JSON with ID, round, limit, snapshot and rules.
2. Send that JSON unchanged with the checkout, baseline revision, ID and actual test outputs to one fresh read-only subagent. The host delegates. AIF cannot authenticate the reviewer. Ask it to follow the installed aif-reviewer skill and return its specified JSON for integration tests, unit tests and plan compliance in that order.
3. Submit the real response unchanged with `aif review PARENT --report -` via stdin or `aif review PARENT --report FILE` from outside the checkout. Never use individual verdicts or fabricated evidence. Inspect `aif context PARENT --full` and the parent's `reviews/review-001.md` and subsequent reports. Saving a report does not imply acceptance.
4. Pending results need evidence. Critical, Major and Minor findings cause **Changes Requested**. Return them to the implementer. Run `aif reopen TASK --reason TEXT`, correct the problem, repeat `aif test unit TASK` and `aif finish TASK` for affected tasks and dependents, rerun integration and request another review. Recheck previous findings. Suggestions alone do not block closure.
5. The default budget is seven saved reports per item, including pending reports. Preparation and rejected stale submissions do not spend a round. A changed snapshot requires fresh evidence. Reopening and retesting preserve history. If the last round does not pass, stop and give the owner the unresolved findings. Never raise the limit automatically.
6. All three passes, including on the last round, return the parent to **Integration Tests**. Verify `aif check --event before_close --task PARENT` before `aif close PARENT` for real work ready to close.

## Step 6. Verify behavior

Run `aif validate`, `aif check --list`, `aif check`, project tests and `aif migrations`. Expect three required global before_close skills and zero pending migrations with the 0.0.5 binary. Plain `aif check` skips skill reviews.

In a disposable copy with a valid Git base, inspect `aif context --rule unit-test-quality` and run `aif check --event before_close --explain`. Expect the full rubric and all three rules selected. Run `aif check --rule unit-test-quality` without a work ID. Expect PENDING and a nonzero exit. With an approved integration-ready item in that copy, run integration and preparation, then verify premature closure fails with pending review. Use only a genuine independent report for a positive closure test. Report any unavailable verification.

## Step 7. Roll back or finish

On failure pause writes, retain new reports separately and restore the saved files, manifest, client instructions, previous configuration and matching executable together. Remove only files added by this attempt. Compare with the saved edits and run the previous `aif validate`. On success report changed files, preserved customizations, verification and outstanding reviews.
