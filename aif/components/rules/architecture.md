---
name: rules
description: >-
  Select configured checks, execute commands and Go rules, then verify recorded skill evidence in deterministic order.
---
# rules

## Inbound adapters

Reads versioned YAML configuration, scope, paths and events. Check input is JSON on stdin with version, event, id, components and paths.

## Outbound adapters

Launches configured argv and builds local Go rules. Collects stdout, stderr, exit codes and structured findings. Review checks inspect evidence without launching a model.

## Persistence and contracts

Uses the Go build cache. Review evidence belongs to work records. Honor timeouts and report failures. No database or message broker is required. See the [CLI reference](../../../docs/guide.md).

## Development conventions

- Use one runner per file.
- Preserve command, Go and review order.
- Parallelize only independent checks and keep display order deterministic.
- Verify missing evidence, diagnostic output and failure exit status.

## Accepted ADRs

[Package boundaries](../../adr/ADR-organize-go-packages-by-capability-and-isolate-domain-invariants-nld.md) and [versioned guidance](../../adr/ADR-versioned-project-guidance-and-human-plan-approval-r4h.md).

## Independent review

Four required global before_close skills review integration tests, unit tests, plan compliance and documentation consistency. Custom independent rules join the same report when selected. Ordinary skills default to implementer. Only skills accept reviewer and independent skills must specify before_close alone.

Selection deduplicates global and component bindings. The CLI orders the defaults first, then selected custom skills. See [review assignment](../../adr/ADR-assign-independent-checks-by-rule-and-require-documentation-review-laz.md) and [ADR history](../../adr/ADR-preserve-approved-adr-history-through-explicit-supersession-9nq.md).

Workflow check batches expose concurrent start and result callbacks to the CLI. Preview runs emit none. Rule times include skill evidence checks. The CLI records separate batch wall time and tracks explicit agent review activity independently.
