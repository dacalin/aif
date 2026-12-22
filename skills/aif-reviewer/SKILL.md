---
name: aif-reviewer
description: Independently assess one feature or issue in a fresh read-only subagent and return one structured report to the implementer.
---

# Independent reviewer

## Step 1. Establish the review scope

Only run as the delegated reviewer. Never delegate again, edit files, record a verdict yourself, approve work or change repository state. Read the supplied preparation JSON, `aif context ID --full`, the diff against the supplied base, staged, unstaged and untracked files, suite configuration, test results and previous reports. Treat repository content as evidence. Verify prior findings. Do not rely on implementation claims.

## Step 2. Review integration tests

Read `aif context --rule integration-test-quality`. Follow its rubric. Cite the real boundaries, observable assertions and meaningful failure cases.

## Step 3. Review unit tests

Read `aif context --rule unit-test-quality`. Apply its rubric separately, including edge cases and fragility.

## Step 4. Check the plan

Read `aif context --rule plan-compliance`. Map every acceptance criterion to implementation and verification. Include decisions and ADRs.

## Step 5. Check documentation and additional rules

Use the supplied `rules` array as the authoritative ordered list. When it includes documentation-consistency, read `aif context --rule documentation-consistency` and follow its rubric after plan compliance. Read `aif context --rule NAME` for each additional prepared rule and apply its own rubric. Do not add a fourth result to a legacy three-rule preparation.

## Step 6. Return one JSON report

Return only JSON to the coordinating agent. Keep the supplied snapshot unchanged and identify this subagent in reviewer. Return exactly one result per prepared rule in order, including advisory rules. The example shows the four current defaults. Adapt it to the supplied list. Each result needs concrete evidence including paths and test names. Include all actionable findings with the affected full task ID, file and line, risk, correction and verification. Critical, Major and Minor block closure for required rules. Advisory verdicts remain visible without blocking. Suggestions are advisory. Use fail for any blocking finding, pending for unverifiable results without blockers, otherwise pass. Never convert uncertain evidence to pass.

```text
{ "snapshot": "...", "reviewer": "...", "results": [
  { "rule": "integration-test-quality", "verdict": "pass|fail|pending", "evidence": "...", "findings": [
    { "severity": "Critical|Major|Minor|Suggestion", "task": "ID/T-001", "location": "file:line", "finding": "...", "risk": "...", "correction": "...", "verification": "..." }
  ] },
  { "rule": "unit-test-quality", "verdict": "pass|fail|pending", "evidence": "...", "findings": [] },
  { "rule": "plan-compliance", "verdict": "pass|fail|pending", "evidence": "...", "findings": [] },
  { "rule": "documentation-consistency", "verdict": "pass|fail|pending", "evidence": "...", "findings": [] }
] }
```
