---
ID: F-track-live-activity-and-historical-timings-across-worktrees-iah/T-001
Kind: task
Name: Record local activity and instrument workflow and parallel checks
Status: Done
Description: ""
Components: [cli, rules, workflow]
DependsOn: []
CompletedAt: "2026-12-28T20:14:40.869118825Z"
Tested: 62c4313dd8543215afdd93a7d6d64b59786731a89f212bdb5205115f8072b2c4
Unit: passed
---

## Acceptance criteria
Record per-checkout activity, attempts and concurrent rule progress without modifying workflow evidence.


## Implementation
Implemented atomic per-checkout history, agent declarations and parallel observers. Unit cases TestHistoryClock, TestClockIsolation and TestObserveSkipsPreview passed.

## Unit tests
Exercise deterministic elapsed time, expiry, failure, reopening and atomic read/write isolation.

## Follow-up and prevention
Review 4. Verify source and target ownership from handoff metadata on successful retries and preserve already transferred clocks. TestClockOwnership covers unrelated checkouts.
Review 3. Use the same parent activity mapping after reopen. TestParentPhaseAfterUnit distinguishes waiting from active suite execution.
Review 1. Publish the target after successful start before freezing the source. TestHandoffStopsSource verifies the frozen total.

<!-- For each correction record the request, root cause or uncertainty, prevention recommendation and outcome. -->
