---
ID: F-track-local-branches-and-pending-merges-across-worktrees-0vj/T-001
Kind: task
Name: Compare local branches and checkout state without merging
Status: Done
Description: ""
Components: [cli, rules]
DependsOn: []
CompletedAt: "2026-12-27T17:41:50.795600306Z"
Tested: 1328b3173977790ff36ed2c82363d26616d64117d8f2d28b69147a1e9ad64216
Unit: passed
---

## Acceptance criteria
Track local branches, detached worktrees and safe integration evidence.

## Implementation
Compared commit pairs with rev-list and merge-tree. Inspected local heads and changed AIF parents. TestIntegrationStates and TestReviewedProgress cover status precedence and review evidence.

## Unit tests
Conflicts, equivalent patches, merged, unknown and dirty branches, cleanup eligibility.

## Follow-up and prevention
Review 1. Explicitly include untracked files and submodule changes regardless of display settings. TestDoneRequiresReviewAndIntegration rejects missing evidence independently.

<!-- For each correction record the request, root cause or uncertainty, prevention recommendation and outcome. -->
