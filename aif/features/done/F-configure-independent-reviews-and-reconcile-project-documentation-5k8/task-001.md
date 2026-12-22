---
ID: F-configure-independent-reviews-and-reconcile-project-documentation-5k8/T-001
Kind: task
Name: Preserve approved decision history and validate supersession
Status: Done
Description: ""
Components: [cli, workflow, rules]
DependsOn: []
CompletedAt: "2026-12-22T21:17:04.051576668Z"
Tested: c380084f54ae3d44880bf861eaf1db42f926e997451fd81ea964ee151edfdc74
Unit: passed
---

## Acceptance criteria
Replace approved decisions atomically, retaining context and historical plan validity.

## Implementation
Added transactional ADR links, validation and historical context. TestSupersession and TestBrokenADRLinks passed.

## Unit tests
Approved chains, invalid targets, cycles, stale approvals and reciprocal links.

## Follow-up and prevention

<!-- For each correction record the request, root cause or uncertainty, prevention recommendation and outcome. -->
R-001. Validate missing ADR action before indexing arguments. TestADRUsage covers plain and JSON errors.
