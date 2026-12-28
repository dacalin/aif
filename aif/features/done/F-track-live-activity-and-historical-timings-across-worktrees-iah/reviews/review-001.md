---
ID: F-track-live-activity-and-historical-timings-across-worktrees-iah/R-001
Kind: review
Name: Independent review 1
Status: Rejected
Description: ""
Components: []
DependsOn: []
ReviewedAt: "2026-12-28T20:06:47.096414956Z"
Reviewer: timing_review_1
Snapshot: 194b5b7460a748405e2f001e5ee40d73d1e501fac6ab89d40a2a188cc3b10813
---

## Independent review

### integration-test-quality · fail

Configured ./cmd/aif suite passed. cmd/aif/activity_test.go TestTimedFinish exercises real parallel commands, rejected finish, retry and reopening. TestCoordinatorActivity verifies review gates. TestTimingAfterWorktreeRemoval reads linked checkout activity. No CLI scenario covers stale or interrupted observations.

#### Major · F-track-live-activity-and-historical-timings-across-worktrees-iah/T-001 · cmd/aif/activity_test.go:27

The approved interruption and stale-entry scenarios are absent from the CLI suite. TestHistoryClock only exercises a stale agent span in memory.

- Risk — Status could keep reporting an expired command as running or stats could include interrupted time without breaking the suite.
- Correction — Seed an expired command and declaration in a disposable Git project using deterministic timestamps. Read status and stats, then replace the observations with fresh activity.
- Verification — Assert Interrupted, no active rules, incomplete counts, exclusion from completed duration samples and successful recovery through the CLI.

### unit-test-quality · pass

Configured internal package tests passed. internal/worktree/timing_test.go TestHistoryClock checks expiry, frozen totals, failures and missing history. TestClockIsolation checks checkout partitioning and corruption. internal/cli/stats_test.go TestActivityLegacy checks unknown times and evidence fallback. internal/rules/engine_test.go TestObserveSkipsPreview checks preview suppression.

### plan-compliance · fail

D-001 and the local-history ADR are reflected in internal/worktree/timing.go, internal/cli/activity.go and internal/output/timing.go. TestTimedFinish covers Tests Passed, declared review, progress, failure, slowest rules and retries. TestCoordinatorActivity covers pending versus active review and closure. TestParallelStatistics covers aggregates. TestActivityDisplay covers 23/35 with two workers, but its short ID misses compact clipping. The handoff leaves a running source total.

#### Major · F-track-live-activity-and-historical-timings-across-worktrees-iah/T-001 · internal/cli/worktree.go:190

transferClock marks the source Handed off but History.Set freezes only Done. Statistics returns both histories, so the source total continues growing indefinitely even after the linked parent closes and its worktree is removed.

- Risk — A completed feature has a second, ever-increasing total in historical stats.
- Correction — Freeze the source clock at successful handoff or consolidate handed-off rows while retaining prior phase measurements. Do not mark the source handed off if target publication fails.
- Verification — Start a planned parent with --worktree, close it there, remove the checkout and compare stats at two later times. All completed and handed-off totals must stay fixed.

#### Major · F-track-live-activity-and-historical-timings-across-worktrees-iah/T-002 · internal/output/live.go:162

Below 72 columns the task line places the full ID after the clocks and notes and before the activity. At width 70 the feature's own task ID plus '1m43s / 10m0s  23/35 mypy, vet' pushes Running Checks entirely beyond the visible line.

- Risk — The compact dashboard hides the current phase and often the task suffix during the long checks this feature targets.
- Correction — Budget compact task columns with shortID and prioritize phase, clocks and progress over optional details.
- Verification — Extend TestActivityDisplay with a realistic long task ID at width 70 and assert the rendered frame includes the task suffix, phase, both clocks and progress.

### documentation-consistency · pass

aif context, full parent and component views connect aif/overview.md and aif/architecture.md to the accepted local-history ADR, CLI, workflow and rules contracts. aif/config.yaml covers the changed packages. docs/guide.md documents expiry, unknown clocks, privacy, retention and stats. README.md, coordinating skills and migrations/v0.0.8/MIGRATION.md describe the additive commands and unchanged evidence gates exercised by TestCoordinatorActivity and TestTimingUnavailable.

