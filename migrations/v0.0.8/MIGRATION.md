---
from: "0.0.7"
to: "0.0.8"
description: "Inspect pending merges, agent activity and local timing history."
breaking: false
---

# Track local merges

## Step 1. Check prerequisites and save a rollback point

Run `aif migrations`, `git status --short` and `git worktree list`. Apply earlier guides first. Save the previous binary, configuration and local edits. Confirm the upgrade plan. Use Git with `merge-tree --write-tree` for divergent branches. Missing preview support can leave them Unknown.

## Step 2. Update files and clients

Install the target executable and restart open dashboards. Preview `aif update --agent both --dry-run` and update installed clients with `aif update --agent both` after saving customizations. Select codex or claude for single-client projects. Reconcile any conflicts manually. Updated planning, implementation, review and integration skills declare external phases. Restart agents.

## Step 3. Merge configuration

Keep schema version 1, all rules and your existing git.base. Update only this key in aif/config.yaml after checking compatibility.

```yaml
factoryVersion: "0.0.8"
```

## Step 4. Update agent instructions

No edits to AGENTS.md or CLAUDE.md are required. If they describe status, merge this guidance once.

> Use `aif activity ID reviewing` during external review, then `aif activity ID end`. Only the coordinator announces independent reviews. Never include secrets in labels. Check `aif branches --pending` before handoff. Verify squash merges, local changes and worktree ownership manually before cleanup. Fetch only with explicit permission.

## Step 5. Adapt automation and open work

Keep all work, approvals and reviews. Allow the additive activities array in status JSON. Existing work may have unknown times and no historical samples. No backfill is required. Git common directory aif-timings holds local measurements until removed, including history for removed worktrees. Missing storage does not change gates. Dashboard state is derived. Allow optional branches and pending fields in status JSON or use `aif status --current --json` for local work items alone. Prefer `aif branches --json` over parsing terminal tables. Only interactive `aif status --fetch` requests the configured remote-tracking base on startup and every five minutes. Failures display a warning and retry on schedule. Check connectivity and remote configuration if warnings persist.

## Step 6. Verify behavior

Check `aif stats --json` for items and rules, possibly empty. In a disposable project run `aif activity ID documenting` for an open parent and check `aif status --current --json` for Documenting, then run `aif activity ID end`. A missing ID should fail. Run `aif validate`, `aif migrations` and `aif branches --json` in the Git project. Expect no pending guides for this version. In a disposable initialized Git project with a commit, run `git branch demo` then `aif branches --merged --base HEAD`. Expect demo. With `aif branches --base missing-ref` expect Unknown. Conflicting filters such as `aif branches --merged --pending` must fail.

## Step 7. Roll back or finish

Restore saved skills, the previous marker and binary together and restart dashboards. Restore any edited instructions and consumers from backup, retaining local changes. Opted-in fetches may have advanced remote-tracking refs. Report validation, unresolved refs and any remaining migrations.
