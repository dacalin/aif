---
name: workflow
description: >-
  Model work records, approvals, dependencies, test evidence, coverage and recoverable Markdown changes. Keep domain decisions independent of I/O.
---
# workflow

## Inbound adapters

The CLI supplies IDs, records, reviewer references and test outcomes. Document adapters read Markdown with YAML headers. Coverage reads LCOV and Git changes.

## Outbound adapters

Domain methods return state changes and errors. The storage adapter persists related records together. Templates generate project documents.

## Persistence and contracts

Planning questions block the parent until resolved. Submission binds human plan approval to the plan and all recorded resolutions. Reapproval restores the phase derived from the tasks.

Markdown is authoritative. Check previous hashes and recover interrupted edits from aif/.pending.json. Preserve unknown metadata. Changing approved scope requires renewed approval. See the [CLI reference](../../../README.md).

## Development conventions

- Keep transition tests independent of command execution and Git.
- Preserve existing status labels, identifiers and unknown header fields.
- Every new transition that rewrites related records should use the `documents` package's recoverable save.

## Accepted ADRs

[Package boundaries](../../adr/ADR-organize-go-packages-by-capability-and-isolate-domain-invariants-nld.md) and [versioned guidance](../../adr/ADR-versioned-project-guidance-and-human-plan-approval-r4h.md).

## Independent review

The review policy validates the ordered results, severity and affected tasks. Append-only Markdown review records accompany the parent through archival and reopening. The default budget is seven recorded rounds.
