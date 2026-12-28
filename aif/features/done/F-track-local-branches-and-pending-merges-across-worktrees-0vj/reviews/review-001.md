---
ID: F-track-local-branches-and-pending-merges-across-worktrees-0vj/R-001
Kind: review
Name: Independent review 1
Status: Rejected
Description: ""
Components: []
DependsOn: []
ReviewedAt: "2026-12-27T17:41:34.647174678Z"
Reviewer: branch_review_1
Snapshot: 001799b33ba323f1c192681b80ac4021bc7b40f9decd9f18ceaeb725f215914a
---

## Independent review

### integration-test-quality · pass

Configured go test ./cmd/aif passed in 22.876s. cmd/aif/branches_test.go TestBranchInventory and TestMergePreview exercise real detached, linked and unchecked heads, filters, dirty files, missing base, conflicts, squash and unchanged checkout. cmd/aif/live_linux_test.go TestFetchBaseDashboard uses a bounded PTY and bare remote and checks the fetched ref and commit.

### unit-test-quality · fail

Configured unit suite passed. internal/cli/branches_test.go TestFetchInterval checks failure, retry timing and warning clearance. internal/output/branches_test.go TestBranchTable checks task visibility and color on two screen sizes. internal/worktree/branches_test.go TestIntegrationStates checks precedence, but TestReviewedProgress does not isolate the evidence requirements.

#### Minor · F-track-local-branches-and-pending-merges-across-worktrees-0vj/T-001 · internal/worktree/branches_test.go:33

TestReviewedProgress still passes if observe treats every Done parent as reviewed. Its only negative case changes the workflow status.

- Risk — Branches without accepted review or successful integration could be presented as ready without a failing test.
- Correction — Add independent Done cases with rejected or absent review, failed integration and missing fingerprint, using fresh progress for each.
- Verification — Each case must reject Ready, and removing either evidence check must fail a test.

### plan-compliance · fail

ADR 231 is implemented through internal/git/branches.go and internal/worktree/branches.go with cached ancestry, preview and conservative equivalence. TestBranchInventory checks local scope, filters and current mode. internal/output/branches.go and TestBranchTable cover timestamped compact rows and task visibility. TestFetchInterval and TestFetchBaseDashboard cover opt-in asynchronous fetch. TestBranchGuide verifies the embedded migration. Cleanup safety has one reproducible gap.

#### Major · F-track-local-branches-and-pending-merges-across-worktrees-0vj/T-001 · internal/worktree/aggregate.go:98

The dirtiness probe honors status.showUntrackedFiles=no. In this checkout the same porcelain command with that setting returned zero bytes for untracked cmd/aif/branches_test.go, versus 28 bytes with --untracked-files=normal.

- Risk — An integrated linked checkout containing untracked work can be labeled Clean and Cleanup needed.
- Correction — Explicitly request --untracked-files=normal in the status probe so display preferences cannot hide local work from cleanup classification.
- Verification — Extend TestBranchInventory to set status.showUntrackedFiles=no before creating linked/loose and verify --cleanup excludes linked and --merged reports Dirty.

### documentation-consistency · pass

aif/overview.md, aif/architecture.md and aif/components/cli/architecture.md expose ADR 231 and link to docs/guide.md from project, feature and CLI context. The guide and CLI help describe filters, fetch and current mode. migrations/v0.0.8/MIGRATION.md, templates/config.yaml and migrations/embed.go agree with TestBranchGuide and TestReviewerMigration. The repository marker remains at 0.0.7 pending release as recorded in T-003.

