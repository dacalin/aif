---
from: 0.0.1
to: 0.0.2
breaking: true
description: Migrate project rules, component architecture, context callers and plan approvals.
---
# Upgrade a project to 0.0.2

1. Inspect the working tree, config, existing skills, agent instructions, open work, architecture and every global and component rules.md. Save a recoverable copy of local changes. Present a mapping for every policy and obtain approval before edits. Keep schema version 1.
2. Run `aif update --agent both --dry-run` with the project's installed agent selection, then update the selected clients. Compare customized copies manually. Update managed instructions to use `aif context` before planning. Change JSON consumers to `aif context ID --json`. Keep local instructions outside managed sections.
3. For each command or Go check create aif/rules/NAME/RULE.md. For skill checks retain the configured source. Start with YAML between --- lines containing name (the exact key) and description (actionable summary). Keep thresholds and events in YAML. Preserve implementation, scope, examples and exceptions. Resolve unbound rules with the owner.
4. Write aif/components/NAME/architecture.md for each configured component. Use the same name and description header. Inspect source and contracts for boundaries, incoming and outgoing adapters, routes, events, topics, storage, ownership, failure handling and ADR links. Include component conventions. Add a description header to aif/architecture.md. Keep global development conventions in overview.md. Never invent interfaces or approvals.
5. Check every original policy against its destination. Retire old rules.md files only after review. Keep unresolved files and stop for clarification. For open plans and issue solutions add an Architecture impact section with an ADR reference or a reason no decision is needed. Register architectural decisions using `aif adr add ID NAME`. Ask the human to approve ADRs and plans via `aif approve ID --by NAME --ref REFERENCE`. Preserve historical records.
6. Set factoryVersion to "0.0.2" in the candidate config. Run `aif validate`, `aif context`, scoped context, `aif check`, project tests and `aif migrations`. Verify pending migrations are empty and customized content survived. Keep the version change only after successful verification.
7. For rollback restore the saved config, documents, skills and previous binary together. Do not discard unrelated edits. Report remaining blockers and unverified checks.
