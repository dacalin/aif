---
name: aif-create-rule
description: Turn a specific project policy or a selected recommendation into an AI Factory command, Go or skill rule. Recommend an implementation and obtain confirmation before editing.
---

# Create a project rule

## Step 1. Check existing coverage

- **Start read-only.** Read `aif context`.
- Read `aif/config.yaml`, relevant rules and component docs, and inspect the code, tests and tooling that demonstrate the policy.
- Use `aif check --list` to see current rules.
- Look for an equivalent rule, missing binding or missing event before adding a new rule. Clarify only uncertainties that would change the proposal.

## Step 2. Choose the enforcement mechanism

- `command` when an available executable can enforce the policy reliably, such as a configured linter, formatter in check mode or type checker. Verify its actual flags and exit behavior.
- `go` when the policy has an objective pass/fail test specific to the repository that existing tools cannot express. Examples include disallowed layer dependencies or one entity per module. Prefer structured parsing.
- `skill` when deciding requires contextual judgment. Examples include reviewing whether a migration plan covers recovery or whether a design accounts for concurrent requests. Keep mechanically testable parts in commands or Go.

Respect an explicitly requested type. Explain any mismatch and offer alternatives. Split mixed requirements into separately selectable rules. If coverage is already sufficient, explain where and stop.

## Step 3. Present the proposal

Keep each proposal short and cover these points.

- **Policy** — Give the rule name, policy, evidence with paths and a passing and failing example.
- **Implementation** — Explain the recommended type, exact command or implementation outline, files to change and prerequisites.
- **Documentation** — For command and Go rules, include the proposed `aif/rules/NAME/RULE.md` file and summary.
- **Skill assignment** — On 0.0.7 and later choose `reviewer: implementer` (ordinary default) or `reviewer: independent` with only `events: [before_close]`. Bind globally or by component. Explain who reviews and whether failure blocks. Command and Go checks omit reviewer. Keep the four built-in independent checks required and global. Older projects retain their version's review rules.
- **Configuration** — Show the proposed YAML, including the binding, events and required or advisory status. Explain how a required rule affects completion.

## Step 4. Confirm before writing

Ask the user which proposals to create, change or skip.

**Stop and wait for explicit confirmation before writing files, installing tools, changing configuration or running proposed checks.**

A request to create a rule or a preference for a type alone does not approve the details. Count explicit approval of the same complete proposal earlier in this conversation once. If the scope, dependencies or enforcement change, confirm the changed details. Preserve declined and unselected items untouched.

## Step 5. Implement only confirmed changes

- Use a unique rule key under `rules` in `aif/config.yaml`. Set `type`, `events` and `required`.
- Bind the key in `global` or the relevant `components.<name>.rules` lists. Reuse definitions across components. Bindings select rules, so ensure the check itself respects the intended file scope.
- Preserve unrelated YAML, comments and local edits.
- For every command and Go rule create `aif/rules/NAME/RULE.md` with YAML front matter containing the exact name and an actionable description. Keep parameters in YAML.
- Skills use their existing source header. Do not create rules.md.

Supported events are `plan_ready`, `task_start`, `task_finish`, `pre_commit`, `integration`, `before_close` and `ci`. Prefer cheap deterministic checks for pre-commit. Review skills need an active agent and work item evidence. The CLI does not launch a model.

### `command`

Set `argv` to a list of executable and arguments, run from the project root without shell expansion. Use `expectEmptyStdout: true` only when any stdout indicates a violation. Avoid auto-fixes.

### `go`

Set `package: ./aif/rules/NAME`. Create a Go `main` package there in the existing rules module. The binary runs from the project root and receives JSON on stdin with version, event, id, components and paths. Handle manual runs and empty path lists. Report file, line, reason and remedy. Exit nonzero on violations and execution errors. Add passing, failing and malformed fixtures. Run `go test ./NAME` from `aif/rules`.

### `skill`

Set `source: aif/rules/NAME/SKILL.md`. Write a rubric with name and description front matter, scope, evidence to inspect, pass/fail criteria, examples and how to report uncertainty. Use `aif-review` for implementer verdicts and `aif-integrate` for independent reports. Never manufacture evidence to test the rule.

## Step 6. Verify and report results

- Run `aif validate` and `aif check --list`.
- Verify binding and trigger selection with `aif check --event EVENT --task ID --explain` using an applicable item, or inspect the binding directly if no matching context exists.
- Test programmatic rules with `aif check --rule NAME` and isolated positive and negative examples.
- For skills use `aif check --rule NAME --explain` and exercise the rubric on examples without recording a verdict.
- Report changed files, results, existing violations and anything unverified.
