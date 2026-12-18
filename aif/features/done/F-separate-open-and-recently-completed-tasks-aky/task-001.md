---
ID: F-separate-open-and-recently-completed-tasks-aky/T-001
Kind: task
Name: Record task completion times
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
CompletedAt: "2026-12-18T15:53:57.271880677Z"
Tested: 2b00acab80731a000ee652d54c6ee10fe91dd4b56833afa80b45be4195d48095
Unit: passed
---

## Acceptance criteria
Persist time on successful finish and clear it for all reopened tasks.

## Implementation
The CLI supplies the clock. Finish stores UTC CompletedAt in metadata and reopen clears it for dependents too. Tested in transition_test.go and store_test.go.

## Unit tests
Check rejection, success, reopen and metadata round trip.
