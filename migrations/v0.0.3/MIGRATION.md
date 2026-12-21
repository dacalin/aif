---
from: "0.0.2"
to: "0.0.3"
description: Gate feature and issue implementation on recorded answers and submitted plans.
breaking: true
---

# Planning questions and submission

1. Save a recoverable copy of configuration, work records, scripts and customized skills. Inspect open features and issues with their owners. Leave archived records intact.
2. Classify legacy local decisions. Keep resolved implementation notes as routine records. For each unresolved question, use a question record with `DecisionType: question`, `Status: Proposed` and the original question, context and alternatives. Preserve history. Ensure there is a Decision section. Never infer answers or approvals.
3. Set open parents with unresolved questions to `Waiting Decision`. Use `Planning` for unapproved drafts. Existing current approvals with no planning questions remain valid. Preserve task progress. Review ambiguous cases with the owner.
4. Update automation and local skill customizations for `aif decision list ID --pending`, `aif decision resolve` and `aif plan submit ID` before human approval. Preview `aif update --dry-run` and apply reviewed changes. Handle the new status strings including `Waiting Approval`.
5. Stage `factoryVersion: "0.0.3"`. Run `aif validate`, `aif check`, project tests and `aif migrations`. Verify pending decisions block starts in a disposable checkout. On failure restore the previous marker and affected files from the saved copy.
