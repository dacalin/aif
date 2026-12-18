# AI Factory

This project builds the `aif` CLI and uses it to track changes. The executable starts at [cmd/aif/main.go](../cmd/aif/main.go). An agent follows the installed [skills](../skills/), calls the CLI and edits project files. There is no model client or background coordinator.

| Area | Source | Responsibility |
| --- | --- | --- |
| Workflow | [workflow](../internal/workflow/), [decisions](../internal/decisions/) | Work items, dependencies, test evidence and ADR approval |
| Storage | [documents](../internal/documents/), [templates](../templates/) | Markdown headers, project scaffolding, recoverable saves |
| Checks | [rules](../internal/rules/), [config](../internal/config/) | Rule selection, execution, evidence and configuration |
| User interface | [cli](../internal/cli/), [output](../internal/output/) | Invocation state, coordination and reports |
| Git | [git](../internal/git/), [worktree](../internal/worktree/) | Changed paths, source fingerprints and combined status |

## Before handoff

- Run `make test check` before handoff.
- Inspect the active work with `bin/aif status`.
- Read [architecture](architecture.md), [rules](rules.md) and the component notes before editing.
