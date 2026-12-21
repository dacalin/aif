---
ID: F-ship-self-contained-migration-guides-and-release-template-8c9
Kind: feature
Name: Ship self-contained migration guides and release template
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
Evidence-integration-test-quality: F-ship-self-contained-migration-guides-and-release-template-8c9/R-001 integration-test-quality (pass)
Evidence-plan-compliance: F-ship-self-contained-migration-guides-and-release-template-8c9/R-001 plan-compliance (pass)
Evidence-unit-test-quality: F-ship-self-contained-migration-guides-and-release-template-8c9/R-001 unit-test-quality (pass)
Integration: passed
PlanApprovedAt: "2026-12-21T11:53:04Z"
PlanDigest: 6a726b192499e6be5679b2faf43f1a01a1e2c1980bd5651218a41e5eec21d231
PlanReference: 'Conversation approving the expanded guide, template and new version if necessary: "pues hazlo y una una version nueva si es necesario"'
PlanReviewer: Project owner
Review-integration-test-quality: pass:8eea9cd77954b0e01f7798fbaaea87b2e906a7f31a2a04c7959f7c36c9a2f1f1:753b81958d8d2811e38d25b01c6378f8e6fe9e65db2a7594a55d4683e5cbb294
Review-plan-compliance: pass:8eea9cd77954b0e01f7798fbaaea87b2e906a7f31a2a04c7959f7c36c9a2f1f1:70d373ff50b8eb96990bd76c50db4db302741afd685cec823ccd9e3ee4ac60de
Review-unit-test-quality: pass:8eea9cd77954b0e01f7798fbaaea87b2e906a7f31a2a04c7959f7c36c9a2f1f1:b60577724f9f03039e80ba9459e333a599b3e29d948f567f2d48eaba833ea0f9
ReviewCycle: "2026-12-21T11:56:09.363865749Z"
ReviewHistory: 1a00fbf37f3e9390f7204e646c85db980be9c88daf610d80cfd4b24f6d728348
ReviewOutcome: Accepted
ReviewRound: 1
ReviewScope: 0969eb712892012ce8a503b00717679c6e03b6642f828d968f16a3adae707936
Tested: 8eea9cd77954b0e01f7798fbaaea87b2e906a7f31a2a04c7959f7c36c9a2f1f1
---

## Goal
Let an agent migrate from 0.0.3 or 0.0.4 using only the new binary and its guides.

## Acceptance criteria
Both entry points explain instructions, preservation, reviewer states, commands, seven rounds, evidence, verification and rollback. Include a standard template and publish the revised guidance in a new patch version. Keep review and planning gates enabled.

## Design
Ship the expanded 0.0.4 guide and a standalone 0.0.5 follow-up in the binary. Exercise ordered migration output, upgrades with local edits and fresh projects. Verify release builds and reviewer behavior.

## Architecture impact

None: Documentation and version progression within existing CLI, storage and approval contracts.

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated README, migration guides and template, project and client agent instructions and skills. Existing overview, architecture, component contracts and rule policies still apply. Unit checks and cmd/aif/migration_test.go passed for both markers.
