---
from: "0.0.5"
to: "0.0.6"
description: Track informal corrections and analyze prevention in the original task.
breaking: false
---

# Track follow-up corrections

## Step 1. Check prerequisites and save a rollback point

Run `aif --version`, `aif migrations --json`, `aif status --json` and `git status --short`. Start at factoryVersion 0.0.5 with a binary containing this guide. Apply earlier guides first. Check that developers and CI can upgrade together. Older binaries reject newer markers. Agree on the plan with the owner and save the old binary, aif directory including hidden files, instructions and client skills outside the checkout, including ignored edits.

## Step 2. Update files and clients

Use `both` or substitute `codex` or `claude` for one client. Preview, review conflicts, then apply.

```sh
aif update --agent both --dry-run
aif update --agent both
```

Check aif/.skills.yaml and the aif-implement and aif-learn SKILL.md files under .agents/skills and .claude/skills as applicable. Compare customized copies against `aif init --agent both` in a separate empty Git repository. Merge missing steps manually, preserving local policy. Stop on unresolved conflicts.

## Step 3. Merge instructions

Update leaves AGENTS.md and CLAUDE.md untouched. Merge these bullets once into each applicable AI Factory block, preserving existing instructions.

- Answer questions without creating work. Before any code edit, even a one-line follow-up, follow `aif-implement` Step 1 to identify and start or resume a tracked task. Automatically reopen completed tasks for corrections within approved scope. Take new scope through planning and human approval.
- For user corrections, run `aif-learn` before finishing. Record the analysis in the task and require explicit approval before applying prevention proposals.

## Step 4. Adapt open work

Keep approvals, history and existing tasks. New tasks include a Follow-up and prevention section. Append it to older tasks only on correction, recording request, cause or uncertainty, recommendation and outcome. For completed work within approved scope use `aif reopen TASK --reason "Specific correction"` and resume aif-implement. Recheck invalidated dependents, documentation, integration and independent review. Preserve round limits. Plan new scope separately. There are no new CLI commands, statuses, events or CI gates.

## Step 5. Merge configuration

After merging instructions, replace only the existing marker in aif/config.yaml. Preserve schema version 1, all bindings, tests and client customizations.

```yaml
factoryVersion: "0.0.6"
```

## Step 6. Verify behavior

Run `aif validate`, `aif check --list`, `aif check`, project tests and `aif migrations`. Expect zero pending guides with the 0.0.6 binary. Report unavailable prerequisites. In an isolated copy with a completed task, ask about the code first and expect no edits. Request a one-line in-scope correction. Verify the agent reopens the original task before editing, records the analysis and reruns tests. Check that `aif finish TASK` fails before fresh unit evidence. Ask for expanded scope and expect planning before edits. Do not apply a proposed prevention change without explicit approval.

## Step 7. Roll back or finish

On failure preserve any new work separately, restore the saved instructions, skills, manifest and configuration including the prior marker, then restore the previous executable and validate. Reconcile any intervening changes without discarding evidence. Report clients updated, conflicts, verification and remaining migrations.
