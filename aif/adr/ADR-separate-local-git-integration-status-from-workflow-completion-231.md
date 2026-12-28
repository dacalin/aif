---
ID: ADR-separate-local-git-integration-status-from-workflow-completion-231
Kind: adr
Name: Separate local Git integration status from workflow completion
Status: Accepted
Description: ""
Components: [cli, rules]
DependsOn: []
ApprovedAt: "2026-12-27T17:33:16Z"
Digest: d20481295be9e7425007d8665d07c418cc7ca1577f3a0b380d6cc5ae21e6c1e8
Reference: Project owner replied "approbado" to the branch dashboard plan and ADR 231 with opt-in aif status --fetch.
Reviewer: Project owner
Work: F-track-local-branches-and-pending-merges-across-worktrees-0vj
---

## Context

A Done work item can still have unmerged commits. Worktrees can disappear while local branches remain. A remote-tracking base can go stale.

## Alternatives

Persisting merge state on work records makes reviews stale. Listing remote branches exceeds the requested local scope. An unconditional fetch adds network access to previously local commands.

## Decision

Derive integration state at read time from all local branches and worktrees against the configured base. Keep workflow completion independent. Use Git ancestry and ahead/behind counts, and preview divergent commits with git merge-tree without touching the index or working files. Report possible patch equivalence conservatively. Never merge, delete branches or remove worktrees.

Only interactive status may opt into periodic fetch of the base remote. Default off. Keep terminal refresh independent of network latency. Show fetch failures and retain local data. Remote tracking refs serve as comparison points, never rows.

## Consequences

Git may write merge objects and update the remote-tracking reference during an opted-in fetch. No background service, credentials prompts or dependency on a hosting provider. Failures must not imply a clean merge.
