---
ID: F-track-live-activity-and-historical-timings-across-worktrees-iah/R-003
Kind: review
Name: Independent review 3
Status: Rejected
Description: ""
Components: []
DependsOn: []
ReviewedAt: "2026-12-28T20:12:02.842763863Z"
Reviewer: timing_review_3
Snapshot: 295b3be41b60eb113dd59525067fe834f8d99886dc0dc33b4cccfa5927205e15
---

## Independent review

### integration-test-quality · pass

Configured ./cmd/aif passed in 23.520s. cmd/aif/activity_test.go TestTimedStart now observes a real task_start subprocess while TODO, rejected start with unknown total and successful retry. TestTimedFinish checks parallel progress, failure, retry and reopening. TestInterruptedActivity, TestTimingAfterWorktreeRemoval and TestCoordinatorActivity verify expiry, retained frozen history and review gates.

### unit-test-quality · pass

Configured unit suite passed. internal/cli/stats_test.go TestStartCheckActivity checks stale and obsolete TODO observations. internal/worktree/timing_test.go TestHistoryClock and TestHandoffStopsSource verify expiry and frozen totals. internal/output/timing_test.go TestActivityDisplay checks 23/35 and both clocks at 70 and 140 columns with a long ID. TestParallelStatistics separates wall time from concurrent samples. internal/rules/engine_test.go TestObserveSkipsPreview checks preview suppression.

### plan-compliance · fail

D-001 and the local-history ADR are reflected in internal/worktree/timing.go, internal/cli/activity.go and internal/output/timing.go. TestTimedStart, TestTimedFinish, TestCoordinatorActivity and TestTimingAfterWorktreeRemoval verify progress, clocks, review, retries, closure and handoff. TestActivityDisplay and TestParallelStatistics verify rendering and aggregate metrics. All prior findings are fixed. Parent reopening can still publish a workflow label as a running test.

#### Major · F-track-live-activity-and-historical-timings-across-worktrees-iah/T-001 · internal/cli/activity.go:94

onReopen writes the raw parent status as a persistent activity. After a successful unit test, run aif reopen PARENT --reason retry. Records.Reopen retains the child’s passed evidence and Phase returns Unit Testing. The parent now shows Unit Testing indefinitely with source state even though no suite is running. Reopening one task while an independent sibling has passed unit tests produces the same result.

- Risk — Status and stats misidentify waiting time as test execution, violating the explicit requirement to show Unit Testing only during execution.
- Correction — Share parentState’s phase mapping with onReopen while retaining the clock restart behavior for completed parents.
- Verification — Extend cmd/aif/activity_test.go to reopen a parent after a child passes unit tests. Assert the child remains Tests Passed, the parent activity is Working, and stats contains no invented parent Unit Testing interval.

### documentation-consistency · pass

aif context, full parent and component views connect aif/overview.md, aif/architecture.md and the accepted local-history ADR to CLI, workflow and rules contracts. aif/config.yaml covers the changed packages. docs/guide.md, README.md, coordinating skills and migrations/v0.0.8/MIGRATION.md describe the additive commands, TODO start checks, expiry, retention, unknown clocks and evidence boundaries exercised by TestTimedStart, TestInterruptedActivity and TestTimingUnavailable.

