---
ID: F-project-guidance-and-migrations-5vj
Kind: feature
Name: Project guidance and migrations
Status: Done
Description: ""
Components: [cli, rules, workflow]
DependsOn: []
Integration: passed
PlanApprovedAt: "2026-12-20T00:16:39Z"
PlanDigest: 624325497a52478940202a162bc5268dfd30afdeecba04f2454e0c5d7990de41
PlanReference: 'Conversation 2026-12-20: explicit acceptance of the proposed six work areas and authorization to proceed'
PlanReviewer: Project owner
Tested: 969d7fd716ee1e0ee602b3aabe610f0fd06682862fd8a4ba4790832c1ecf8ef0
---

## Goal
Give agents project constraints before planning and a safe upgrade path to 0.0.2.

## Acceptance criteria
Serve Markdown and JSON context with project, component, rule and item scopes. Validate component architecture and rule headers. Require human plan approval and linked ADRs for architectural changes. Test initial setup, upgrades from 0.0.1, approval invalidation and CLI context.

## Design
Use existing YAML bindings and three rule types, progressive Markdown summaries, embedded versioned migration instructions and a separate factoryVersion. Preserve customized documents and historical records. Review scope and get approval before implementation. The owner confirmed this design in the 2026-12-20 conversation.

## Architecture impact

See ADR-versioned-project-guidance-and-human-plan-approval-r4h on versioned project guidance and workflow approval.

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated aif/overview.md, aif/architecture.md, three component contracts, six RULE.md files, README, templates and agent instructions. Migrated legacy conventions and linked the accepted ADR. The owner approved this design in the planning discussion.

The configured unit and integration suites passed. cmd/aif/guidance_test.go covers new and legacy consumers, rule selection, archived decisions, stale scope and migration safety. Installer checks passed for the local v0.0.2 build. Changed-line coverage is unconfigured.
