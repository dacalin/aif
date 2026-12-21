---
name: unit-test-quality
description: Verify meaningful unit assertions, isolation, determinism and boundary or regression cases for the changed behavior.
---

# Unit tests

## Step 1. Map behavior to tests

Inspect implementations, changed branches, task criteria, the configured unit suite and results. Name each meaningful boundary or error path and the assertion that would catch a plausible defect. For fixes look for a regression case that fails with the original behavior.

## Step 2. Look for fragile assertions

Check empty, invalid, minimum, maximum and just-outside values when applicable. Check time, shared state, random data and execution order. Challenge tests that repeat production logic, depend on private call sequences or compare irrelevant formatting. A coverage percentage alone cannot establish quality.

## Step 3. Report evidence

Pass with test names and concrete counterexamples they prevent. For a limit of seven, accepting the seventh and rejecting the eighth is useful evidence. Fail if only the happy path is tested, or a wrong result still satisfies the assertion. Explain why any excluded edge case is irrelevant. Mark pending if behavior or results cannot be verified.
