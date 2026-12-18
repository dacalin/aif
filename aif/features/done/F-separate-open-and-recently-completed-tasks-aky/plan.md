---
ID: F-separate-open-and-recently-completed-tasks-aky
Kind: feature
Name: Separate open and recently completed tasks
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
Integration: passed
Tested: 5e44295a7b810c4763476bc2a66a7e872fc5c7e432258405987d697ac3cd3fdc
---

## Goal
Split live status into open tasks and the ten most recent completions.

## Acceptance criteria
Show two independently labeled tables with the last successful refresh time. A finished task moves to the top of Done and a reopened task returns to Open. Keep non-task alerts visible and preserve list, pipe and JSON behavior.

## Design
Record UTC completion times in existing task metadata. Estimate legacy order using local modification times. Filter before sorting and limiting. Verify transitions and table headings through a real terminal and exercise more than ten tasks. Changed-line coverage is unconfigured. An 80% target with an LCOV report and Git base remains a separate proposal.

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

README documents both tables, refresh times and legacy ordering. The existing overview, architecture, component notes and rules still apply.

## Verification

The unit and integration suites passed. TestLiveStatus in cmd/aif/live_linux_test.go verified the same task moving from Open to Done across live refreshes and timestamps on both tables.
