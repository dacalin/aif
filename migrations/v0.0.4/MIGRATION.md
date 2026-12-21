---
from: "0.0.3"
to: "0.0.4"
description: Require an independent review of integration tests, unit tests and plan compliance before closure.
breaking: true
---

# Independent review

## Step 1. Prepare a rollback

Save configuration, skills, rules, work records and automation. Identify customized files and possible rule name conflicts. Confirm the host can delegate to a fresh read-only subagent. Without delegation, closure stays pending. Discuss the change with the owner before editing.

## Step 2. Install the reviewer

Run `aif update --agent both --dry-run` and update the selected clients. Compare preserved customizations with a fresh project. Merge the review instructions and the following three rubrics with the owner. Never overwrite local policies or invent a verdict. Merge these keys into the existing configuration, retaining all other bindings.

```yaml
factoryVersion: "0.0.4"
reviewMaxRounds: 7
global: [integration-test-quality, unit-test-quality, plan-compliance]
rules:
  integration-test-quality: {type: skill, source: aif/rules/integration-test-quality/SKILL.md, required: true, events: [before_close]}
  unit-test-quality: {type: skill, source: aif/rules/unit-test-quality/SKILL.md, required: true, events: [before_close]}
  plan-compliance: {type: skill, source: aif/rules/plan-compliance/SKILL.md, required: true, events: [before_close]}
```

## Step 3. Verify and resume

Run `aif validate`, `aif check --list`, `aif check`, project tests and `aif migrations`. Check that the three rules are selected for before_close. Preserve archived items. For open work rerun integration on current source before delegation. Follow aif-integrate. On failure restore the saved files and version marker together. Retain any new reports for audit.
