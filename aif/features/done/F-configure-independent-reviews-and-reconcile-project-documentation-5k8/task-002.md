---
ID: F-configure-independent-reviews-and-reconcile-project-documentation-5k8/T-002
Kind: task
Name: Resolve reviewer assignments and bind reports to scope and documentation
Status: Done
Description: ""
Components: [cli, workflow, rules]
DependsOn: [F-configure-independent-reviews-and-reconcile-project-documentation-5k8/T-001]
CompletedAt: "2026-12-22T21:17:24.657774506Z"
Tested: 11bc84e6d4193e10a7c9e883f233e8badae340a8c11d9ef0a0d624d9673e1e93
Unit: passed
---

## Acceptance criteria
Use one ordered independent report, scoped bindings and freshness checks.

## Implementation
Shared closure selection, validated assignment and scoped report evaluation. TestReviewerAssignments, TestScopedReviewPolicy and TestLegacyReviewAssignments cover the contract.

## Unit tests
Invalid configurations, advisory results, legacy selection and stale inputs.

## Follow-up and prevention

<!-- For each correction record the request, root cause or uncertainty, prevention recommendation and outcome. -->
R-001. Recheck work records and review freshness after external commands. TestClosureRechecksDocumentation reproduced the original bug and passes after the fix.
