---
ID: F-live-status-dashboard-46o/T-001
Kind: task
Name: Classify actionable workflow and worktree states
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
Tested: be028752e4b2335156351c844f4efb472cba65f45afcf5be8dcd073286581a25
Unit: passed
---

## Acceptance criteria

Return explicit reasons for proposed or stale ADRs, tasks blocked on them, failed tests, conflicts, deletions, inaccessible worktrees and unknown ancestry. Keep test failures distinct from approval and worktree alerts, retaining all applicable reasons. Clear resolved reasons. Ordinary waits and progress stay neutral.

## Implementation

Keep pure classification with the existing workflow and worktree types. Do not mutate records or persist presentation data.

## Unit tests

Table-test approved, stale, proposed, rejected and superseded ADRs, mixed blockers, failed and passing unit and integration tests, concurrent failures and conflicts, both conflict copies, deletion and normal dirty trees. Check repeatability.

Added independent approval, test and worktree indicators. Unit cases in workflow and worktree attention_test.go cover classification and retests. Changed-line coverage is unconfigured.
