---
name: documentation-consistency
description: Compare the implementation with the overview, component registry, architecture, current ADRs, rule examples and generated agent context before closure.
---

# Documentation consistency

## Step 1. Establish the actual system

Start with the approved scope, diff, source tree, configuration and tests. Trace the changed behavior through entry points, dependencies, storage and outputs. Identify new bounded contexts even if the registry omits them. Include affected consumers and providers. Check previous findings again.

## Step 2. Compare the current documentation

Read the overview, component bindings and path patterns in aif/config.yaml, complete project and affected component architecture guides, rule rubrics, examples, README and accepted ADRs. Check untouched paragraphs as well as edited lines. Confirm that summaries and links lead to current decisions and that historical ADRs are clearly identified.

Verify applicable routes, events, topics, input and output contracts, databases, ownership, runtime dependencies, configuration keys and defaults against source or authoritative specifications. Verify rule examples against real commands and bindings. A completed checklist alone is insufficient evidence.

## Step 3. Check what a new agent sees

Inspect `aif context`, `aif context PARENT --full`, `aif context --component NAME --full` and relevant `aif context --rule NAME` output. Trace one representative change from the summary to its owner, current contract and decision. Look for misleading summaries, broken references and omitted components.

## Step 4. Report one result

- Pass with concrete source and documentation paths when the affected system is described accurately. For example, the new endpoint matches the linked API specification and component guide.
- Fail for missing, misleading or obsolete documentation introduced by the work or affecting its components or dependencies. For example, a new consumer missing from the registry and architecture guide blocks closure. Cite the affected task, file and line, risk, correction and verification.
- Mark pending when essential evidence is unavailable and identify what is missing.
- Record unrelated pre-existing debt as a Suggestion with a follow-up action. It does not block closure. Reference the task whose inspection surfaced it and explain that the debt is unrelated.
