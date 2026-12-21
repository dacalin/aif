---
ID: ADR-gate-implementation-on-resolved-planning-questions-tjh
Kind: adr
Name: Gate implementation on resolved planning questions
Status: Accepted
Description: ""
Components: [cli, workflow]
DependsOn: []
ApprovedAt: "2026-12-21T10:12:28Z"
Digest: deac40840ac9930f6c37c5554d7fac64e9197cba117ef9931de36dc811659916
Reference: 'User approved proposed planning gate for features and issues in conversation 2026-12-21: "okay implement this."'
Reviewer: Project owner
Work: F-gate-implementation-on-planning-decisions-5id
---

## Context
Local questions can remain unanswered when an approved plan starts.

## Alternatives
Rely on agent instructions alone, or ask humans to approve every routine technical choice.

## Decision
Use decision records for planning questions. Block the entire feature or issue until answers are recorded and the submitted plan is approved. Include answers in the plan digest. Allow routine implementation notes separately and keep architecture approvals in ADRs.

## Consequences
The CLI exposes planning and waiting statuses. New questions pause implementation and changed decisions require a renewed review. Existing projects migrate explicitly to 0.0.3.
