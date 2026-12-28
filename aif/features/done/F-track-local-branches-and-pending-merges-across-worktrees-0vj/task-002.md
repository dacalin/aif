---
ID: F-track-local-branches-and-pending-merges-across-worktrees-0vj/T-002
Kind: task
Name: Display branch status and filters and optionally refresh remote base
Status: Done
Description: ""
Components: [cli, rules]
DependsOn: [F-track-local-branches-and-pending-merges-across-worktrees-0vj/T-001]
CompletedAt: "2026-12-27T17:41:51.115386227Z"
Tested: 1328b3173977790ff36ed2c82363d26616d64117d8f2d28b69147a1e9ad64216
Unit: passed
---

## Acceptance criteria
Expose static and live views and opt-in asynchronous fetch.

## Implementation
Added branch filters, JSON, terminal table and opt-in asynchronous base refresh. TestBranchOptions, TestFetchInterval and TestBranchTable passed.

## Unit tests
Filter exclusivity, compact views, colors, scheduling and failed fetches.

## Follow-up and prevention

<!-- For each correction record the request, root cause or uncertainty, prevention recommendation and outcome. -->
