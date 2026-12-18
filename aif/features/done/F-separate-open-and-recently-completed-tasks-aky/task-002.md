---
ID: F-separate-open-and-recently-completed-tasks-aky/T-002
Kind: task
Name: Render two timestamped task tables
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: [F-separate-open-and-recently-completed-tasks-aky/T-001]
CompletedAt: "2026-12-18T15:55:09.440208141Z"
Tested: 62d027054b9bcb73c892dc7bf2f47d6a568d0621328f441e2580b69ecb5d06cc
Unit: passed
---

## Acceptance criteria
Show open tasks first and up to ten done tasks newest first. Show last successful refresh on both and retain alerts.

## Implementation
Live status separates filtered tasks, sorts completions by timestamp with legacy file times as a fallback and keeps non-task alerts above the tables. TestTaskTables exercises 13 completions, a reopen, stale timestamps and compact displays.

## Unit tests
Verify ordering, limits, legacy timestamps, empty states, stale views and compact terminals.
