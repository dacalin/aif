---
ID: F-space-dashboard-sections-41y/T-001
Kind: task
Name: Use spare terminal rows for table spacing
Status: Done
Description: ""
Components: [cli]
DependsOn: []
CompletedAt: "2026-12-18T16:00:25.179523381Z"
Tested: c406de2b55d7d00d1cbdfa429268a1b05e429c8ec5c4482d91422199f0f6c703
Unit: passed
---

## Acceptance criteria
Insert whitespace only when no task would be displaced.

## Implementation
Prioritize the gap between tables, then below the summary, then under both column headings.

## Unit tests
Check exact rows at multiple heights with an empty open table and ten completed tasks.

TestTableSpacing passed at five heights and all task checks passed. Changed-line coverage is unconfigured.
