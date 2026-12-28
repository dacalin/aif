---
ID: ADR-keep-activity-and-timing-history-local-and-independent-of-workflow-evidence-scf
Kind: adr
Name: Keep activity and timing history local and independent of workflow evidence
Status: Accepted
Description: ""
Components: [cli, rules, workflow]
DependsOn: []
ApprovedAt: "2026-12-28T09:44:37Z"
Digest: 15a0066b6e5a8de4528fb82d316cfb6cb9d027db5a653859657745cc5bf0626f
Reference: 'Chat approval of ADR and plan: aprobado'
Reviewer: Project owner
Work: F-track-live-activity-and-historical-timings-across-worktrees-iah
---

## Context

A passed unit suite leaves a task eligible to finish in Unit Testing. The workflow label alone cannot distinguish a running process, a waiting agent and an external review. Parallel checks already measure individual durations.

## Alternatives

Changing persisted workflow states would affect approval and finish gates. Committing timing events would churn reviewed records. A central service would require network access and deployment.

## Decision

Keep Markdown and its transitions authoritative. Store local timing events and current activity under the shared Git metadata directory, partitioned by checkout and work ID. Keep completed history readable after checkout removal. Use atomic publication, unique run identities and serialized updates for concurrent checks. Correlate start and end events, expire stale activity and report interrupted or incomplete observations separately. Separate command-observed work from agent-declared activity. Only the coordinating agent announces independent review.

Store timestamps, durations, outcome, IDs, rule names and bounded safe display labels. Exclude command output, source, prompts, credentials and review contents. Restrict local file access. No remote collection. Preserve existing status and check JSON contracts with additive fields.

## Consequences

Stats cover only locally observed runs in this clone, including retries. Timing failures must never block normal workflow or prove a review passed. Report missing history clearly. Document location, retention until local removal and recovery. Without usable Git metadata preserve workflow behavior and explain unavailable timings. No new service, network adapter or database.
