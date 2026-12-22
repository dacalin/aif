---
ID: F-track-follow-up-corrections-and-recommend-prevention-zln
Kind: feature
Name: Track follow-up corrections and recommend prevention
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
Evidence-integration-test-quality: F-track-follow-up-corrections-and-recommend-prevention-zln/R-002 integration-test-quality (pass)
Evidence-plan-compliance: F-track-follow-up-corrections-and-recommend-prevention-zln/R-002 plan-compliance (pass)
Evidence-unit-test-quality: F-track-follow-up-corrections-and-recommend-prevention-zln/R-002 unit-test-quality (pass)
Integration: passed
PlanApprovedAt: "2026-12-22T11:10:12Z"
PlanDigest: b6b4a9c9d8270314df2b8f15cafd9be6eb983cf22fef65dea5da65ab3038e679
PlanReference: 'Conversation approving automatic tracking, reopening and prevention recommendations: "okay, lets omit then all regarding learning.md. I think all the others things will do an improvement."'
PlanReviewer: Project owner
Reopened: 'R-001: isolate the prevention-specific approval requirement in the scaffold test'
Review-integration-test-quality: pass:bf8f683ced37f85980c2b242eac67618c1e7665afd0430da5f7b552efdc2293c:753b81958d8d2811e38d25b01c6378f8e6fe9e65db2a7594a55d4683e5cbb294
Review-plan-compliance: pass:bf8f683ced37f85980c2b242eac67618c1e7665afd0430da5f7b552efdc2293c:70d373ff50b8eb96990bd76c50db4db302741afd685cec823ccd9e3ee4ac60de
Review-unit-test-quality: pass:bf8f683ced37f85980c2b242eac67618c1e7665afd0430da5f7b552efdc2293c:b60577724f9f03039e80ba9459e333a599b3e29d948f567f2d48eaba833ea0f9
ReviewCycle: "2026-12-22T11:13:54.221287689Z"
ReviewHistory: ce93cba893680e7278038af038142c41a77aa86f05d6dc0657b4050ee1ad3430
ReviewOutcome: Accepted
ReviewRound: 2
ReviewScope: 8d9265a7116eee86c8bd6a7df75984f14b5e089f1e043d0d6dd8f88783b64edb
Tested: bf8f683ced37f85980c2b242eac67618c1e7665afd0430da5f7b552efdc2293c
---

## Goal

Track even one-line follow-up edits and learn from corrections through the existing task, without a separate log.

## Acceptance criteria

- Questions alone need no task. Before edits identify and start or resume tracked work. Automatically reopen completed tasks for corrections to approved scope, including archived tasks. Route changed scope through planning and human approval.
- Record correction, cause, prevention and outcome in the task when applicable. Run the normal checks, documentation review, integration and independent review for completed work.
- Use a lightweight aif-learn skill to investigate missed coverage and recommend evidence-based rules, documentation or prompt changes. Require approval before applying improvements.
- Cover Codex and Claude, existing projects and fresh installs. Preserve customized instructions and historical tasks.

## Design

Use agent instructions, embedded skills and a task template. Ship a 0.0.6 migration guide. Test template content, upgrade safety and CLI task reopening. Git change enforcement is out of scope. No coverage minimum is configured.

## Architecture impact

None: This uses existing lifecycle, templates and migration mechanism without changing storage, commands, adapters or approvals.

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated README, project agent instructions, embedded client guidance, task template and migration guide. Existing overview, component boundaries and rule bindings remain accurate. Unit cases and all six task checks passed. CLI integration passed including TestSkillsUpgradeFollowUp, TestPlanGate and TestReviewerMigration.
