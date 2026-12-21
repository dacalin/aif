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

- Compare actual changes to the agreed scope and architecture impact.
- Verify component adapters, API contracts, topics, consumers, producers, data ownership, security boundaries and relevant ADRs.
- If a decision is missing, reopen the task and require a human-reviewed ADR. Link accepted ADRs from architecture.md.
- Record integration test locations and results.
- Update the overview, architecture, component docs, rules and README as needed.
- Complete the documentation impact checklist and explain unchanged items.

## Step 5. Close the item and report results

- Run `aif close PARENT` to verify current integration evidence and run `before_close` checks. Resolve pending reviews with `aif-review`. Rerun integration after source changes.
- Report test results, checks and closure status.

Never fabricate evidence, bypass a failing check or approve an ADR on behalf of a human.
