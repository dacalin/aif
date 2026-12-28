---
name: aif-create-feature
description: Discuss scope, design and document a feature, then obtain human plan approval.
---

# Plan a feature

## Step 1. Read the project context

- Read `aif context` before creating work.
- Inspect affected components with `aif context --component NAME --full` and relevant rules with `aif context --rule NAME`.
- Review accepted ADRs and the code.

## Step 2. Create or resume the feature

- Run `aif new feature NAME --components LIST`. Omit components if none apply. Add `--worktree` only when requested.
- For an existing feature, read `aif context ID --full` and respect prior agreements.

## Step 3. Identify and discuss open questions

With activity support, use `aif activity ID planning` when resuming active planning. End with `aif activity ID end` before pausing unless the workflow has already recorded a waiting state. Timing is optional.

- On 0.0.3 and later, check `aif decision list ID --pending` before asking. Reuse existing questions.
- For each material uncertainty about requirements, scope, risks or trade-offs, run `aif decision add ID "Question?"`. Document context, alternatives and a recommendation in the generated file.
- Present the questions and options to the user. **Wait for the user's answers.** Never invent an answer or substitute the recommendation.
- Use `aif decision add ID "Technical choice" --routine` only for local implementation details that require no human input.

## Step 4. Record the answers

- Document consequences before recording the resolution. Run `aif decision resolve DECISION --answer TEXT --by NAME --ref REFERENCE` with the actual response and source.
- For an explicit rejection add `--status Rejected` and explain the resolution. For a replacement add `--status Superseded --replacement DECISION` and resolve the replacement.
- Check `aif decision list ID --pending` again. Resolve all outstanding questions before submitting. If the project predates 0.0.3, discuss questions directly and follow its existing workflow.

## Step 5. Agree on the plan

- Show the goal, exclusions, assumptions, acceptance examples, design, architecture impact and tests. Discuss alternatives and revise the proposal.
- Write the agreed plan, including integration scenarios. Check coverage settings. When missing, propose a threshold and report setup without claiming enforcement.

## Step 6. Record architecture decisions

- Assess adapter, data ownership, security, infrastructure and contract changes.
- Use `aif adr add ID NAME` for each architecture decision.
- Write context, alternatives, decision and consequences in the generated ADR.
- Obtain human approval and cite the accepted ADR IDs in Architecture impact.
- Otherwise write `None: REASON` with the actual justification.
- Keep local decisions under the item.

## Step 7. Request plan approval

- On 0.0.3 and later run `aif plan submit ID`. Resubmit after changes.
- Present the final plan to the human for `aif approve ID --by NAME --ref REFERENCE`.
- Never manufacture approval or approve on the human's behalf.
- If the agreed scope changes, discuss it again.

## Step 8. Create the tasks

- **Wait for agreement on the plan before creating tasks.**
- Create each task with `aif task add ID NAME`. Use `--after ID,ID` for dependencies.
- Define testable acceptance criteria and planned unit cases for each task.
- **Require recorded approval before implementation.**
