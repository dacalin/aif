---
ID: F-live-status-dashboard-46o/T-003
Kind: task
Name: Render aligned dashboard rows with yellow and red backgrounds
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: [F-live-status-dashboard-46o/T-001, F-live-status-dashboard-46o/T-002]
Tested: 86fadd4946c39a90c06f7be0eb1ce145c235d0ab1985d98d93eb49efdf20cf0c
Unit: passed
---

## Acceptance criteria

Use yellow backgrounds for failed unit or integration tests and red for approval blockers or worktree problems. Red takes precedence if both apply. Show all reasons and reset styling after every row. Preserve alignment, notes, counts and branch details. Provide plain textual alerts with color disabled.

## Implementation

Build a buffered terminal frame in internal/output. Apply styling after measuring columns. Include refresh time, alert count, stale indicator and exit hint. Keep single-shot output separate.

## Unit tests

Compare captured frames for adjacent yellow, red and neutral rows, mixed alerts, passing retests, malicious escape characters, NO_COLOR, long names, narrow screens, empty data and a shorter refresh that clears stale rows.

Implemented bounded, buffered frames with priority ordering, sanitized text, readable backgrounds and explicit reasons. Added internal/output/live_test.go for mixed alerts, recovery, compact layouts and color suppression. Changed-line coverage is unconfigured.
