---
SupersededBy: ADR-assign-independent-checks-by-rule-and-require-documentation-review-laz
ID: ADR-require-independent-review-rounds-before-closure-8ry
Kind: adr
Name: Require independent review rounds before closure
Status: Superseded
Description: ""
Components: [cli, workflow, rules]
DependsOn: []
ApprovedAt: "2026-12-21T11:19:52Z"
Digest: 86495b0f934e96c87b001d0d84cd43b68f0c7910811241ba6d7926348ae01c0b
Reference: 'User confirmed proposed reviewer on 2026-12-21: "Si, solo uno. ... 7 loops permitidos. ... opcion A"'
Reviewer: Project owner
Work: F-independent-reviewer-for-test-quality-and-plan-compliance-hy1
---

## Context
Passing suites alone cannot assess brittle assertions, missing edge cases or plan compliance.

## Alternatives
Self-review shares implementation assumptions. Parallel reviewers would split the evidence across several agents.

## Decision
Require a single independent read-only subagent per round to review integration tests, unit tests and the approved plan in order. Store the report and bind the three required skill checks to current work before closure. Default to seven rounds, then escalate to a human.

## Consequences
The host delegates and returns findings to the implementer. The CLI validates evidence and freshness but cannot authenticate the agent. Projects migrate to 0.0.4.
