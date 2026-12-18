---
ID: F-live-status-dashboard-46o/T-002
Kind: task
Name: Collect fresh status snapshots without changing list or JSON
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
Tested: 537b429402772f66857aafc24a61a39bc4286f159b06910dcccb3690c4a08b4c
Unit: passed
---

## Acceptance criteria

Two collections in one process reflect changed records, configuration, worktrees and progress. Preserve ID and option filters, sorting, merged visibility, the list defaults and JSON shape.

## Implementation

Extract a read-only snapshot operation from CLI dispatch and query. Use fresh aggregation state on every call. Return refresh errors to the caller.

## Unit tests

Use temporary records and controlled Git inputs. Change and remove a task between reads. Test current-only and merged views, empty results, missing base, malformed input followed by recovery and stable JSON.

Extracted snapshot collection and added TestRefreshStatus in internal/cli/query_test.go for fresh reads, scoped results, malformed data and recovery. Added terminal and display-width dependencies for the next tasks. Changed-line coverage is unconfigured.
