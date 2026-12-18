# Architecture

The CLI owns one invocation's options, configuration, work records and report. Domain code handles workflow and approval policies without launching processes, reading files or consulting a model. The design is recorded in [ADR](adr/ADR-organize-go-packages-by-capability-and-isolate-domain-invariants-nld.md).

## Documents and transitions

Markdown remains authoritative. The YAML header has typed kinds and statuses. Unknown keys and the existing evidence representation survive a write. The feature plan or issue investigation, its tasks, and any issue solution share a lifecycle.

Reopening a task invalidates its dependent tasks. Local list and context queries read bounded headers, except for ADR bodies used to verify approval. Cross-worktree queries compare complete records to detect divergent edits.

The `documents` package stages related writes in `aif/.pending.json`. It validates previous file hashes and atomically replaces individual files before an optional archive move. This enables recovery after interruption. It does not provide isolation between independent clones. A checkout lock serializes CLI writers. See the [recovery instructions](../README.md#recover-an-interrupted-update).

## Test evidence

The [coverage package](../internal/coverage/) compares a fresh LCOV report with changed lines since the Git merge base. With coverage configured, the CLI records unit success only after the threshold passes. Integration reruns the unit coverage check before the integration suite. Reopening or retesting clears the corresponding coverage summary.

## Rule execution

Selection uses explicit scope, component paths and configured events. A command, Go or skill runner returns typed findings.

Independent checks of a single type may run concurrently. Command and Go groups finish before review evidence is evaluated. Reports retain the old string list and add structured results.

The Go toolchain owns build invalidation. An invocation shares one fingerprint across skill checks in the same group. The workflow rechecks source after running completion checks.

## Worktree view

Git provides committed records through one tree listing and a batch of blob reads for each distinct base. The dashboard reuses these records per query, resolves local edits by ID and shows competing versions explicitly. Status queries tolerate missing bases and show unknown ancestry. Event checks stop if the configured comparison cannot be computed in a Git repository.

## Live status

Interactive status owns a foreground timer for the lifetime of the command. The CLI reloads configuration, records and worktree comparisons on each tick. Reads run sequentially without taking the workflow writer lock. A failed refresh leaves the previous snapshot visible with its timestamp and a warning.

Workflow and worktree code identify the reasons for attention. The output package orders and styles rows for the current terminal size. List, JSON and redirected status queries still produce a single snapshot.
