---
name: plan-compliance
description: Trace the approved plan, decisions and scope to the implementation and observable tests.
---

# Plan compliance

## Step 1. Establish the agreed scope

Read the approved feature plan or issue investigation and solution, task criteria, exclusions, decisions and linked ADRs. Inspect the complete change including added files, configuration, migration and documentation.

## Step 2. Trace the requirements

For every acceptance criterion give a compact mapping from criterion to implementation location, test or other verifiable evidence, and outcome. Check for unrequested behavior, missing work, contradicted decisions and changes to public contracts. Verify prior findings against the current change.

## Step 3. Report evidence

Pass when all commitments are supported. For example, a duplicate request produces one write and an integration assertion counts it. Fail if a promised retry is missing, untested or violates the agreed limit. Mark pending and identify missing evidence when scope or the baseline cannot be established. Never invent approvals.
