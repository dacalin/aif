---
name: aif-implement
description: Implement a planned feature, issue or task. Write and run unit tests, pass task checks and, for a whole item, write and run integration tests before closing.
---

# Implement planned work

**For each task** — Implement → write unit tests → run unit tests and coverage → run task checks → finish.

**After all tasks pass** — Write integration tests → run integration tests → update documentation → close.

## 1. Read the plan and select a task

- Run `aif context ID --json`. Read the linked plan or investigation, solution, decisions, component rules and `aif/config.yaml`. Check `tests.unit`, `tests.integration` and the new-code coverage policy.
- Run `aif start ID`. For a requested worktree, use `aif start ID --worktree --json` instead and continue only in `document.Worktree`. Read the context again there.
- Use the returned task ID as `TASK` and its feature or issue ID as `PARENT`. Respect dependencies and human approval requirements. If the parent is ready for integration, skip to step 5.
- Resume from the recorded state. If there are no tasks, return to planning. If a suite is missing, report the configuration gap. Never substitute a no-op for a test.

## 2. Implement the selected task

Read the task's acceptance criteria. Implement only its scope. Record decisions and update the implementation notes in the task document. Pause for human approval if an architecture decision is needed.

## 3. Write and run unit tests

1. Write or extend focused unit tests for the changed behavior. Cover success, boundaries and failure paths. For a defect include a regression test that would catch the original bug.
2. Run `aif test unit TASK`. This runs the configured suite and enforces the configured minimum on new executable lines.
3. Inspect the result. Add meaningful assertions for uncovered paths. Diagnose failures, fix the implementation or tests and rerun until green. Never lower the threshold or exclude code to pass.
4. Record test locations and results in the task. If coverage is unconfigured, report it as unverified. Never claim a percentage from a whole-project metric.

## 4. Run checks and finish the task

- Run `aif finish TASK`. This runs the applicable `task_finish` checks before marking the task `Done`. Preview the selection with `aif check --event task_finish --task TASK --explain`.
- Resolve failures. For pending reviews, follow `aif-review`. After source changes rerun `aif test unit TASK`, then retry `aif finish TASK`.
- **Single task request** — Report the result and stop, even if it was the last task.
- **Whole feature or issue** — Run `aif start PARENT` and repeat steps 2–4 for each remaining task. Stop and report unresolved blockers.

## 5. Integrate the whole item

Only when every task is `Done`, follow [aif-integrate](../aif-integrate/SKILL.md).
Write or extend integration tests from the parent's acceptance criteria, run `aif test integration PARENT`, resolve failures, update documentation and run `aif close PARENT`.

Use `aif --help` for syntax. Never bypass failing checks or approve an ADR on behalf of a human.
