---
from: "0.0.3"
to: "0.0.4"
description: Require one independent reviewer for integration tests, unit tests and plan compliance before closure.
breaking: true
---

# Add independent review to features and issues

## Step 1. Check prerequisites and save a rollback point

Run `aif --version`, `aif migrations --json`, `aif status --json` and `git status --short` in the consumer checkout. Use the new executable throughout. Apply this step when `factoryVersion` is 0.0.3. Apply earlier guides first. Check that Go is on PATH and that the host can delegate to a fresh read-only subagent. Without delegation, work can continue but closure stays pending.

Save a recoverable copy outside the checkout of the old executable, configuration, work records, automation, instructions and skills, including uncommitted and ignored files. Inspect custom rules and active worktrees. Agree on the plan with the owner before editing. Stop on ambiguous policy conflicts.

## Step 2. Update files and clients

Use `both` for Codex and Claude Code, or substitute `codex` or `claude` consistently. Run the preview first.

```sh
aif update --agent both --dry-run
aif update --agent both
```

Check `.agents/skills/` and/or `.claude/skills/` for `aif-reviewer/SKILL.md`. Review changes to aif-integrate, aif-implement, aif-review and aif-migrate. The CLI tracks managed files in `aif/.skills.yaml`. For customized skills or rubrics, run `aif init --agent both` in a new empty directory outside this checkout. Merge missing instructions from that reference manually. Keep local policies. Never replace the consumer's whole configuration with the reference.

## Step 3. Merge configuration

Verify each source exists with matching name, description and rubric. Append the three names to the existing global list once. Merge the rule entries under the existing rules key. Resolve name collisions with the owner. Keep tests, components, other bindings and schema `version: 1`. Set the factory marker only after merging the other keys. Updating skills alone does not set it.

```yaml
factoryVersion: "0.0.4"
reviewMaxRounds: 7
global: [integration-test-quality, unit-test-quality, plan-compliance]
rules:
  integration-test-quality: {type: skill, source: aif/rules/integration-test-quality/SKILL.md, required: true, events: [before_close]}
  unit-test-quality: {type: skill, source: aif/rules/unit-test-quality/SKILL.md, required: true, events: [before_close]}
  plan-compliance: {type: skill, source: aif/rules/plan-compliance/SKILL.md, required: true, events: [before_close]}
```

## Step 4. Update agent instructions

`aif update` leaves `AGENTS.md` (Codex) and `CLAUDE.md` (Claude Code) untouched. In each selected client file merge the following bullet once inside the existing AI Factory block. If the block is missing, append the marked block from the temporary project, preserving the rest. If equivalent instructions already exist, reconcile them in place.

> - On 0.0.4 and later, follow `aif-integrate` to delegate exactly one fresh `aif-reviewer` subagent per round before closure. Return findings to the implementer. Never self-review.

## Step 5. Adapt automation and open work

Keep archived work unchanged. Retain the approved plan, decisions and task progress. For open work finish the tasks, update documentation and complete the checklist. Replace PARENT with the feature or issue ID and TASK with a full task ID. Do not retain the old automatic sequence of integration followed immediately by closure.

1. Run `aif test integration PARENT` on current source. Success enters **Pending Review**. Run `aif review PARENT --prepare` to obtain JSON with the ID, round, limit, snapshot and three ordered rules. Preparation does not spend a round.
2. Give the unchanged JSON, checkout path, baseline revision, ID and actual test outputs to one fresh read-only subagent. Have it follow the installed aif-reviewer skill. It checks integration tests, then unit tests, then the approved plan. The host launches the reviewer. The CLI cannot authenticate it.
3. Submit the real JSON unchanged via `aif review PARENT --report -` on stdin or `aif review PARENT --report FILE` with FILE outside the checkout. The reviewer skill defines the exact JSON fields. Never use individual verdicts or fabricate evidence. A successful submission means saved, not necessarily passed.
4. Inspect `aif context PARENT --full`. Reports live beside the parent under `reviews/review-001.md`, `reviews/review-002.md` and so on. Preserve all reports, including rejected ones. Do not edit history. A pending result needs more evidence. A blocking Critical, Major or Minor finding enters **Changes Requested**. Suggestions alone allow a pass.
5. Return findings to the implementer. Run `aif reopen TASK --reason TEXT` for affected tasks, correct the issue, rerun `aif test unit TASK` and `aif finish TASK`, finish any reopened dependents and rerun integration. Delegate a new review covering prior findings. Rejected stale submissions consume no round. Recheck source, plan and rubric changes before preparing again.
6. Each saved report counts, including pending reports. Seven rounds per parent are allowed by default. Retesting or reopening does not reset history. At the limit without a pass, stop and give the owner the report and unresolved findings. Never raise the limit automatically. A final-round pass is valid.
7. With all three passes the parent returns to **Integration Tests**. Verify `aif check --event before_close --task PARENT` and run `aif close PARENT` only for real work ready to close.

## Step 6. Verify behavior

Run `aif validate`, `aif check --list`, `aif check`, project tests and `aif migrations`. Expect the three required before_close skills and no remaining 0.0.4 step. Later guides may still be pending. Plain `aif check` skips skill reviews.

In a disposable copy with a valid Git base, run `aif context --rule unit-test-quality` and `aif check --event before_close --explain`. Expect the full rubric and all three rules selected. Run `aif check --rule unit-test-quality` without a work ID. Expect PENDING and a nonzero exit because there is no evidence. With an approved, integration-ready item in that copy, run integration and preparation, then confirm premature closure fails with pending review. Use only a genuine reviewer report to verify a successful close. If no such item exists, report that part as unverified.

## Step 7. Roll back or finish

If verification fails, stop new work. Save any new reports separately. Restore the original checkout files, skills manifest, instructions, configuration with its previous marker and matching binary together. Remove only files added by this attempt. Recheck the diff and run the previous `aif validate`. On success report changed files, retained customizations, test results and outstanding reviews. Continue with the next pending guide.
