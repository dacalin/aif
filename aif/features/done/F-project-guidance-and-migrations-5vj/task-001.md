---
ID: F-project-guidance-and-migrations-5vj/T-001
Kind: task
Name: Implement and migrate the project guidance workflow
Status: Done
Description: ""
Components: [cli, rules, workflow]
DependsOn: []
CompletedAt: "2026-12-20T00:19:35.82428383Z"
Tested: 13d15f41cc0f649872cd0c00179dee35127753686383e570fcd1a46fed2355b6
Unit: passed
---

## Acceptance criteria
Implement all approved plan examples together so the self-hosted project can validate under the new version. Preserve legacy access and personalized skills.

## Implementation
Implemented summary and full context, versioned guides, plan and ADR gates, templates and agent instructions. Migrated six policies and three component documents. The owner explicitly approved the design in the planning discussion.

## Unit tests
Added tests in internal/documents/guide_test.go, internal/workflow/plan_test.go, internal/rules/context_test.go and migrations/embed_test.go. Changed-line coverage remains unconfigured.
Test scoped selection, header parsing, version paths, human evidence and stale approvals.
