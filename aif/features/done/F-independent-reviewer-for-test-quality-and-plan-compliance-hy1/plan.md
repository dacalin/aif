---
ID: F-independent-reviewer-for-test-quality-and-plan-compliance-hy1
Kind: feature
Name: Independent reviewer for test quality and plan compliance
Status: Done
Description: ""
Components: [cli, workflow, rules]
DependsOn: []
Evidence-integration-test-quality: F-independent-reviewer-for-test-quality-and-plan-compliance-hy1/R-004 integration-test-quality (pass)
Evidence-plan-compliance: F-independent-reviewer-for-test-quality-and-plan-compliance-hy1/R-004 plan-compliance (pass)
Evidence-unit-test-quality: F-independent-reviewer-for-test-quality-and-plan-compliance-hy1/R-004 unit-test-quality (pass)
Integration: passed
PlanApprovedAt: "2026-12-21T11:19:52Z"
PlanDigest: ad80d04660c04a0b8e2ec8dc814de00b1172472ce071931095b905bac0113a7c
PlanReference: 'User confirmed proposed reviewer on 2026-12-21: "Si, solo uno. ... 7 loops permitidos. ... opcion A"'
PlanReviewer: Project owner
Reopened: 'R-003: refresh escalation for exhausted or extended budgets on integration'
Review-integration-test-quality: pass:8317adf920b4f8cf9f1d1589415b049165ed90b372b80b848d96d59cc23b54ee:753b81958d8d2811e38d25b01c6378f8e6fe9e65db2a7594a55d4683e5cbb294
Review-plan-compliance: pass:8317adf920b4f8cf9f1d1589415b049165ed90b372b80b848d96d59cc23b54ee:70d373ff50b8eb96990bd76c50db4db302741afd685cec823ccd9e3ee4ac60de
Review-unit-test-quality: pass:8317adf920b4f8cf9f1d1589415b049165ed90b372b80b848d96d59cc23b54ee:b60577724f9f03039e80ba9459e333a599b3e29d948f567f2d48eaba833ea0f9
ReviewCycle: "2026-12-21T11:30:11.120380586Z"
ReviewHistory: 49438217b79411dc6ab7459b56b0fb046d037244de4a749bf4f5a6ca9a51192c
ReviewOutcome: Accepted
ReviewRound: 4
ReviewScope: 719dc49421dc2717af3da9ed8d6a6a2040134ea8306b9d6a177b18e927142a97
Tested: 8317adf920b4f8cf9f1d1589415b049165ed90b372b80b848d96d59cc23b54ee
---

## Goal
Require independent review before closing features and issues.

## Acceptance criteria
One subagent checks integration tests, unit tests and plan compliance in order. Critical, Major and Minor findings block closure. Suggestions are advisory. Preserve history and cap automatic review at seven rounds.

## Design
Use required before_close skill rules with a shared report, status notices and recoverable storage. Test stale evidence, failed reviews, retries, successful closure, the seven-round limit and project upgrades. Install the defaults for new projects and document migration.

## Architecture impact

ADR-require-independent-review-rounds-before-closure-8ry

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated permanent guidance, component contracts, rubric sources, skills, README and migration. Go unit tests, CLI integration tests in cmd/aif/reviewer_test.go and task checks passed.
