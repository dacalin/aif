---
ID: F-space-dashboard-sections-41y
Kind: feature
Name: Space dashboard sections
Status: Done
Description: ""
Components: [cli]
DependsOn: []
Integration: passed
Tested: d18ea94548c4140799c95c51c02f60230b99396d9d05c6066115bb99d1f45998
---

## Goal
Improve readability of the live task dashboard.

## Acceptance criteria
In a 135 by 24 terminal separate the summary, tables and column labels with blank lines. On short screens preserve visible tasks. Verify live output in a pseudo-terminal.

## Design
Use spare rows after allocating task slots in internal/output. No change to collection or workflow policy. Coverage is unconfigured. A separate 80% changed-line target would need LCOV and a Git comparison base.

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Only whitespace changes. The README, project overview, architecture, component notes and rules remain accurate. TestTableSpacing covers the layout at five heights and TestLiveStatus checks four blank lines in a running terminal.
