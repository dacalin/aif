<!-- aif -->
## AI Factory

- Read `aif context` before planning. Resume with `aif status --json` and `aif context ID`.
- Read applicable rules and component architecture. Use `aif context --rule NAME` and `aif context --component NAME --full` for details. Discuss scope. On 0.0.3 and later, record open questions with `aif decision add ID NAME`, resolve them with the user and run `aif plan submit ID`. Obtain recorded human plan approval before implementation.
- Answer questions without creating work. Before any code edit, even a one-line follow-up, follow `aif-implement` Step 1 to identify and start or resume a tracked task. Automatically reopen completed tasks for corrections within approved scope. Take new scope through planning and human approval.
- For user corrections, run `aif-learn` before finishing. Record the analysis in the task and require explicit approval before applying prevention proposals.
- Follow `aif-implement` for planned work. Implement each task, write and run its unit tests, then run task checks through `aif finish TASK`. Write and run integration tests after all tasks pass.
- On 0.0.4 and later, follow `aif-integrate` to delegate exactly one fresh `aif-reviewer` subagent per round before closure. Return findings to the implementer. Never self-review.
- On 0.0.7 and later reconcile affected documentation after integration. Delegate every rule in `aif review PARENT --prepare` together, including documentation-consistency. Use aif-audit-docs for a separate full audit.
- Run `aif validate` before handoff.
- Register architecture decisions with `aif adr add ID NAME`, obtain human approval and link accepted ADRs from architecture.md.
<!-- /aif -->
