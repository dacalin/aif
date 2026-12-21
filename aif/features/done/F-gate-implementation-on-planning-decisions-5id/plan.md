---
ID: F-gate-implementation-on-planning-decisions-5id
Kind: feature
Name: Gate implementation on planning decisions
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
Integration: passed
PlanApprovedAt: "2026-12-21T10:12:28Z"
PlanDigest: 3e1dd774328d761a38acbd254b86c9b85880364ea58e59a743f0001eb5168f4c
PlanReference: 'User approved proposed planning gate for features and issues in conversation 2026-12-21: "okay implement this."'
PlanReviewer: Project owner
Tested: 06bc1ff4527c98b755136a65355c4b098b31d7d95b3df79dd5aa639e9a5eed64
---

## Goal
Prevent implementation with unresolved questions on features and issues.

## Acceptance criteria
Show planning, waiting for decisions and waiting for approval. Record answers and references. Reject premature starts, detect stale answers and support nonblocking routine decisions.

## Design
Use the workflow approval gate and plan digest. Add CLI decision listing and resolution, plan submission, dashboard notices, skills, tests and a versioned migration. Exercise the complete lifecycle in temporary consumer projects.

## Architecture impact

ADR-gate-implementation-on-resolved-planning-questions-tjh

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated overview, architecture, component contracts, README, migration and agent instructions. Existing rules still apply. The CLI integration suite including cmd/aif/planning_test.go passed for features, issues and pre-migration projects.
