---
name: aif-create-feature
description: Plan a feature.
---

# Plan a feature

1. **Create the feature.** Run `aif new feature NAME`. Add `--worktree` if requested.
2. **Write the plan.** Document acceptance examples and the design in `plan.md`. Identify integration scenarios to test once all tasks are done.
3. **Record decisions.** Request human approval for architecture changes.
4. **Create tasks.** Run `aif task add ID NAME` for each task. Use `--after` to specify dependencies. Give each task testable acceptance criteria and planned unit cases. Check `aif/config.yaml` for the coverage minimum. If missing, propose a threshold and report setup to the user before claiming coverage is enforced.

Use `aif --help` for syntax. Never bypass failing checks or approve an ADR on behalf of a human.
