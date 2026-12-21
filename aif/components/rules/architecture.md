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

Uses the Go build cache. Review evidence belongs to work records. Honor timeouts and report failures. No database or message broker is required. See the [CLI reference](../../../README.md).

## Development conventions

- Use one runner per file.
- Preserve command, Go and review order.
- Parallelize only independent checks and keep display order deterministic.
- Verify missing evidence, diagnostic output and failure exit status.

## Accepted ADRs

[Package boundaries](../../adr/ADR-organize-go-packages-by-capability-and-isolate-domain-invariants-nld.md) and [versioned guidance](../../adr/ADR-versioned-project-guidance-and-human-plan-approval-r4h.md).

## Independent review

Three required global before_close skills consume independent review evidence for integration tests, unit tests and plan compliance. Custom skill checks retain individual verdicts.
