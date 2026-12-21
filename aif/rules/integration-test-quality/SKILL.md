---
name: integration-test-quality
description: Check that integration tests exercise real boundaries, detect failures and cover relevant edge cases deterministically.
---

# Integration tests

## Step 1. Trace the scenario

Read the approved scenarios, diff, actual suite configuration, latest results and fixtures. Follow each changed interaction through the participating components. Verify that the tests run in the configured suite, cross the real boundary being tested and assert externally observable outcomes. A substitute at an unrelated external boundary is fine.

## Step 2. Challenge reliability and coverage

Identify plausible regressions and explain which assertion would catch each. Check invalid inputs, timeouts, retries, duplicate delivery, concurrency, rollback and partial failure where the contract calls for them. Look for sleeps, uncontrolled clocks or randomness, leaked state, test order dependencies, fixed ports, unbounded waits and brittle snapshots.

## Step 3. Report evidence

Pass with concrete test names, behaviors and edge cases. A bounded wait for persisted state is a good example. Fail for a missing material scenario, a fixed sleep that can race the operation, or a mock that bypasses the integration. Include a reproducible failure or specific counterexample. Mark pending if the suite or relevant evidence cannot be inspected.
