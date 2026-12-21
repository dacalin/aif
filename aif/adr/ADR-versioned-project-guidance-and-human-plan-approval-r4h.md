---
ID: ADR-versioned-project-guidance-and-human-plan-approval-r4h
Kind: adr
Name: Versioned project guidance and human plan approval
Status: Accepted
Description: ""
Components: [cli, rules, workflow]
DependsOn: []
ApprovedAt: "2026-12-20T00:13:01Z"
Digest: 59f2addaacb4f35843816ca23224fe0b492cef0ed47b87f50719ca5d85752507
Reference: 'Conversation 2026-12-20: explicit acceptance of plan approval and ADR recording, context design and all three migration decisions'
Reviewer: Project owner
Work: F-project-guidance-and-migrations-5vj
---

## Context
The project owner approved collaborative planning, architecture traceability and progressive context in the 2026-12-20 discussion.

## Alternatives
Keeping policies in parallel rules.md files allows drift. Loading all documents on every invocation costs context. Instruction-only approval cannot detect changed plans.

## Decision
Require reviewed plans before implementation, keep architectural decisions in linked ADRs and use Markdown summaries or explicit full context. Every configured component needs architecture.md and every command or Go rule needs RULE.md. Skills retain their source. Embed MIGRATION.md per release and install aif-migrate. Track the project version separately from the configuration schema.

## Consequences
Existing projects need a reviewed migration. Context consumers expecting JSON must select --json. Human review still determines whether changes affect architecture.
