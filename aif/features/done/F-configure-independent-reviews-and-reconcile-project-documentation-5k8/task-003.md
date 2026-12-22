---
ID: F-configure-independent-reviews-and-reconcile-project-documentation-5k8/T-003
Kind: task
Name: Ship documentation review, audit, templates and 0.0.7 migration
Status: Done
Description: ""
Components: [cli, workflow, rules]
DependsOn: [F-configure-independent-reviews-and-reconcile-project-documentation-5k8/T-002]
CompletedAt: "2026-12-22T21:17:24.959135713Z"
Tested: acb5a311d550f38c6a68ffcb9d95195cb8eeb7fecc34f0197c8308e5cf5c63ba
Unit: passed
---

## Acceptance criteria
Enable the fourth rule for new projects and document upgrades for both hosts.

## Implementation
Added the documentation-consistency rubric, audit skill, client instructions and 0.0.7 guide. TestAssignmentMigration verifies the embedded guide. CLI cases cover updates and archived history.

## Unit tests
Embedded guides, skills, rule defaults and template versions.

## Follow-up and prevention

<!-- For each correction record the request, root cause or uncertainty, prevention recommendation and outcome. -->
R-001. Corrected the README workflow table to reconcile documentation before delegation.
