---
name: aif-investigate
description: Investigate a defect, discuss the proposed fix and obtain approval before implementation.
---

# Investigate a defect

## Step 1. Define the issue

- Read `aif context`, applicable component architecture, accepted decisions and rule details.
- Clarify expected behavior and affected scope.
- Create the issue with `aif new issue NAME` and specify affected components.

## Step 2. Reproduce the defect

Reproduce the defect and record evidence in `investigation.md`.

## Step 3. Discuss unresolved questions

With activity support, use `aif activity ID planning` when resuming active planning. End with `aif activity ID end` before pausing unless the workflow has already recorded a waiting state. Timing is optional.

- On 0.0.3 and later, check `aif decision list ID --pending` before asking. Reuse existing questions.
- For each material uncertainty about requirements, scope, risks or trade-offs, run `aif decision add ID "Question?"`. Document context, alternatives and a recommendation in the generated file.
- Present the questions and options to the user. **Wait for the user's answers.** Never invent an answer or substitute the recommendation.
- Use `aif decision add ID "Technical choice" --routine` only for local implementation details that require no human input.

## Step 4. Record the answers

- Document consequences before recording the resolution. Run `aif decision resolve DECISION --answer TEXT --by NAME --ref REFERENCE` with the actual response and source.
- For an explicit rejection add `--status Rejected` and explain the resolution. For a replacement add `--status Superseded --replacement DECISION` and resolve the replacement.
- Check `aif decision list ID --pending` again. Resolve all outstanding questions before submitting. If the project predates 0.0.3, discuss questions directly and follow its existing workflow.

## Step 5. Agree on the fix

Discuss uncertainty, alternatives, exclusions, risks and regression tests with the user. Show the proposed fix and obtain agreement before creating regression tasks.

## Step 6. Document the solution and architecture impact

- Write `solution.md`.
- Assess changes to adapters, contracts, storage, infrastructure or trust boundaries.
- Register architecture decisions with `aif adr add ID NAME`.
- Document alternatives and consequences in the ADR and obtain human approval.
- Under Architecture impact cite accepted ADR IDs or write `None: REASON` with the actual justification.

## Step 7. Request approval

On 0.0.3 and later run `aif plan submit ID`. Resubmit after changes. Present the investigation and solution for human approval via `aif approve ID --by NAME --ref REFERENCE`. Never invent or grant approval.

## Step 8. Add regression tasks

- Add regression tasks with `aif task add ID NAME`.
- Require recorded approval before implementation.
- Discuss material changes again.
