---
name: aif-integrate
description: After all tasks are Done, write and run integration tests, update documentation and close the feature or issue.
---

# Integrate and close

Use the feature or issue ID as `PARENT`. Run `aif context PARENT --json` and verify that every task is `Done` before writing integration tests.

## 1. Write integration tests

Read the parent's acceptance criteria or reproduction steps. Write or extend tests that exercise the collaborating components through their real boundaries. Assert observable outcomes, including relevant failure and rollback behavior.

## 2. Run and repair

1. Run `aif test integration PARENT`. This runs the configured `integration` checks. If coverage is configured, the CLI reruns unit tests and checks new-code coverage before running the integration suite.
2. Diagnose failures. If production code needs changes, run `aif reopen TASK --reason "Describe the failure"`. Follow [aif-implement](../aif-implement/SKILL.md) for each affected task, including unit tests and task checks.
3. Once all tasks are `Done` again, rerun `aif test integration PARENT`. Stop on unresolved blockers or missing human approval.

## 3. Document and close

- Record integration test locations and results. Update the overview, architecture, component docs, rules and README as needed. Complete the documentation impact checklist and explain unchanged items.
- Run `aif close PARENT` to verify current integration evidence and run `before_close` checks. Resolve pending reviews with `aif-review`. Rerun integration after source changes.
- Report test results, checks and closure status.

Never fabricate evidence, bypass a failing check or approve an ADR on behalf of a human.
