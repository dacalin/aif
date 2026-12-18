---
ID: ADR-organize-go-packages-by-capability-and-isolate-domain-invariants-nld
Kind: adr
Name: Organize Go packages by capability and isolate domain invariants
Status: Accepted
Description: ""
Components: []
DependsOn: []
ApprovedAt: "2026-12-18T09:43:40Z"
Digest: 3275e4758f7b40de4b3a83d53e2b6d973453d374cfb8c1d949d55fe1b599bdc0
Reference: 'Conversation: explicit acceptance of the proposed modular Go architecture'
Reviewer: Project owner
Work: F-modular-cli-zg5
---

## Context

The maintainer explicitly accepted the modular Go design in this session. Workflow constraints need to be testable independently of the shell.

## Alternatives

Keeping state in package variables couples operations across checkouts. A full hierarchy of DDD layers per package adds overhead for small adapters.

## Decision

Group by capability. Model workflow transitions, dependency state, approvals and evidence explicitly. Keep Git, Markdown, templates, runners and output separate. Scope mutable state to a single invocation.

## Consequences

The CLI coordinates these packages. No orchestration service, database or extra runtime is required.
