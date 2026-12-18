# Working on AI Factory

1. Read the [overview](aif/overview.md), [architecture](aif/architecture.md) and [development rules](aif/rules.md).
2. Check tracked work with `bin/aif status` and `bin/aif context ID --json`.
3. Refresh the CLI with `make build`.
4. Run `make test check` before handoff.

## Project conventions

- The Go rules in `aif/rules/` have their own module.
- Keep workflow decisions in the domain packages and agent instructions in `skills/`.
- Record human approval for architecture decisions.
