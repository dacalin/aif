---
name: aif-migrate
description: Plan and apply pending AI Factory project migrations in order while preserving local changes.
---

# Migrate a project

## Step 1. Identify pending migrations

- Run `aif --version`, `aif migrations --json`, `aif context` and inspect the working tree.
- Read each embedded guide in order.
- If current, report that and stop.
- If a link is missing, report the unsupported version.

## Step 2. Review the migration plan with the user

- Audit customized files and map every legacy policy to its destination.
- Explain breaking changes, affected integrations, rollback and verification.
- Ask about ambiguous mappings.
- Show the plan and **wait for explicit user approval before editing**.

## Step 3. Apply each approved migration

- Preserve a recoverable copy.
- Apply one guide at a time. Follow the embedded instructions for the selected clients. Compare customized templates with a temporary project initialized outside the checkout.
- Review AGENTS.md and CLAUDE.md explicitly. `aif update` does not edit these files. Merge required instructions once and preserve local guidance.
- Never overwrite local customizations, discard unknown policies, fabricate evidence or approve an ADR or plan on behalf of the user.
- Stop and discuss unexpected scope changes.

## Step 4. Validate the target version

- Stage the target `factoryVersion` in the candidate configuration for validation.
- Exercise the guide's positive and negative scenarios in an isolated copy. Never submit invented evidence. Report unavailable checks.
- Run the guide's checks, `aif validate`, `aif check` and project tests.
- On failure restore affected files, the previous version marker and matching executable together and report remediation.

## Step 5. Report the outcome

Confirm the result with `aif migrations`. Summarize changes, verification, rollback and any unresolved work.
