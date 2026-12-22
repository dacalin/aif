---
ID: F-keep-parent-progress-visible-after-task-completion-ysm
Kind: feature
Name: Keep parent progress visible after task completion
Status: Done
Description: ""
Components: [cli]
DependsOn: []
Evidence-integration-test-quality: F-keep-parent-progress-visible-after-task-completion-ysm/R-002 integration-test-quality (pass)
Evidence-plan-compliance: F-keep-parent-progress-visible-after-task-completion-ysm/R-002 plan-compliance (pass)
Evidence-unit-test-quality: F-keep-parent-progress-visible-after-task-completion-ysm/R-002 unit-test-quality (pass)
Integration: passed
PlanApprovedAt: "2026-12-22T10:36:03Z"
PlanDigest: e99fbfbea9879e6b892398c64b9d0073b2b4aa9d23bf9b7af18e8426f7f83d33
PlanReference: 'Conversation 2026-12-22 approving the live parent view: "I like hte proposal. go for it."'
PlanReviewer: Project owner
Reopened: Correct pending round after inconclusive reports and retain parent identity on compact screens
Review-integration-test-quality: pass:a406a7871a28300c306862b44d23d120d969444b7fe9c1ad2a0bf4404937a4d6:753b81958d8d2811e38d25b01c6378f8e6fe9e65db2a7594a55d4683e5cbb294
Review-plan-compliance: pass:a406a7871a28300c306862b44d23d120d969444b7fe9c1ad2a0bf4404937a4d6:70d373ff50b8eb96990bd76c50db4db302741afd685cec823ccd9e3ee4ac60de
Review-unit-test-quality: pass:a406a7871a28300c306862b44d23d120d969444b7fe9c1ad2a0bf4404937a4d6:b60577724f9f03039e80ba9459e333a599b3e29d948f567f2d48eaba833ea0f9
ReviewCycle: "2026-12-22T10:41:31.120592446Z"
ReviewHistory: 7b52e665dbc881bc77810f21c947c9c3f2c051ce32a69bd45548cb92700eec50
ReviewOutcome: Accepted
ReviewRound: 2
ReviewScope: 21f840bada20444c701e0b024b97904a7b4d0264b3e48f9aabec3a34bc611f3c
Tested: a406a7871a28300c306862b44d23d120d969444b7fe9c1ad2a0bf4404937a4d6
---

## Goal
Keep all open features and issues visible on the interactive dashboard from planning through implementation, integration and review until closure.

## Acceptance criteria
Show a Features & issues section above the task tables until closure. Show ID, progress and current phase or next action. Distinguish integration readiness, work in progress, failed tests, pending review, requested changes, and a passed review. Do not duplicate notices or inflate task counts. Preserve red alerts, yellow failures, filtering, recent completions and JSON.

## Design
Render existing records on each five-second refresh. Pending Review covers waiting and active review because delegation is external. Prioritize visible parent activity on compact screens. Exercise multiple parents, stale or absent evidence, narrow screens, reopening and closure in unit tests. Verify the transition from the last open task in a live terminal test.

## Architecture impact

None: Presentation only, using existing workflow evidence. No changes to storage, workflow transitions or external contracts.

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated README and CLI component documentation for the parent table and temporary integration marker. Overview, architectural boundaries and rules are unchanged. Unit tests, six task checks and the CLI suite including TestLiveStatus passed.
