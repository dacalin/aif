---
ID: F-track-live-activity-and-historical-timings-across-worktrees-iah/D-001
Kind: decision
Name: Show both timers for tasks and parents and include historical stats in this feature?
Status: Accepted
Description: ""
Components: [cli, rules, workflow]
DependsOn: []
ApprovedAt: "2026-12-28T09:39:39Z"
DecisionType: question
Digest: 0ea812164b5d800704c857037ccf08c9c8790108a10de0e6cdf3107d00c64d79
Reference: 'Chat reply on 2026-12-28: 1. si, 2. Si. 3. 3. s i'
Reviewer: Project owner
---

## Question

Show both timers for tasks and parents and include historical stats in this feature?

## Context

A short test can appear to run throughout reviews and dozens of checks.

## Alternatives

Show activity duration only, restrict visibility to tasks or defer historical reporting.

## Recommendation

Show both clocks, include features and issues and ship stats alongside instrumentation.

## Decision

Show elapsed activity and overall time, include features and issues, and provide historical aif stats in this feature.

## Consequences

The design needs cross-worktree timing history and must distinguish waiting from actual execution.
