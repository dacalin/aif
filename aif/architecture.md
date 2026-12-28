---
name: architecture
description: The CLI coordinates pure workflow decisions, recoverable Markdown storage, Git worktrees and local command, Go and review checks. Keep context and state invocation-local.
---
# Architecture

The CLI owns one invocation's options, configuration, work records and report. Domain code handles workflow and approval policies without launching processes, reading files or consulting a model. The design is recorded in [ADR](adr/ADR-organize-go-packages-by-capability-and-isolate-domain-invariants-nld.md).

## Documents and transitions

Markdown remains authoritative. The YAML header has typed kinds and statuses. Unknown keys and the existing evidence representation survive a write. The feature plan or issue investigation, its tasks, and any issue solution share a lifecycle.

Reopening a task invalidates its dependent tasks. Local list and context queries read bounded headers, except for ADR bodies used to verify approval. Cross-worktree queries compare complete records to detect divergent edits.

The `documents` package stages related writes in `aif/.pending.json`. It validates previous file hashes and atomically replaces individual files before an optional archive move. This enables recovery after interruption. It does not provide isolation between independent clones. A checkout lock serializes CLI writers. See the [recovery instructions](../docs/guide.md#recover-an-interrupted-update).

## Test evidence

The [coverage package](../internal/coverage/) compares a fresh LCOV report with changed lines since the Git merge base. With coverage configured, the CLI records unit success only after the threshold passes. Integration reruns the unit coverage check before the integration suite. Reopening or retesting clears the corresponding coverage summary.

## Rule execution

Selection uses explicit scope, component paths and configured events. A command, Go or skill runner returns typed findings.

Independent checks of a single type may run concurrently. Command and Go groups finish before review evidence is evaluated. Reports retain the old string list and add structured results.

The Go toolchain owns build invalidation. An invocation shares one fingerprint across skill checks in the same group. The workflow rechecks source after running completion checks.

## Worktree view

[Local Git integration status](adr/ADR-separate-local-git-integration-status-from-workflow-completion-231.md) is independent of task completion. The worktree inventory joins local heads to checkouts and caches comparisons by commit pair within one invocation. Git previews divergent histories with merge-tree, which can create Git objects without modifying the index or files. Interactive status --fetch optionally updates the selected remote-tracking base asynchronously at startup and every five minutes.

Git provides committed records through one tree listing and a batch of blob reads for each distinct base. The dashboard reuses these records per query, resolves local edits by ID and shows competing versions explicitly. Status queries tolerate missing bases and show unknown ancestry. Event checks stop if the configured comparison cannot be computed in a Git repository.

## Live status

[Local activity and timing history](adr/ADR-keep-activity-and-timing-history-local-and-independent-of-workflow-evidence-scf.md) is independent of Markdown and evidence. The CLI observes workflow commands, the rules engine emits concurrent callbacks and the worktree adapter atomically stores per-checkout, per-ID histories in the Git common directory. Agent declarations are explicit and expire. The output package computes wall time separately from parallel rule durations. See [activity contracts](../docs/guide.md#activity-and-timing-history).

Interactive status owns a foreground timer for the lifetime of the command. The CLI reloads configuration, records and worktree comparisons on each tick. Reads run sequentially without taking the workflow writer lock. A failed refresh leaves the previous snapshot visible with its timestamp and a warning.

Workflow and worktree code identify the reasons for attention. The output package orders and styles rows for the current terminal size. List, JSON and redirected status queries still produce a single snapshot.

## Project guidance and migrations

The [CLI](components/cli/architecture.md) composes Markdown or JSON from the [workflow records](components/workflow/architecture.md) and [configured rule bindings](components/rules/architecture.md). Default context reads rule summaries. Explicit detail requests load the complete documents. The CLI embeds migration guides and leaves project edits to a reviewed migration.

Human plan approval covers the plan or investigation and issue solution. Completing the documentation checklist does not alter approved scope. See [ADR-versioned-project-guidance-and-human-plan-approval-r4h](adr/ADR-versioned-project-guidance-and-human-plan-approval-r4h.md).

## Planning decisions

The workflow checks recorded answers and the submitted plan before implementation. Question changes invalidate plan approval. Routine notes stay outside the approval digest. Decision and parent edits share a recoverable save. See [ADR-gate-implementation-on-resolved-planning-questions-tjh](adr/ADR-gate-implementation-on-resolved-planning-questions-tjh.md).

## Independent review

The host delegates one read-only subagent per round after integration. The CLI uses the closure scope for selection and binds the report to the ordered checks, guidance, integration evidence, work records and previous history. Reports and parent updates share the recoverable document transaction. See [review assignment](adr/ADR-assign-independent-checks-by-rule-and-require-documentation-review-laz.md).

## ADR supersession

The CLI records both sides of an approved replacement together. Default context lists current approved ADRs. Explicit lookups preserve historical decisions and their original approvals. See [decision history](adr/ADR-preserve-approved-adr-history-through-explicit-supersession-9nq.md).
