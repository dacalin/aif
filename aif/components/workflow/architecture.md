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

Markdown is authoritative. Check previous hashes and recover interrupted edits from aif/.pending.json. Preserve unknown metadata. Changing approved scope requires renewed approval. See the [CLI reference](../../../docs/guide.md).

## Development conventions

- Keep transition tests independent of command execution and Git.
- Preserve existing status labels, identifiers and unknown header fields.
- Every new transition that rewrites related records should use the `documents` package's recoverable save.

## Accepted ADRs

[Package boundaries](../../adr/ADR-organize-go-packages-by-capability-and-isolate-domain-invariants-nld.md) and [versioned guidance](../../adr/ADR-versioned-project-guidance-and-human-plan-approval-r4h.md).

## Independent review

The review policy validates the ordered results, severity and affected tasks. Append-only Markdown review records accompany the parent through archival and reopening. The default budget is seven recorded rounds.

A review policy supplies ordered results and advisory flags. The domain validates the entire report and only required checks affect its outcome. ADR replacement validates approval digests, reciprocal links and cycles while retaining original decision bodies and historical plans. See [review assignment](../../adr/ADR-assign-independent-checks-by-rule-and-require-documentation-review-laz.md) and [ADR history](../../adr/ADR-preserve-approved-adr-history-through-explicit-supersession-9nq.md).

Task Unit Testing remains eligible for finish only with current evidence. Display activity, observation expiry and elapsed time are external to this domain. No timing record can change any transition.
