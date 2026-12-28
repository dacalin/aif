---
ID: F-track-local-branches-and-pending-merges-across-worktrees-0vj
Kind: feature
Name: Track local branches and pending merges across worktrees
Status: Done
Description: ""
Components: [cli, rules]
DependsOn: []
Evidence-documentation-consistency: F-track-local-branches-and-pending-merges-across-worktrees-0vj/R-002 documentation-consistency (pass)
Evidence-integration-test-quality: F-track-local-branches-and-pending-merges-across-worktrees-0vj/R-002 integration-test-quality (pass)
Evidence-plan-compliance: F-track-local-branches-and-pending-merges-across-worktrees-0vj/R-002 plan-compliance (pass)
Evidence-unit-test-quality: F-track-local-branches-and-pending-merges-across-worktrees-0vj/R-002 unit-test-quality (pass)
Integration: passed
PlanApprovedAt: "2026-12-27T17:33:16Z"
PlanDigest: 5942609482ef8c49fd3d24be3741cbeacb9ef93a88a8bd7f7427a3896a2dca09
PlanReference: Project owner replied "approbado" to the branch dashboard plan and ADR 231 with opt-in aif status --fetch.
PlanReviewer: Project owner
Reopened: 'Review 1: detect untracked files despite Git preferences and isolate readiness evidence cases'
Review-documentation-consistency: pass:324bbea4c2f96fed7c311187b19b7b09949cd43b1422c404ba7e24622242210c:bf5ea104363706c9cf3486b33ae0bbc5de171605b818a13cd92316c69b1279c6
Review-integration-test-quality: pass:324bbea4c2f96fed7c311187b19b7b09949cd43b1422c404ba7e24622242210c:753b81958d8d2811e38d25b01c6378f8e6fe9e65db2a7594a55d4683e5cbb294
Review-plan-compliance: pass:324bbea4c2f96fed7c311187b19b7b09949cd43b1422c404ba7e24622242210c:70d373ff50b8eb96990bd76c50db4db302741afd685cec823ccd9e3ee4ac60de
Review-unit-test-quality: pass:324bbea4c2f96fed7c311187b19b7b09949cd43b1422c404ba7e24622242210c:b60577724f9f03039e80ba9459e333a599b3e29d948f567f2d48eaba833ea0f9
ReviewCycle: "2026-12-27T17:42:16.876752554Z"
ReviewHistory: cca0d40229548e137b729c1cf86d006c22ed7f985ffccecb361fe24cbe0e9a88
ReviewOutcome: Accepted
ReviewRound: 2
ReviewScope: be0d2993a9abfb19b098d272c8eea791e13828d3ae1fa16b4e76c49375cc5030
Tested: 324bbea4c2f96fed7c311187b19b7b09949cd43b1422c404ba7e24622242210c
---

## Goal

See local branches and worktrees awaiting integration even after tasks finish, without changing work item statuses.

## Acceptance criteria

- Show a timestamped Branches & worktrees table and pending count above features in live status. Include local branches without a checkout and detached worktrees. Exclude remote-only branches. Show branch, ahead, behind, local changes and worktree path. Preserve task visibility, compact screens and NO_COLOR.
- Distinguish ready, pending, active, divergent, conflicts, uncommitted changes, unknown, possible merge, merged and cleanup candidates. Never infer cleanup from squash heuristics. Hide clean merged entries by default except cleanup candidates.
- Provide aif branches with --pending, --merged, --cleanup and --json. Keep status --current local and existing list behavior.
- Support optional five-minute fetch on the live dashboard, off by default. Keep other commands offline. Show a warning on failure.
- Update reference, agent context, migration instructions and tests. No automatic cleanup, remote branch inventory or publication.

## Design

Reuse local worktree discovery and configured base. Compare immutable commit pairs and cache expensive probes per session. Keep classification in worktree, Git operations in git and rendering in output. Validate with unit cases for classification, scheduling and terminal limits, and isolated Git integration cases for merged, orphaned checkout, dirty, diverged, conflicts, squash, unknown ancestry and local remote fetch. No coverage minimum is configured. A separate 80% new-line policy could be considered later.

## Architecture impact

ADR-separate-local-git-integration-status-from-workflow-completion-231

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated overview, architecture, CLI adapters, README screenshot, guide and embedded 0.0.8 migration. Existing workflow rules remain unchanged. Passed cmd/aif/branches_test.go and TestFetchBaseDashboard in cmd/aif/live_linux_test.go as part of the integration suite.
