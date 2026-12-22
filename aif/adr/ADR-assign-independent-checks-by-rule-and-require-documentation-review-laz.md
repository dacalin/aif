---
Supersedes: [ADR-require-independent-review-rounds-before-closure-8ry]
ID: ADR-assign-independent-checks-by-rule-and-require-documentation-review-laz
Kind: adr
Name: Assign independent checks by rule and require documentation review
Status: Accepted
Description: ""
Components: [cli, workflow, rules]
DependsOn: []
ApprovedAt: "2026-12-22T21:09:17Z"
Digest: 3c0a8b7321f4ad6c287d0eb16aafca47f7a83352ea8c390d23ed0d711c458224
Reference: Project owner replied "go ahead" to approval of both ADRs and the v0.0.7 implementation plan in this conversation
Reviewer: Project owner
Work: F-configure-independent-reviews-and-reconcile-project-documentation-5k8
---

## Context
The three fixed reviewer results cannot represent scoped project checks or verify the accuracy of the documentation a fresh agent sees.

## Alternatives
An ordinary skill permits self-review. A separate reviewer for each check multiplies delegation and loses a shared snapshot.

## Decision
Replace ADR-require-independent-review-rounds-before-closure-8ry for 0.0.7. Require four global independent before_close skills in order (integration tests, unit tests, plan, documentation consistency). Include applicable custom independent skills once in stable order. Require one fresh read-only subagent per round, one complete snapshot-bound report and the existing seven-round default. Advisory results must be reported but cannot block. Reject invalid assignments and ordinary verdicts for independent skills. Omitted ordinary skill assignments mean implementer. Preserve the previous three checks on 0.0.4 through 0.0.6.

## Consequences
The host delegates after integration. The implementer reconciles documentation first. The review blocks on affected inconsistencies and reports unrelated debt as suggestions. Migration updates bindings, rubrics and client instructions. The CLI cannot authenticate a subagent.
