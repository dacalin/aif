# Development rules

Run `make test check` from the repository root. [config.yaml](config.yaml) binds the checks. The release workflow runs them before packaging. The three component bindings allow targeted checks. Repeated rule names run once.

| Rule | Purpose |
| --- | --- |
| `format` | Require `gofmt` across application, examples, embedded resources and local Go rules. |
| `vet` | Run `go vet` on the main module. |
| `architecture` | Parse Go declarations and imports to enforce package boundaries, one runner per file, embedded Markdown templates and invocation-local state. |
| `contracts` | Check legacy document round trips, skill names and headers, upgrade safety, named checklists and versioned CLI JSON. |
| `policy-tests` | Test local Go rules in their own module with valid and invalid source. |
| `cyclomatic-complexity` | Limit each Go function, method and function literal to the inclusive maximum set by `--max` in `aif/config.yaml`. |

## Cyclomatic complexity

The required check scans `cmd`, `internal`, `skills`, `templates`, `examples` and `aif/rules` on task finish, pre-commit, CI and before close. It skips generated Go files, `*_test.go` files and directories named `testdata`, `fixtures` or `vendor`.

Each function starts at 1. Add 1 for each `if` (including `else if`), loop (including `range`), non-default switch or select case, `&&` and `||`. Each closure has its own score. A case with multiple values counts once.

Set `--max` to a positive integer in the rule's `argv` list. This project sets `--max=12`, so 12 passes and 13 fails. Omitting the flag uses the checker default of 10. Run `bin/aif check --rule cyclomatic-complexity` to see violations across the repository.

## Development conventions

- Keep external side effects in adapters. The entry point may expose the linker-supplied build version.
- Review template changes with both new projects and existing checkouts.
- Preserve locally edited skills and historical decisions.
- Keep rules and templates usable offline after dependencies are installed.
