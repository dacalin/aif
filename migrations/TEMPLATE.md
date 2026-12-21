---
from: "PREVIOUS_VERSION"
to: "TARGET_VERSION"
description: "Describe what changes for an existing project in one sentence."
breaking: false
---

# Replace with the migration goal

Copy this file to `migrations/vX.Y.Z/MIGRATION.md`. Replace every instruction with concrete steps, remove this paragraph, use unprefixed version numbers and mark breaking changes. Keep each relevant section, explaining any no-op. Assume only the target executable and the consumer checkout are available.

## Step 1. Check prerequisites and save a rollback point

Identify the starting marker, required tools, supported clients and incompatible behavior. Give discovery commands, expected results and stop conditions. Explain which local edits, ignored files and previous binary to save. Get agreement on the migration plan.

## Step 2. Update files and clients

List affected paths, generated files, exact preview and apply commands. Explain how to compare with a clean temporary project, merge customizations and handle conflicts without losing local instructions.

## Step 3. Merge configuration

Give copyable configuration, defaults, binding and event changes, old-to-new mappings and the exact target marker. Distinguish schema and release versions. Preserve unrelated keys and explain safe reapplication.

## Step 4. Update agent instructions

Give the exact text to merge into AGENTS.md and CLAUDE.md where applicable. Explain what the CLI manages, where to put the text, and how to avoid duplicates.

## Step 5. Adapt automation and open work

Document new commands, inputs, outputs, statuses, error paths, evidence, retries, escalation and compatibility. Explain how to resume in-flight work and preserve archives and approvals.

## Step 6. Verify behavior

Provide validation commands and an isolated functional scenario with expected success and failure results. Explain how to check pending migrations, keep real evidence intact and handle unavailable prerequisites.

## Step 7. Roll back or finish

Give concrete recovery steps for partial failure. Cover the binary, marker, files, evidence and local edits. List what to report, including unresolved work and the next migration if any.
