# AI Factory

**One terminal to follow every task across your Git worktrees.**

Run Codex or Claude Code in separate worktrees. Keep `aif status` open to see what’s moving, which branches still need merging and what needs your approval.

[Get started](#get-started) · [Download](https://github.com/dacalin/aif/releases/latest) · [Technical guide](docs/guide.md)

![Live aif status dashboard with three local branches. Invoices awaits plan approval, checkout has a failing unit test and search is in progress.](docs/images/aif-status.png)

*Example from three local worktrees. The dashboard refreshes every five seconds. Run `aif branches --pending` to include unmerged branches without a checkout.*

In this example, **invoices** needs your approval (red), **checkout** has a failing test (yellow) and **search** is still moving. You know where to step in without interrupting three agents for updates.

See how long each agent has spent in its current activity and how long the task has been open. Run `aif stats` to find slow checks and repeated failures across local worktrees.

## Give every agent the same rules

Define checks once in `aif/config.yaml`. Agents get feedback while they work, so you spend less time repeating the same review comments.

| Rule type | Example | When it helps |
| --- | --- | --- |
| `command` | Run `ruff check .` | Catch a Python lint error before the agent finishes a task. |
| [`go`](examples/domain-imports) | Prevent domain code from importing infrastructure | Catch an architectural dependency before committing. |
| [`skill`](aif/rules/documentation-consistency/SKILL.md) | Have an independent reviewer compare the API docs with the code | Spot an undocumented endpoint before closing the feature. |

Plans, decisions and review findings live alongside your code. A new agent can read `aif context` and pick up where the last session ended.

## Get started

[Install AIF](docs/guide.md#install-a-binary) with Git and Go 1.22 or later. In your repository, replace `main` with your integration branch.

```sh
aif init --agent both --base main --dry-run
aif init --agent both --base main
aif status
```

Choose `codex` or `claude` instead of `both` for a single client. Leave the dashboard running and try one of these prompts in your coding agent.

| Codex | Claude Code |
| --- | --- |
| `$aif-create-feature Add PDF invoices` | `/aif-create-feature Add PDF invoices` |

Review the proposed plan with your agent. [Configure your test commands](docs/guide.md#configure-tests-and-rules) and commit the setup before starting work in separate worktrees. You launch the agents. AIF tracks their work and checks the results.

## Technical reference

| I want to… | Read |
| --- | --- |
| Run two features in parallel | [Create a worktree](docs/guide.md#start-an-existing-plan-in-a-worktree) · [Monitor progress](docs/guide.md#worktrees-and-dashboard) |
| Take a feature from plan to review | [Walkthrough](docs/guide.md#work-through-a-feature) · [Decisions](docs/guide.md#record-decisions) · [Follow-up fixes](docs/guide.md#follow-up-corrections) |
| Enforce project standards | [Create rules](docs/guide.md#discover-and-create-rules) · [Coverage](docs/guide.md#require-unit-coverage-on-new-code) · [CI](docs/guide.md#checks-and-ci) |
| Configure independent review | [Reviewer assignment](docs/reviewer-assignment.md) · [Audit documentation](skills/aif-audit-docs/SKILL.md) |
| Maintain a project | [Upgrade](docs/guide.md#upgrade-an-existing-project) · [Recover an interrupted update](docs/guide.md#recover-an-interrupted-update) |
| Contribute to AIF | [Build from source](docs/guide.md#build-from-source) · [Architecture](aif/architecture.md) · [Roadmap](docs/ai-factory-plan.md) |
