---
ID: ADR-preserve-approved-adr-history-through-explicit-supersession-9nq
Kind: adr
Name: Preserve approved ADR history through explicit supersession
Status: Accepted
Description: ""
Components: [cli, workflow, rules]
DependsOn: []
ApprovedAt: "2026-12-22T21:09:17Z"
Digest: 484ce45962b73dc8ce7f48adac18fbe0830d59b080dcd06447ecfbc1e9fa73e8
Reference: Project owner replied "go ahead" to approval of both ADRs and the v0.0.7 implementation plan in this conversation
Reviewer: Project owner
Work: F-configure-independent-reviews-and-reconcile-project-documentation-5k8
---

## Context
Obsolete decisions may continue to guide agents. Historical approval evidence and completed work must remain usable.

## Alternatives
Deleting or rewriting decisions loses provenance. Guessing by date can hide an unrelated decision.

## Decision
Use aif adr supersede OLD --by NEW with distinct, human-approved accepted ADRs. Preserve bodies and approvals, mark the old ADR Superseded, record SupersededBy and reciprocal Supersedes links, and save both together through the recoverable document transaction. Validate references, reciprocity and cycles. Keep superseded records accessible by ID, excluding them from active summaries. Preserve historical plan checks.

## Consequences
No automatic inference. New approvals remain a human decision. Explicitly supersede the fixed three-rule ADR with the approved replacement for this feature.
