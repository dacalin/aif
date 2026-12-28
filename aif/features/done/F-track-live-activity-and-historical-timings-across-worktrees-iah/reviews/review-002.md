---
ID: F-track-live-activity-and-historical-timings-across-worktrees-iah/R-002
Kind: review
Name: Independent review 2
Status: Rejected
Description: ""
Components: []
DependsOn: []
ReviewedAt: "2026-12-28T20:09:42.053636807Z"
Reviewer: timing_review_2
Snapshot: 38c609336934ee70f1b578b5a452463d729257047cd9fa3bbe996bb4b71ad939
---

## Independent review

### integration-test-quality · pass

Configured ./cmd/aif suite passed in 23.853s. cmd/aif/activity_test.go TestInterruptedActivity now checks expired agent and command observations before and after replacement. TestTimingAfterWorktreeRemoval closes and removes the checkout, then compares successive stats snapshots. TestTimedFinish exercises concurrent rule observations, blocking failure, retry and reopening. TestCoordinatorActivity verifies review gates. cmd/aif/live_linux_test.go TestLiveStatus exercises a real terminal and failure recovery.

### unit-test-quality · pass

Configured unit suite passed. internal/worktree/timing_test.go TestHandoffStopsSource and TestHistoryClock verify fixed totals and expiry with controlled times. internal/output/timing_test.go TestActivityDisplay now checks the long task suffix, phase, both clocks and 23/35 at widths 70 and 140. TestParallelStatistics separates elapsed time from overlapping samples. internal/cli/stats_test.go TestActivityLegacy checks missing history. internal/rules/engine_test.go TestObserveSkipsPreview checks preview suppression.

### plan-compliance · fail

D-001 and the local-history ADR are reflected in internal/worktree/timing.go, internal/cli/activity.go and internal/output/timing.go. TestTimedFinish and TestCoordinatorActivity cover task and parent phases, retries, explicit review, check timing and completion. TestParallelStatistics verifies aggregates. TestTimingAfterWorktreeRemoval and TestActivityDisplay verify both prior implementation fixes. One workflow check event still disappears from status.

#### Major · F-track-live-activity-and-historical-timings-across-worktrees-iah/T-002 · internal/cli/stats.go:46

activityFor suppresses every TODO task before examining its observed activity. internal/cli/workflow.go runs task_start checks before d.Start(), so a required task_start check that runs or fails leaves the task TODO and hides both Running Checks and Fixing Checks from status.

- Risk — During a long or rejected start, the dashboard and status JSON show no check progress or blocking failure for that task.
- Correction — Allow current task_start check observations and their failure or interruption through the TODO filter. Keep ordinary unstarted tasks and obsolete completed histories suppressed, with an unknown total until start succeeds.
- Verification — Configure a required task_start rule that captures status --current --json and fails. Assert the captured task has Running Checks and progress, subsequent status shows Fixing Checks, and a successful retry shows Implementing.

### documentation-consistency · pass

aif context, full parent and component views connect aif/overview.md and aif/architecture.md to the accepted local-history ADR and CLI, workflow and rules contracts. aif/config.yaml covers the changed packages. docs/guide.md, README.md, coordinating skills and migrations/v0.0.8/MIGRATION.md describe the additive commands, retention, unknown clocks, expiry and unchanged evidence gates exercised by TestCoordinatorActivity, TestInterruptedActivity and TestTimingUnavailable.

