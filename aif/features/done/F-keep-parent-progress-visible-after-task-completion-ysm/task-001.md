---
ID: F-keep-parent-progress-visible-after-task-completion-ysm/T-001
Kind: task
Name: Show live feature and issue activity throughout the lifecycle
Status: Done
Description: ""
Components: [cli]
DependsOn: []
CompletedAt: "2026-12-22T10:41:17.832325074Z"
Tested: a406a7871a28300c306862b44d23d120d969444b7fe9c1ad2a0bf4404937a4d6
Unit: passed
---

## Acceptance criteria
Show open parent rows, progress and current activity without duplicating alerts or changing task counters. Preserve filters, recent tasks, timestamps and compact display.

## Implementation
Use snapshot records and configured review limit. Keep the existing workflow and terminal refresh interval.

## Unit tests
Cover planning through review, failures, legacy evidence, multiple parents, small displays, reopening and closure.
