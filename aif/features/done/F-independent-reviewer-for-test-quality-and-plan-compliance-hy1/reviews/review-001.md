---
ID: F-independent-reviewer-for-test-quality-and-plan-compliance-hy1/R-001
Kind: review
Name: Independent review 1
Status: Rejected
Description: ""
Components: []
DependsOn: []
ReviewedAt: "2026-12-21T11:25:51.018699702Z"
Reviewer: review_round_1
Snapshot: 86389dfaf974824b7eb2501637b8c9ae773b06d45538bbf65cb0c819b1c39e14
---

## Independent review

### integration-test-quality · fail

The configured cmd/aif suite passed. TestIndependentReview crosses CLI, storage, retry and archive boundaries. TestReviewLimit checks replay and the seventh round. TestReviewerUpgrade checks customized rubric preservation. TestStaleIndependentReview covers task edits and history tampering but misses a change to a configured rubric outside aif/rules between preparation and submission.

#### Major · F-independent-reviewer-for-test-quality-and-plan-compliance-hy1/T-001 · cmd/aif/reviewer_test.go:97

No integration assertion detects a report prepared against a different version of a custom rubric.

- Risk — The CLI can credit an old review against newly changed criteria.
- Correction — Configure a valid skill source under aif/custom/, prepare a report, edit that rubric, and assert submission is rejected without consuming a round.
- Verification — The new case should fail on the current implementation and pass after the preparation token binds configured rubric contents.

### unit-test-quality · fail

The configured unit suite passed. internal/workflow/review_test.go covers order, invalid reports, blocking severities, scope changes and rounds seven and eight. internal/output/live_test.go TestReviewAlerts checks notices and color. The suggestion assertion leaves a pending verdict in place.

#### Minor · F-independent-reviewer-for-test-quality-and-plan-compliance-hy1/T-001 · internal/workflow/review_test.go:45

TestReviewOutcomes expects Proposed for a suggestion while another result is pending. A regression that always makes suggestions pending would still pass.

- Risk — Suggestions could block closure undetected.
- Correction — Restore the first verdict to pass and assert Accepted with the suggestion present.
- Verification — Changing suggestion handling to force Proposed should fail the test.

### plan-compliance · fail

skills/aif-integrate and skills/aif-reviewer implement the single ordered delegation required by ADR-8ry. internal/workflow/review.go validates severity and limits. TestIndependentReview verifies history, corrections and closure. TestReviewLimit, TestReviewAlerts and TestReviewerUpgrade support the budget, dashboard and installation criteria. migrations/v0.0.4/MIGRATION.md covers upgrades. Fresh evidence remains incomplete for custom skill sources.

#### Major · F-independent-reviewer-for-test-quality-and-plan-compliance-hy1/T-001 · internal/cli/reviewer.go:75

The preparation token includes scope and history but omits configured rubric digests. internal/git/changes.go excludes aif/custom/ from Snapshot, while config permits skill sources there. After a rubric edit, stampReview reads the new digest and credits the old report against it.

- Risk — A feature can close without independent review against the current rubric.
- Correction — Bind all three configured rubric digests to preparation and submission, and use the same verified digests when recording verdicts.
- Verification — An old report must be rejected after editing a valid rubric under aif/custom/. A newly prepared report should submit and close successfully.

