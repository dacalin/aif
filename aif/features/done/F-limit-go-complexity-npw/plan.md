---
ID: F-limit-go-complexity-npw
Kind: feature
Name: Limit Go complexity
Status: Done
Description: ""
Components: [cli, rules, workflow]
DependsOn: []
Integration: passed
Tested: f27fd851ab6e196961d97a2e5d21a11ae52305c660e1af9a0a334b28570f8ae0
---

## Goal
Reduce all production Go functions to cyclomatic complexity 12 or lower.

## Acceptance criteria
The configured check accepts 12 and rejects 13. Verify both through the CLI in a temporary project. Existing workflow and failure behavior must remain intact.

## Design
Extract focused helpers within existing packages. Keep scoring, exclusions and required events intact. Use one task because completion checks scan the entire repository.

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated aif/rules.md with the configured limit and fallback. The overview, architecture, component notes and README still describe the same package responsibilities and commands.

## Integration tests

The configured integration suite passed. TestComplexityLimit in cmd/aif/cli_test.go verified scores of 12 and 13 and a YAML threshold change in a temporary project.
