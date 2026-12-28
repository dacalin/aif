---
ID: F-track-live-activity-and-historical-timings-across-worktrees-iah/T-002
Kind: task
Name: Present elapsed time and historical stats and update agent guidance
Status: Done
Description: ""
Components: [cli, rules, workflow]
DependsOn: [F-track-live-activity-and-historical-timings-across-worktrees-iah/T-001]
CompletedAt: "2026-12-28T20:14:41.203543757Z"
Tested: 62c4313dd8543215afdd93a7d6d64b59786731a89f212bdb5205115f8072b2c4
Unit: passed
---

## Acceptance criteria
Render both clocks and progress in status, aggregate stats and document commands, skill usage and migration.

## Implementation
Added live and JSON clocks, local stats, updated skills and the unreleased 0.0.8 migration. TestActivityLegacy, TestActivityDisplay and TestParallelStatistics passed.

## Unit tests
Cover parallel duration aggregation, compact display, legacy evidence, retries and missing history.

## Follow-up and prevention
Review 2. Surface task_start observations before the workflow marks the task started. TestStartCheckActivity covers interrupted and obsolete observations.
Review 1. Compact rows now shorten long IDs before showing activity, both clocks and check progress. TestActivityDisplay covers the feature ID at width 70.

<!-- For each correction record the request, root cause or uncertainty, prevention recommendation and outcome. -->
