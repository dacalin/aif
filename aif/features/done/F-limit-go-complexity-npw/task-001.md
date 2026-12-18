---
ID: F-limit-go-complexity-npw/T-001
Kind: task
Name: Refactor functions exceeding twelve and verify the global gate
Status: Done
Description: ""
Components: [cli, rules, workflow]
DependsOn: []
Tested: e1232485c6491a09d2f3da90f19142c682b5c9a306f0b50e60b799057d8c5d2b
Unit: passed
---

## Acceptance criteria
Resolve all 26 violations at 12 and pass the project checks without changing the scoring algorithm.

## Implementation
Set the project maximum to 12. Split CLI coordination, validation, reporting, storage, worktree merging, workflow transitions, template parsing and architecture checks into focused helpers. No changes to the scoring algorithm or file scope.

## Unit tests
Exercise boundary scores, filtering and validation errors alongside the existing suites.

Unit tests passed in internal/cli/query_test.go, internal/config/config_test.go and aif/rules/cyclomatic-complexity/main_test.go along with the configured unit suite. Changed-line coverage is unconfigured.
