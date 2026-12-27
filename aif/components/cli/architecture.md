---
name: cli
description: >-
  Coordinate shell commands, terminal views, Git worktrees, project setup and agent handoffs. Preserve command syntax and machine-readable contracts.
---
# cli

## Inbound adapters

The aif executable accepts arguments, project paths, flags, signals and Git checkout state. Status reads terminal dimensions.

## Outbound adapters

Writes Markdown, tables or JSON to stdout and errors to stderr. Returns nonzero on failure. Invokes Git, Go and configured suites. Status refreshes every five seconds.

## Persistence and contracts

Decision and plan commands expose open questions, capture answers with references and submit plans. The live dashboard keeps open features and issues visible until closure. Integration writes the parent ID to a temporary `aif/.lock/integration` marker for the duration of checks and tests. The dashboard reads this marker in the corresponding checkout to distinguish active integration from an incomplete result.

Uses a checkout lock for workflow writers, the skills manifest for safe updates and Git metadata for worktree handoffs. Keep stdout machine-readable in JSON mode. See the [CLI reference](../../../docs/guide.md).

## Development conventions

- Keep the entry point small.
- Preserve existing command syntax and machine-readable fields.
- Exercise new behavior using temporary consumer repositories.
- Retain the origin of worktree conflicts and never merge or remove checkouts implicitly.

## Accepted ADRs

[Package boundaries](../../adr/ADR-organize-go-packages-by-capability-and-isolate-domain-invariants-nld.md) and [versioned guidance](../../adr/ADR-versioned-project-guidance-and-human-plan-approval-r4h.md).

## Independent review

The review command emits a preparation token and accepts a single JSON report through stdin or a file. The host supplies the delegated reviewer and returns its findings to the implementing agent.

The CLI exposes effective skill assignments in context and check listings. It fingerprints guidance and ADRs separately from integration so stale reviews cannot close work. The adr supersede command writes reciprocal links atomically through the recoverable document store. See [review assignment](../../adr/ADR-assign-independent-checks-by-rule-and-require-documentation-review-laz.md) and [ADR history](../../adr/ADR-preserve-approved-adr-history-through-explicit-supersession-9nq.md).
