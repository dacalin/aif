# AI Factory

This project builds the `aif` CLI and uses it to track changes. The executable starts at [cmd/aif/main.go](../cmd/aif/main.go). An agent follows the installed [skills](../skills/), calls the CLI and edits project files. There is no model client or background coordinator.

| Area | Source | Responsibility |
| --- | --- | --- |
| Workflow | [workflow](../internal/workflow/), [decisions](../internal/decisions/) | Work items, dependencies, test evidence and ADR approval |
| Storage | [documents](../internal/documents/), [templates](../templates/) | Markdown headers, project scaffolding, recoverable saves |
| Checks | [rules](../internal/rules/), [config](../internal/config/) | Rule selection, execution, evidence and configuration |
| User interface | [cli](../internal/cli/), [output](../internal/output/) | Invocation state, coordination and reports |
| Git | [git](../internal/git/), [worktree](../internal/worktree/) | Changed paths, source fingerprints and combined status |

Resolve material questions with the user before submitting a feature or issue plan for approval. See [planning questions](../docs/guide.md#resolve-planning-questions-003).

## Before handoff

- Run `make test check` before handoff.
- Inspect the active work with `bin/aif status --json`.
- Read [architecture](architecture.md), the rules in `bin/aif context` and the component notes before editing.

## Development conventions

- Keep external side effects in adapters. The entry point may expose the linker-supplied build version.
- Review template changes with both new projects and existing checkouts.
- Preserve locally edited skills and historical decisions.
- Keep rules and templates usable offline after dependencies are installed.

## Independent review

The host delegates a single independent reviewer per round before closing work. See the [review workflow](../docs/guide.md#independent-review-004).

Use the ordered list returned by `aif review PARENT --prepare`. The [reviewer contract](../docs/reviewer-assignment.md) covers four required checks including documentation consistency, component-specific rules and ADR supersession. Use [aif-audit-docs](../skills/aif-audit-docs/SKILL.md) for a read-only project-wide audit.

See [branches and worktrees](../docs/guide.md#worktrees-and-dashboard) for pending Git merges across all local branches, including branches without checkouts. Workflow completion alone does not establish integration.

Use `aif status` for current activity and elapsed time and `aif stats [ID]` for local timing history. Workflow commands report tests and checks automatically. Agents declare external phases with `aif activity ID reviewing --detail "Domain consistency"` and end them with `aif activity ID end`. Activity never supplies test or review evidence.
