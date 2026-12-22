---
ID: F-configure-independent-reviews-and-reconcile-project-documentation-5k8
Kind: feature
Name: Configure independent reviews and reconcile project documentation
Status: Done
Description: ""
Components: [cli, workflow, rules]
DependsOn: []
Evidence-documentation-consistency: F-configure-independent-reviews-and-reconcile-project-documentation-5k8/R-002 documentation-consistency (pass)
Evidence-integration-test-quality: F-configure-independent-reviews-and-reconcile-project-documentation-5k8/R-002 integration-test-quality (pass)
Evidence-plan-compliance: F-configure-independent-reviews-and-reconcile-project-documentation-5k8/R-002 plan-compliance (pass)
Evidence-unit-test-quality: F-configure-independent-reviews-and-reconcile-project-documentation-5k8/R-002 unit-test-quality (pass)
Integration: passed
PlanApprovedAt: "2026-12-22T21:09:17Z"
PlanDigest: 12719677d3bc107c1a87fc211f47fdd3c5cd9622962b2ea28a0190485ee22336
PlanReference: Project owner replied "go ahead" to approval of both ADRs and the v0.0.7 implementation plan in this conversation
PlanReviewer: Project owner
Reopened: 'R-001: guard missing ADR action, enforce review freshness after checks and correct documentation order'
Review-documentation-consistency: pass:acb5a311d550f38c6a68ffcb9d95195cb8eeb7fecc34f0197c8308e5cf5c63ba:bf5ea104363706c9cf3486b33ae0bbc5de171605b818a13cd92316c69b1279c6
Review-integration-test-quality: pass:acb5a311d550f38c6a68ffcb9d95195cb8eeb7fecc34f0197c8308e5cf5c63ba:753b81958d8d2811e38d25b01c6378f8e6fe9e65db2a7594a55d4683e5cbb294
Review-plan-compliance: pass:acb5a311d550f38c6a68ffcb9d95195cb8eeb7fecc34f0197c8308e5cf5c63ba:70d373ff50b8eb96990bd76c50db4db302741afd685cec823ccd9e3ee4ac60de
Review-unit-test-quality: pass:acb5a311d550f38c6a68ffcb9d95195cb8eeb7fecc34f0197c8308e5cf5c63ba:b60577724f9f03039e80ba9459e333a599b3e29d948f567f2d48eaba833ea0f9
ReviewCycle: "2026-12-22T21:17:39.941255178Z"
ReviewHistory: 983c944371eb94c6401e97bcfae910abd655c97bc6921b70104ed87477ea53c3
ReviewOutcome: Accepted
ReviewRound: 2
ReviewScope: d775131d4f6859b4a3a58d44e83e253e89dc3955c55398a8afb86bed5d0fa383
Tested: acb5a311d550f38c6a68ffcb9d95195cb8eeb7fecc34f0197c8308e5cf5c63ba
---

## Goal
Implement the full reviewer assignment and documentation consistency design in 0.0.7. Preserve older projects without silent migration.

## Acceptance criteria
- Only skill rules accept implementer or independent. Independent requires before_close alone. Four required global checks plus applicable custom independent checks share one report after integration, never after individual tasks. Reject inconsistent, incomplete, duplicate, stale and wrong-scope reports. Preserve advisory semantics and legacy behavior.
- Reconcile documentation and inspect context before review. Block incorrect or missing documentation in affected areas, report unrelated debt as suggestions. Provide a separate read-only aif-audit-docs skill for full audits.
- Explicit ADR replacement preserves history and approvals. Reject invalid references and cycles. Default context presents only current decisions.
- Update templates, local rules, both hosts, agent instructions, docs and migration. Exercise fresh and upgraded projects.

## Design
Resolve policy through configuration and workflow, use existing rule selection and transaction adapters, preserve the host delegation model and round limit. See docs/reviewer-assignment.md. No scheduler, new model client, automated human approvals or release publishing. Unit tests cover configuration, selection, verdicts and ADR relationships. CLI integration tests cover preparation, submission, stale evidence, closure, migration, client updates and context. Coverage is unconfigured. A separate 80% new-line LCOV policy could be considered later.

### Verification scenarios

1. A custom skill matches a task component and a changed path. Prepare it once, exclude unrelated bindings and reject a direct verdict. An advisory finding alone allows closure.
2. Edit the overview or a component guide after preparation and after report submission. Require fresh review evidence in both cases.
3. Replace an accepted decision and inspect both historical and default context. Verify the prior archived plan remains valid.
4. Exercise fresh and upgraded Codex and Claude projects, customized rubrics and the previous three-rule workflow.

## Architecture impact
ADR-assign-independent-checks-by-rule-and-require-documentation-review-laz
ADR-preserve-approved-adr-history-through-explicit-supersession-9nq

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated overview, architecture, component guides, default rubrics, skills, README, migration and reviewer contract. CLI integration passed including TestADRReplacement, TestAssignedReviewScope, TestLegacyThreeCheckReview, TestDocumentationFreshness, TestSkillsUpgrade and TestReviewerMigration.
