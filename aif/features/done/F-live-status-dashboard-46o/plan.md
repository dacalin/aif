---
ID: F-live-status-dashboard-46o
Kind: feature
Name: Live status dashboard
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
Integration: passed
Tested: e40193f1a6ef1675b3ae76ec3143271ef6be04273b135c702bc54f2f9ae20f58
---

## Goal

Keep `aif status` open in a terminal so a developer can see project progress and spot work that needs intervention while other processes update the project.

## Acceptance criteria

- Show the first view immediately. Refresh in place every five seconds until Ctrl+C. Show the last successful refresh time and an exit hint. Leave the terminal usable on exit.
- Preserve worktree state, branch, progress counts, notes and existing filters, including `status ID`, `--current` and `--include-merged`. Recompute the view from disk and Git on every refresh.
- Use a yellow background for failed unit or integration tests and red for approval blockers or worktree problems. If both apply, use red and show both reasons. Highlight the full row with readable text. Reset styling before the next row. Clear resolved alerts on the next refresh.
- For example, a proposed ADR reads “Approval needed”. Once approved it returns to normal. A task waiting only on an ordinary unfinished prerequisite shows the dependency without highlighting.
- Keep `aif list`, `status --json` and redirected or piped status output single-shot and free of terminal controls. Respect NO_COLOR with textual alerts. Use plain output on unsupported terminals.
- If a refresh fails after a successful frame, mark the view stale, show the error and retry on the next tick. Preserve existing startup failures and exit codes.

## Design

Use the existing CLI, workflow, worktree and output packages. Keep one read-only foreground loop per interactive status invocation. No background service, new record format or architecture change is planned.

Separate snapshot collection from presentation in `internal/cli/query.go`. Reload current records, validation, config, worktrees and comparison data for each frame. Keep filters fixed and serialize refreshes. Skip missed ticks when collection takes longer than five seconds. Never hold a writer lock between frames.

Derive attention reasons from current data. Workflow owns pending or stale ADR approvals and failed tests. Worktree logic identifies conflicts, deletions, inaccessible worktrees and unknown ancestry. Show reasons on affected rows, including tasks blocked on an ADR. Ordinary dirty worktrees, missing optional base configuration, ready tasks and normal progress remain neutral. Preserve existing notes.

Build the frame in `internal/output` before writing. Align columns before applying styles, sanitize embedded terminal controls and erase obsolete rows. Keep alert counts and reasons visible on narrow or short terminals. Handle interrupts and cleanup in the CLI. Keep JSON version 1 unchanged.

## Integration scenarios

1. Run status in a temporary terminal project. Change a task from another process. Verify the next scheduled frame updates the count and state without restarting or appending dashboards.
2. Introduce and resolve a divergent worktree record. Check both conflicting rows, reasons, color reset and recovery. Repeat with NO_COLOR and with a scoped ID.
3. Simulate a transient read failure and recovery. Interrupt the running command and verify prompt exit, terminal restoration and absence of locks or project writes.
4. Capture piped output, parse exactly one JSON response and run list. Check bounded completion, existing filters and absence of escape sequences.
5. Fail a unit test and an integration test. Verify yellow rows, then pass each suite and verify the corresponding highlight clears. A simultaneous conflict turns the row red until resolved.

## Verification

Run the configured unit and integration suites and `make test check`. Changed-line coverage is unconfigured. Proposed separately, use an 80% changed executable line minimum with a Go coverage profile converted to LCOV at `{coverage}` and a configured Git comparison base. This plan does not enable that policy.

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated CLI help, README and aif/architecture.md. The overview, component boundaries and development rules still apply.

## Verification results

All four tasks passed their configured unit suites and required checks. The integration suite passed, including TestLiveStatus on a Linux pseudo-terminal and TestStatusSnapshots for pipes and JSON. Additional terminal checks verified conflict resolution, NO_COLOR, transient errors and recovery. Windows amd64 and macOS arm64 builds compiled. Changed-line coverage remains unconfigured.
