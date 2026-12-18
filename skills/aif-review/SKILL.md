---
name: aif-review
description: Review the current work against the requested skill rubric in aif/config.yaml.
---

# Review the current work

1. Find the requested skill rubric in `aif/config.yaml`.
2. Inspect the actual changes against the rubric.
3. Record concrete evidence with `aif review ID RULE --verdict pass|fail --evidence TEXT`. Choose either `pass` or `fail`.
4. Report findings and rerun the pending check.

Human ADR approval is separate.

Use `aif --help` for syntax. Never bypass failing checks or approve an ADR on behalf of a human.
