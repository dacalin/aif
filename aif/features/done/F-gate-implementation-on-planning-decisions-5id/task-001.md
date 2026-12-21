---
ID: F-gate-implementation-on-planning-decisions-5id/T-001
Kind: task
Name: Implement planning gates and versioned CLI workflow
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
CompletedAt: "2026-12-21T10:17:11.425085544Z"
Tested: 2da44fc925415b777e2986fa1b77281aab6186c31a9243003d8f3b65616d8487
Unit: passed
---

## Acceptance criteria
Block pending questions and stale approvals, retain existing workflows until migration, and surface pending actions.

## Implementation
Extend Go workflow decisions, CLI commands, dashboard, templates and skills.

## Unit tests
Test pending, invalid, resolved, edited and superseded questions and status transitions.
