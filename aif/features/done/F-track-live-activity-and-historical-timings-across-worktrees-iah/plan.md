---
ID: F-track-live-activity-and-historical-timings-across-worktrees-iah
Kind: feature
Name: Track live activity and historical timings across worktrees
Status: Done
Description: ""
Components: [cli, rules, workflow]
DependsOn: []
Evidence-documentation-consistency: F-track-live-activity-and-historical-timings-across-worktrees-iah/R-005 documentation-consistency (pass)
Evidence-integration-test-quality: F-track-live-activity-and-historical-timings-across-worktrees-iah/R-005 integration-test-quality (pass)
Evidence-plan-compliance: F-track-live-activity-and-historical-timings-across-worktrees-iah/R-005 plan-compliance (pass)
Evidence-unit-test-quality: F-track-live-activity-and-historical-timings-across-worktrees-iah/R-005 unit-test-quality (pass)
Integration: passed
PlanApprovedAt: "2026-12-28T09:44:37Z"
PlanDigest: f07c2867f4f25e54d3130a8cec0fadbaeeeb6e81f6f263c5fc7b1c19c71c2111
PlanReference: 'Chat approval of ADR and plan: aprobado'
PlanReviewer: Project owner
Reopened: 'Review 4: retry local clock handoff after blocked task start'
Review-documentation-consistency: pass:c8aff8a17132ab4119ca3a0121c51800e3ffcd0c273e9b20dba2a9646a1ed897:bf5ea104363706c9cf3486b33ae0bbc5de171605b818a13cd92316c69b1279c6
Review-integration-test-quality: pass:c8aff8a17132ab4119ca3a0121c51800e3ffcd0c273e9b20dba2a9646a1ed897:753b81958d8d2811e38d25b01c6378f8e6fe9e65db2a7594a55d4683e5cbb294
Review-plan-compliance: pass:c8aff8a17132ab4119ca3a0121c51800e3ffcd0c273e9b20dba2a9646a1ed897:70d373ff50b8eb96990bd76c50db4db302741afd685cec823ccd9e3ee4ac60de
Review-unit-test-quality: pass:c8aff8a17132ab4119ca3a0121c51800e3ffcd0c273e9b20dba2a9646a1ed897:b60577724f9f03039e80ba9459e333a599b3e29d948f567f2d48eaba833ea0f9
ReviewCycle: "2026-12-28T20:15:23.58355419Z"
ReviewHistory: ff18aff30e00f2b3e23e6407f025b778eac9c2900ecbbe05df3155271a68e2a8
ReviewOutcome: Accepted
ReviewRound: 5
ReviewScope: 8e8fdc161feb73bc12c47d70d434a13ad55a21402a45481fd37150e5ade732a7
Tested: c8aff8a17132ab4119ca3a0121c51800e3ffcd0c273e9b20dba2a9646a1ed897
---

## Goal

Identify where time goes across tasks, features and issues, including long task_finish runs and external reviews. Preserve the existing approval and evidence gates.

## Acceptance criteria

- Show activity elapsed and total wall time on live task and parent rows, plus machine-readable activity in status JSON. Measure tasks from start and parents from creation. Freeze completed times, preserve previous attempts on reopen and label unknown values. Waiting time is part of elapsed time, not agent effort.
- Show Unit Testing only during execution. After success show Tests Passed until a new activity. Show failures, retries, implementation, documentation, planning, approval waits, integration, review and closure. Never imply an agent is reviewing solely because a review is pending.
- Support aif activity ID reviewing --detail "Domain consistency" and other agent phases with explicit end and stale handling. Update skills for planning, implementation, documentation, review and integration. Keep reviewers read-only.
- Show Running Checks with completed/selected counts and active rule names. With 23 of 35 complete, show 23/35 even when two workers run. Show Fixing Checks on a blocking failure. Report wall time and slowest rules after finish. Separate timing of review work from validation of its evidence.
- Provide aif stats [ID] [--json] across local worktrees with per-item and phase durations, attempts, failures and rule counts, mean and maximum durations. Keep parallel wall time separate from summed rule durations. Include closed work after worktree removal. Omit invented history.
- Preserve terminal layout on compact screens, alerts, NO_COLOR, current-only scope and existing scripts. Update reference, architecture, example, skills and migration guidance.

## Design

Use the proposed local history ADR. Instrument command boundaries and expose optional rule progress callbacks. Derive presentation from live observations and existing records. Treat absent, interrupted or expired observations explicitly. Avoid new workflow states, background services, remote sync and changes to check policy.

## Verification

Use deterministic clocks and concurrency tests. Exercise real CLI commands in isolated linked worktrees with short tests, rejected checks, retry, parallel rules, external review, interrupted runs, stale entries, missing history, removed worktrees, reopening, terminal resizing and JSON. Verify activity cannot change evidence, approvals or source fingerprints. Run make test check and independent review. No coverage minimum is configured. A proposed 80% new-line threshold would require separate configuration and approval.

## Architecture impact

ADR-keep-activity-and-timing-history-local-and-independent-of-workflow-evidence-scf

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated overview, architecture, component contracts, README, guide, skills and pending migration. Existing checks and evidence rules remain unchanged. Passed cmd/aif/activity_test.go including parallel task_finish observations, retries, independent review, unavailable storage and removed worktrees.
