# Working on AI Factory

1. Read `bin/aif context`, the [overview](aif/overview.md), [architecture](aif/architecture.md) and applicable rule details with `bin/aif context --rule NAME`.
2. Check tracked work with `bin/aif status --json` and `bin/aif context ID`.
3. Refresh the CLI with `make build`.
4. Run `make test check` before handoff.

## Project conventions

- Answer questions without creating work. Before any code edit, even a one-line follow-up, follow [aif-implement](skills/aif-implement/SKILL.md) Step 1 to identify and start or resume a tracked task. Automatically reopen completed tasks for corrections within approved scope. Take new scope through planning and human approval.
- For user corrections, run [aif-learn](skills/aif-learn/SKILL.md) before finishing. Record the analysis in the task and require explicit approval before applying prevention proposals.

- The Go rules in `aif/rules/` have their own module.
- Keep workflow decisions in the domain packages and agent instructions in `skills/`.
- Record human approval for architecture decisions.
- Reconcile documentation after integration. Review every prepared rule, including documentation-consistency. For a full audit use [aif-audit-docs](skills/aif-audit-docs/SKILL.md).
- Before closure, follow [aif-integrate](skills/aif-integrate/SKILL.md) and delegate a single fresh [aif-reviewer](skills/aif-reviewer/SKILL.md) subagent per round. Return findings to the implementer. Never self-review.
