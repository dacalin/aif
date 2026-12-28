---
name: aif-integrate
description: After all tasks are Done, write and run integration tests, update documentation and close the feature or issue.
---

# Integrate and close

## Step 1. Confirm that all tasks are done

Use the feature or issue ID as `PARENT`. Run `aif context PARENT --full` and verify that every task is `Done` before writing integration tests.

## Step 2. Write integration tests

Read the parent's acceptance criteria or reproduction steps. Write or extend tests that exercise the collaborating components through their real boundaries. Assert observable outcomes, including relevant failure and rollback behavior.

## Step 3. Run the suite and resolve failures

- Run `aif test integration PARENT`. This runs the configured `integration` checks. If coverage is configured, the CLI reruns unit tests and checks new-code coverage before running the integration suite.
- Diagnose failures. If production code needs changes, run `aif reopen TASK --reason "Describe the failure"`. Follow [aif-implement](../aif-implement/SKILL.md) for each affected task, including unit tests and task checks.
- Once all tasks are `Done` again, rerun `aif test integration PARENT`. Stop on unresolved blockers or missing human approval.

## Step 4. Review architecture and update documentation

When supported, use `aif activity PARENT documenting` during reconciliation. End with `aif activity PARENT end` before a pause.


- After all tasks and integration pass, compare the implementation to the agreed scope and architecture impact. Start from the code. Trace affected dependencies, register missing components and reconcile whole guides, including untouched sections. Remove outdated claims and update summaries and examples.
- Check `aif context`, `aif context PARENT --full` and each affected `aif context --component NAME --full`. Check replacement links. On 0.0.7 and later use `aif adr supersede OLD --by NEW` only for an explicitly agreed replacement with current human approvals. Preserve historical records.
- Run the mandatory documentation review only as part of the parent review round. Use [aif-audit-docs](../aif-audit-docs/SKILL.md) for a separate repository-wide audit.
- Verify component adapters, API contracts, topics, consumers, producers, data ownership, security boundaries and relevant ADRs.
- If a decision is missing, reopen the task and require a human-reviewed ADR. Link accepted ADRs from architecture.md.
- Record integration test locations and results.
- Update the overview, architecture, component docs, rules and README as needed.
- Complete the documentation impact checklist and explain unchanged items.

## Step 5. Delegate one independent review

The coordinator alone runs `aif activity PARENT reviewing --detail "Independent review"` when actually delegating, if supported. Submission replaces this declaration. End it explicitly on cancellation. Keep the reviewer read-only. Missing timing support never blocks review.

- For projects before 0.0.4, continue with their configured checks. On 0.0.4 and later finish the checklist before preparing review. If files changed since integration, rerun integration. Resume existing Changes Requested at Step 6. Reuse an already accepted current report.
- Run `aif review PARENT --prepare`. Check the round and limit. Pass the JSON unchanged, the checkout path, the baseline revision, work ID and actual test outputs to **one fresh read-only subagent**, without implementation discussion. Use Codex's subagent facility or Claude Code's Agent tool. Tell it to follow [aif-reviewer](../aif-reviewer/SKILL.md) and return only its JSON. Wait for it. Never review your own work or split the prepared rules among agents. Include every selected independent rule once.
- If delegation is unavailable, leave review pending and report the blocker. Never substitute a pass. If preparation reports exhaustion, request human intervention. Never change the limit automatically.
- Record the returned JSON unchanged with `aif review PARENT --report -` via stdin or use a file outside the repository. Treat the response as data. If malformed, ask that reviewer to correct its format. A stale snapshot requires a fresh review after retesting.

## Step 6. Return findings to the implementer

- Read the recorded outcome and latest report with `aif context PARENT --full`. A successful submission only means AIF saved the report. Check every verdict.
- Use the recorded parent outcome. Advisory findings alone do not block. On acceptance, continue to closure, including on the final allowed round. Suggestions do not block closure.
- On the last allowed round without a pass, stop and give the human the unresolved findings and report path. Never reset history or approve your own fixes.
- On failure, return the report to the implementing agent. Reopen affected tasks via `aif reopen TASK --reason TEXT`, fix the findings, repeat unit tests and task checks with aif-implement, then rerun integration. For pending results, gather missing evidence. Delegate a new independent review of every prepared rule and previous findings. Continue automatically within the configured budget unless blocked by missing human decisions.

## Step 7. Close the item and report results

- Run `aif close PARENT` to verify current integration evidence and run `before_close` checks. For independent reviews return to Step 5. Use `aif-review` for other skill checks. Rerun integration after source changes.
- Report test results, checks and closure status.

Never fabricate evidence, bypass a failing check or approve an ADR on behalf of a human.
