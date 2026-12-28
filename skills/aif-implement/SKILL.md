---
name: aif-implement
description: Track follow-up corrections and implement a feature, issue or task. Write and run unit tests, pass task checks and, for a whole item, write and run integration tests before closing.
---

# Implement planned work

**For each task** — Implement → write unit tests → run unit tests and coverage → run task checks → finish.

**After all tasks pass** — Write integration tests → run integration tests → update documentation → close.

## Step 1. Identify tracked work before editing

Answer questions without edits or a task. For every code change, including a one-line follow-up without an ID, check `aif status --json`, `aif list --kind task` and candidate parents with `aif context PARENT --full`. Match the request to acceptance criteria, files and history. Ask if ownership or scope remains ambiguous.

- **Existing scope** — Resume the matching active task. For a completed task, automatically run `aif reopen TASK --reason "Specific correction"` even if archived. No fresh approval is needed for an unchanged, valid approved plan. Refresh context and check dependencies and approval gates before editing.
- **New requirement** — For an open parent, revisit its plan, obtain renewed approval and add a follow-up task with acceptance criteria and tests. For a closed parent, create a linked feature referencing the original ID. Route independent work through [aif-create-feature](../aif-create-feature/SKILL.md) or [aif-investigate](../aif-investigate/SKILL.md) for a defect. Respect the project's planning gates.
- **No matching task** — Plan tracked work before editing. Never assign changes to the most recent task just because it is nearby.

### Start or resume

- Run `aif context ID` and `aif context --rule NAME` for any unclear policy. Read the linked plan or investigation, solution, decisions, component rules and `aif/config.yaml`. Check `tests.unit`, `tests.integration` and the new-code coverage policy.
- Run `aif start ID` for work that needs starting. For an already working task, resume in its assigned checkout. For a requested worktree, use `aif start ID --worktree --json` instead and continue only in `document.Worktree`. Read the context again there.
- Use the selected task ID as `TASK` and its feature or issue ID as `PARENT`. Respect dependencies and human approval requirements. If the parent is ready for integration and no correction is needed, skip to step 5.
- Resume from the recorded state. If there are no tasks, return to planning. If a suite is missing, report the configuration gap. Never substitute a no-op for a test.

## Step 2. Implement the selected task

When the CLI supports activity, declare resumed work with `aif activity TASK implementing`. Use `aif activity TASK documenting` when writing results and `aif activity TASK end` before an idle pause. Tests and finish publish their own phases. Use only non-sensitive labels. Timing failures do not change the required workflow.

- Read the task's acceptance criteria. Implement only its scope.
- Update the task notes. On 0.0.3 and later, record routine implementation choices with `aif decision add PARENT NAME --routine`.
- If a material question arises, **pause the entire item**. Use `aif decision add PARENT "Question?"` and follow the planning or investigation skill to collect a real answer, update the plan, resubmit and obtain renewed approval before resuming.
- For new architecture decisions, pause, create the ADR with `aif adr add ID NAME`, and discuss it with the user.
- Require human ADR approval and renewed plan approval for changes in scope. Never record invented approvals.

## Step 3. Write and run unit tests

- Write or extend focused unit tests for the changed behavior. Cover success, boundaries and failure paths. For a defect include a regression test that would catch the original bug.
- Run `aif test unit TASK`. This runs the configured suite and enforces the configured minimum on new executable lines.
- Inspect the result. Add meaningful assertions for uncovered paths. Diagnose failures, fix the implementation or tests and rerun until green. Never lower the threshold or exclude code to pass.
- Record test locations and results in the task. If coverage is unconfigured, report it as unverified. Never claim a percentage from a whole-project metric.

## Step 4. Run checks and finish the task

- For user corrections, follow [aif-learn](../aif-learn/SKILL.md) before finishing. Append the request, root cause or uncertainty, prevention recommendation and outcome under **Follow-up and prevention** in the task. Add the section to older tasks only when needed. Preserve earlier entries and mark unapproved proposals as proposed. Check documentation impact and repeat tests if source changed.
- Run `aif finish TASK`. This runs the applicable `task_finish` checks before marking the task `Done`. Preview the selection with `aif check --event task_finish --task TASK --explain`.
- Resolve failures. For pending reviews, follow `aif-review`. After source changes rerun `aif test unit TASK`, then retry `aif finish TASK`.
- **Correction to completed work** — Restore invalidated dependent tasks in dependency order through steps 1–4. Respect blockers and unrelated open work. When all tasks are done, continue to step 5 even for a single reopened task. Recheck documentation and retain review history and round limits.
- **Other single task request** — Report the result and stop, even if it was the last task.
- **Whole feature or issue** — Run `aif start PARENT` and repeat steps 2–4 for each remaining task. Stop and report unresolved blockers.

## Step 5. Integrate the whole item

For Changes Requested, follow the latest independent report and reopen affected tasks with their findings. For Pending Review, resume aif-integrate at Step 5. Never self-review.

Only when every task is `Done`, follow [aif-integrate](../aif-integrate/SKILL.md).
Write or extend integration tests from the parent's acceptance criteria, run `aif test integration PARENT`, resolve failures, update documentation, complete the independent review loop in aif-integrate and run `aif close PARENT`.

Use `aif --help` for syntax. Never bypass failing checks or approve an ADR on behalf of a human.
