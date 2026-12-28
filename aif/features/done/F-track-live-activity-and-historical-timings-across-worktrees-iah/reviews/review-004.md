---
ID: F-track-live-activity-and-historical-timings-across-worktrees-iah/R-004
Kind: review
Name: Independent review 4
Status: Rejected
Description: ""
Components: []
DependsOn: []
ReviewedAt: "2026-12-28T20:14:13.06738313Z"
Reviewer: timing_review_4
Snapshot: 5ba4e09c15518fecb3d64f33cc17a8fc6382ac3b5854c46040c722b0cde04c8c
---

## Independent review

### integration-test-quality · pass

Configured cmd/aif suite passed. In cmd/aif/activity_test.go, TestTimedStart and TestTimedFinish capture live status from a real parallel rule and verify rejection and retry. TestInterruptedActivity covers expiry and recovery. TestReopenParentAfterUnit verifies both status and phase counts. TestTimingAfterWorktreeRemoval verifies retained frozen totals after a successful initial handoff.

### unit-test-quality · pass

Configured unit suite passed. internal/worktree/timing_test.go TestHistoryClock and TestClockIsolation cover stale observations, frozen totals, unknown starts, checkout isolation and malformed storage. internal/output/timing_test.go TestParallelStatistics and TestActivityDisplay check overlapping durations, failure counts, mean, maximum and 23/35 at widths 70 and 140. internal/cli/stats_test.go TestParentPhaseAfterUnit and TestStartCheckActivity cover prior regressions.

### plan-compliance · fail

D-001 and the accepted local-history ADR are reflected in internal/worktree/timing.go and internal/output/timing.go. TestReopenParentAfterUnit confirms the previous reopen finding is fixed. TestCoordinatorActivity and TestInterruptedActivity verify declarations, evidence boundaries and expiry. TestTimedStart, TestTimedFinish, TestParallelStatistics and TestActivityDisplay cover progress, retry, metrics and compact presentation. The successful first-start handoff is fixed, but a rejected initial start followed by a retry bypasses clock transfer.

#### Major · F-track-live-activity-and-historical-timings-across-worktrees-iah/T-001 · internal/cli/worktree.go:95

startWorktree calls transferClock only when fresh is true. A failing plan_ready or task_start check exits app.workflow after the checkout and handoff metadata have been created. On a successful retry, existingCheckout finds that checkout, so fresh is false and the clock is never transferred.

- Risk — The linked parent loses its known creation time and the planning copy keeps accumulating wall time even after successful closure and removal of the linked worktree.
- Correction — Make clock transfer recoverable for an existing handoff, using the recorded source and guarding against duplicate transfers or unrelated checkouts. Preserve the source clock until target publication succeeds.
- Verification — Commit a required task_start rule that initially fails, run start ID --worktree, allow the rule and retry against the existing checkout. Verify the linked parent inherits the creation time and the source becomes Handed off. Close and remove the linked checkout and assert both totals remain frozen.

### documentation-consistency · pass

aif/overview.md, aif/architecture.md and full cli, workflow and rules contexts link the accepted timing ADR and describe ownership consistent with aif/config.yaml. docs/guide.md, README.md, coordinating skills and migrations/v0.0.8/MIGRATION.md describe the intended handoff behavior, additive JSON, storage, expiry, recovery and review boundaries exercised by TestTimingAfterWorktreeRemoval, TestInterruptedActivity and TestCoordinatorActivity. The retry defect is in the implementation.

