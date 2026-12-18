---
ID: F-live-status-dashboard-46o/T-004
Kind: task
Name: Refresh interactive status every five seconds and restore the terminal
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: [F-live-status-dashboard-46o/T-003]
Tested: 6300184df24d53f742158c9cad2568a8c6518c99045b4e70ce7e8df6c627e417
Unit: passed
---

## Acceptance criteria

Render immediately and every five seconds only for interactive status. Serialize slow reads, retry transient errors with a stale warning and restore terminal state on interrupt or error. Keep JSON, pipes and list single-shot.

## Implementation

Coordinate a cancellable ticker and terminal cleanup in internal/cli. Update help and README with examples and alert meanings.

## Unit tests

Use controlled ticks and injected snapshots to test immediate output, five-second cadence, missed ticks, no overlap, first read failure, stale recovery, cancellation and write errors. Test mode selection for terminal, redirected, JSON, list and unsupported terminal cases.

Implemented terminal detection, five-second polling, stale view recovery and interrupt cleanup. Updated help and README. Tests in internal/cli/live_test.go cover selection, skipped ticks, retry, cancellation and output errors. Changed-line coverage is unconfigured.
