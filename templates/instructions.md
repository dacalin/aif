<!-- aif -->
## AI Factory

- Read `aif context` before planning. Resume with `aif status --json` and `aif context ID`.
- Read applicable rules and component architecture. Use `aif context --rule NAME` and `aif context --component NAME --full` for details. Discuss scope. On 0.0.3, record open questions with `aif decision add ID NAME`, resolve them with the user and run `aif plan submit ID`. Obtain recorded human plan approval before implementation.
- Follow `aif-implement` for planned work. Implement each task, write and run its unit tests, then run task checks through `aif finish TASK`. Write and run integration tests after all tasks pass.
- Run `aif validate` before handoff.
- Register architecture decisions with `aif adr add ID NAME`, obtain human approval and link accepted ADRs from architecture.md.
<!-- /aif -->
