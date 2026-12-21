---
name: aif-review
description: Review the current work against the requested skill rubric in aif/config.yaml.
---

# Review the current work

For the three independent checks in 0.0.4 and later (integration-test-quality, unit-test-quality and plan-compliance), use [aif-integrate](../aif-integrate/SKILL.md) Step 5 to delegate one [aif-reviewer](../aif-reviewer/SKILL.md) subagent. Do not record individual verdicts for these checks.

## Step 1. Find the review rubric

Read `aif context ID` and `aif context --rule RULE`. Find the requested skill rubric in `aif/config.yaml`.

## Step 2. Inspect the changes

Inspect the actual changes against the rubric.

## Step 3. Record the verdict and evidence

Record concrete evidence with `aif review ID RULE --verdict pass|fail --evidence TEXT`. Choose either `pass` or `fail`.

## Step 4. Report findings and rerun the check

Share the findings with the user, then rerun the pending check.

Human ADR approval is separate.

Use `aif --help` for syntax. Never bypass failing checks or approve an ADR on behalf of a human.
