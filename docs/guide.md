# AI Factory technical guide

[Back to the README](../README.md)

The `aif` CLI manages features, issues, decisions and project checks in your repository. Your coding agent follows an installed skill and calls the CLI. You can also use the commands directly. The CLI never launches an agent or calls a model.

## Contents

- [Installation](#install-a-binary) · [Project setup](#set-up-a-consumer-repository) · [Upgrades](#upgrade-an-existing-project)
- [Project context](#read-project-context) · [Test and rule configuration](#configure-tests-and-rules) · [Coverage](#require-unit-coverage-on-new-code)
- [Feature walkthrough](#work-through-a-feature) · [Decisions](#record-decisions) · [Independent review](#independent-review-004) · [Follow-up fixes](#follow-up-corrections)
- [Start a worktree](#start-an-existing-plan-in-a-worktree) · [Live dashboard](#worktrees-and-dashboard)
- [Agent skills](#skill-templates) · [Create rules](#discover-and-create-rules) · [Checks and CI](#checks-and-ci) · [Results and timeouts](#check-results-and-execution-limits)
- [Recovery](#recover-an-interrupted-update) · [Current limits](#current-limits) · [Development](#developing-ai-factory) · [Build from source](#build-from-source)

## Install a binary

AI Factory runs on Linux, macOS and Windows, on x86-64 and ARM64. Install [Go 1.22 or later](https://go.dev/dl/) and [Git](https://git-scm.com/downloads) first.

The CLI compiles repository-defined Go checks locally. The installers verify both dependencies, detect the OS and CPU, verify the binary against `SHA256SUMS`, then run `aif --version` before replacing the installed file. They never install dependencies or edit your shell profile.

### Install from a local bundle

Use a trusted release bundle containing the installer, `SHA256SUMS` and your platform binary. From the directory containing those files, run the following on Linux, macOS or Git Bash.

```sh
sh install.sh
export PATH="$HOME/.local/bin:$PATH"
aif --version
```

On native Windows use PowerShell.

```powershell
.\install.ps1
$env:Path = "$HOME\.local\bin;$env:Path"
aif --version
```

Add the same directory to your persistent `PATH` to use it in new terminals. Set `AIF_INSTALL_DIR` to change the destination. The default is `~/.local/bin`. On Windows the binary is named `aif.exe`. Re-run the installer to upgrade.

### Download from GitHub

Download the installer for your platform from [GitHub Releases](https://github.com/dacalin/aif/releases/latest). Run it from the download directory. The installer defaults to the latest published release. Set `AIF_VERSION` to an exact tag to pin a release.

```sh
AIF_REPO=dacalin/aif sh install.sh
```

```powershell
$env:AIF_REPO = 'dacalin/aif'
.\install.ps1
```

For offline installation set `AIF_DIST_DIR` to a local bundle. It takes precedence over GitHub downloads. Without either setting, the installer looks next to itself and in the adjacent `dist/` subdirectory.

## Set up a consumer repository

Run from the root of a trusted project. Replace `dev` with your integration branch. Use `origin/dev` to compare with its last fetched remote state. Only interactive `aif status --fetch` requests a remote update.

```sh
aif init --agent both --base dev --dry-run
aif init --agent both --base dev
```

Choose `codex` (default), `claude`, `both`, or `none`. Initialization adds missing files and a short marked instruction block for the selected clients. Review and commit the setup before creating linked worktrees. Run `aif update --agent both --dry-run` to preview skill updates. Existing locally modified skills are preserved.

| Agent | Plan a feature | Start work |
| --- | --- | --- |
| Codex | `$aif-create-feature Order retry` | `$aif-implement ID` |
| Claude Code | `/aif-create-feature Order retry` | `/aif-implement ID` |

### Read project context

Run `aif context` before planning. It prints Markdown with the overview, architecture summaries, effective rule arguments and events, test configuration and accepted ADRs. Use `--json` for machine-readable output, including callers that previously used bare `aif context ID` for JSON.

In Markdown, `<document path="aif/overview.md" type="overview" mode="full">` and `</document>` mark the source boundaries. The mode is `summary` or `full`. Headings inside the tags belong to that file. Literal document tags in the source use `&lt;` for the opening angle bracket. These markers help readers distinguish sources in plain text. Markdown viewers can still include embedded headings in their outline.

```sh
aif context --component orders
aif context --rule lint
aif context --full
aif context "$id" --json
```

Component scope combines global rules with the component bindings. Item scope includes the parent plan or investigation, solution, selected task, related records and dependencies. Use `--full` for full documents or `--rule NAME` for one complete policy. Context does not execute checks. Keep secrets out of configuration and documents.

### Upgrade an existing project

Run `aif migrations` for embedded instructions or `aif migrations --json` for the pending guides in order. A missing factoryVersion denotes 0.0.1. The schema version stays at 1. Preview skill upgrades with `aif update --agent both --dry-run` and update your selected clients to install [aif-migrate](../skills/aif-migrate/SKILL.md). Ask the agent to run that skill. It reviews customizations, shows a migration plan and waits for approval. Updating skills alone leaves the project version unchanged. The [0.0.2 guide](../migrations/v0.0.2/MIGRATION.md) covers legacy rules, approvals, verification and rollback. The [0.0.3 guide](../migrations/v0.0.3/MIGRATION.md) covers planning questions and submission. The [0.0.4 guide](../migrations/v0.0.4/MIGRATION.md) adds the independent reviewer and its rubrics. The [0.0.5 guide](../migrations/v0.0.5/MIGRATION.md) checks existing installations, including agent instructions that `aif update` leaves untouched. The [0.0.6 guide](../migrations/v0.0.6/MIGRATION.md) adds follow-up tracking and prevention analysis. The [0.0.7 guide](../migrations/v0.0.7/MIGRATION.md) adds review assignments, documentation checks and ADR replacement. The [0.0.8 guide](../migrations/v0.0.8/MIGRATION.md) covers branch reporting.

For every release, copy [the migration template](../migrations/TEMPLATE.md) to `migrations/vX.Y.Z/MIGRATION.md`, even for a no-op upgrade. An agent must be able to migrate using the new binary and the consumer checkout alone. Include concrete merge instructions, observable success and failure cases, and recovery steps. Update `migrations.Current`, the scaffold and this project's marker together. Test the complete upgrade chain before tagging. Changes to an older guide reach new binaries only. Already migrated projects need a follow-up guide for any missed actions.

### Configure tests and rules

Edit `aif/config.yaml` to match your project. The following example assumes Python tests and the example Go rule copied from [examples/domain-imports](../examples/domain-imports) into the consuming project's `aif/rules/domain-imports/`. The rule inspects Go files in domain directories. Omit the rule in a Python-only project or replace it with a parser for the target language.

```yaml
version: 1
factoryVersion: "0.0.8"
reviewMaxRounds: 7
git:
  base: dev
tests:
  unit: [python, -m, pytest, tests/unit]
  integration: [python, -m, pytest, tests/integration]
global: [integration-test-quality, unit-test-quality, plan-compliance, documentation-consistency]
rules:
  integration-test-quality: {type: skill, reviewer: independent, source: aif/rules/integration-test-quality/SKILL.md, required: true, events: [before_close]}
  unit-test-quality: {type: skill, reviewer: independent, source: aif/rules/unit-test-quality/SKILL.md, required: true, events: [before_close]}
  documentation-consistency: {type: skill, reviewer: independent, source: aif/rules/documentation-consistency/SKILL.md, required: true, events: [before_close]}
  plan-compliance: {type: skill, reviewer: independent, source: aif/rules/plan-compliance/SKILL.md, required: true, events: [before_close]}
  domain-imports:
    type: go
    package: ./aif/rules/domain-imports
    events: [task_finish, pre_commit, ci]
    required: true
  lint:
    type: command
    argv: [ruff, check, .]
    events: [task_finish, ci]
    required: true
components:
  orders:
    paths: [services/orders/**]
    rules: [domain-imports]
  billing:
    paths: [services/billing/**]
    rules: [domain-imports, lint]
```

For each configured component copy `aif/components/TEMPLATE.md` to `aif/components/NAME/architecture.md`. Set the exact name and summarize the responsibility and contracts. Document applicable adapters, APIs, events, topics, persistence, consistency, security and ADR links. Keep a project architecture header with name `architecture`.

Every command and Go rule needs `aif/rules/NAME/RULE.md`. A short rule can consist entirely of the following header. A skill uses its configured source with a matching header and review instructions.

```markdown
---
name: lint
description: Check Python source with Ruff and resolve reported violations.
---
```

Bind every rule globally or to a component. Keep configurable limits in YAML. Run `aif validate` after editing bindings or documents.

## Work through a feature

Use [`aif-implement`](../skills/aif-implement/SKILL.md) with a feature or issue ID to work through the whole item. Give it a task ID to stop after that task. The terminal command `aif start` selects work and updates status. The agent writes the code and tests.

| When | Agent action | What the CLI enforces |
| --- | --- | --- |
| Start a task | Read the plan and run `aif start ID` | Dependencies, plan and ADR approval and applicable start checks |
| Implement | Change the code, then write focused unit tests | The agent is responsible for test quality |
| Test | Run `aif test unit TASK` | Unit suite and configured new-code coverage minimum |
| Finish | Run `aif finish TASK` | Current unit evidence and required `task_finish` checks |
| All tasks are done | Write integration tests, then run `aif test integration PARENT` | Task completion, integration checks, configured coverage recheck and integration suite |
| Integration passes | Reconcile documentation and complete the checklist, then delegate one read-only reviewer through aif-integrate | All applicable independent verdicts and a maximum number of rounds |
| Close | Verify the report and run `aif close PARENT` | Current integration evidence, documentation checklist and required `before_close` checks |

### Create the plan and tasks

The agent skill `aif-create-feature` writes the plan and creates tasks. If you use the terminal directly, fill in `plan.md` and add the tasks yourself.

```sh
aif new feature "Order retry" --components orders
# Substitute the printed ID throughout.
id=F-order-retry-mz1
# Discuss the plan, write it and complete Architecture impact first.
aif plan submit "$id"
# The human reviewer supplies their name and actual review reference.
aif approve "$id" --by "$reviewer" --ref "$review"
aif task add "$id" "Define retry contract"
aif task add "$id" "Handle duplicate orders" --after "$id/T-001"
aif context "$id" --json
aif list --kind task --ready
aif start "$id"
```

### Record decisions

Show the proposed scope, exclusions, design, risks, acceptance examples and tests to the user. Clarify material uncertainties before implementation. In the Architecture impact section of a feature plan or issue solution, cite each approved ADR for this work or write `None: REASON` with a concrete explanation.

Projects from 0.0.2 onward require recorded approval of the parent before implementation. Scope edits to the plan, investigation or issue solution invalidate that approval. The documentation impact checklist is completed during integration and excluded from the plan digest. Existing archived work remains readable. Reviews are repository evidence and depend on human review of the proposed change.

- For a defect use `aif new issue NAME` and fill in the investigation and solution.
- Use `aif decision add "$id" NAME --routine` for local technical choices that require no human input on 0.0.3. These notes do not affect approval.
- Create an architecture decision with `aif adr add "$id" NAME`.
- A human records approval with `aif approve ADR-ID --by NAME --ref REVIEW-URL`. Changed decision text invalidates the approval. Use a relative Markdown link to the ADR file in the project or affected component architecture. Keep alternatives and rationale in the ADR.

### Resolve planning questions (0.0.3)

Features and issues begin in **Planning**. Register a question whenever the answer affects requirements, scope or a meaningful trade-off. The entire item enters **Waiting Decision**. The live dashboard highlights the parent in red and lists pending IDs.

```sh
aif decision add "$id" "Should retries include payment failures?"
aif decision list "$id" --pending
# Document context, alternatives, recommendation and consequences.
# Substitute the actual answer, respondent and reference.
aif decision resolve "$id/D-001" --answer "$answer" --by "$respondent" --ref "$source"
aif decision list "$id" --json
```

The default resolution is `Accepted`. Use `--status Rejected` with a documented resolution, or `--status Superseded --replacement "$id/D-002"` with a reason. The replacement must be another question on the same item. Unresolved replacements block the original. AIF records the answer in the Decision section with reviewer, reference and time in the header. References are free text. The CLI cannot authenticate the respondent or judge the answer.

After all answers are recorded, update the plan in **Planning**. Run `aif plan submit "$id"` to enter **Waiting Approval**. A human approves the exact submission with `aif approve`. New work then enters **TODO**. If work had already started, approval restores the phase derived from its tasks. A submission replaces earlier approval. Changes to a question or answer require recording the resolution again. A new question pauses all tasks until the plan is resubmitted and approved. The gate covers direct task starts, worktrees, tests, finish and close.

### Test and finish each task

After implementing the first task and writing its unit tests, run the following.

```sh
aif test unit "$id/T-001"
aif finish "$id/T-001"
aif start "$id/T-002"
# Implement the second task and write its unit tests.
aif test unit "$id/T-002"
aif finish "$id/T-002"
```

### Integrate and close

Create integration tests from the acceptance criteria, then run them.

```sh
aif test integration "$id"
# Complete documentation and the checklist. Rerun integration after code or docs changes.
aif review "$id" --prepare
# Send the preparation JSON to one independent reviewer and save its reply outside the checkout.
aif review "$id" --report "$report_file"
aif check --event before_close --task "$id"
aif close "$id"
aif validate
```

After a failed suite, diagnose it and repeat the test command. Use `aif reopen "$id/T-001" --reason "Regression"` to invalidate dependent tasks and return archived work to `open/`. For a single new task the agent stops after completion. For a parent or a reopened correction, it continues through integration once all tasks are done.

### Independent review (0.0.4)

**0.0.7** adds [configurable skill reviewers and documentation consistency](reviewer-assignment.md). Existing projects on 0.0.4–0.0.6 retain the three original checks until [migration](../migrations/v0.0.7/MIGRATION.md).

New projects require one fresh, read-only subagent per round. [aif-integrate](../skills/aif-integrate/SKILL.md) coordinates the host. [aif-reviewer](../skills/aif-reviewer/SKILL.md) specifies the JSON response. Codex or Claude Code launches the subagent. AIF validates evidence and freshness, but cannot authenticate the reviewer or start a model. Without delegation, leave review pending.

After integration passes, **Pending Review** appears on the dashboard. The reviewer checks integration tests first, unit tests second, then maps the approved plan and decisions to implementation and tests. From 0.0.7 the fourth required check compares documentation with the actual system. All four run at `before_close` after integration. Scoped independent skills follow in the same report. Individual `--verdict` submissions cannot satisfy them. Use `--report -` to read JSON from stdin. Never put temporary reports in the checkout because that changes the reviewed source.

A saved report is available under `reviews/review-001.md` in the item directory and in `aif context ID --full`. Recording it does not mean it passed. Critical, Major and Minor findings on required rules cause **Changes Requested**. Return them to the implementer, reopen affected tasks, correct and retest, then delegate a new round. Suggestions and advisory checks do not block closure. Missing evidence on required checks stays pending. Changed source, work records or rubrics invalidate prior evidence.

Each recorded report consumes one round, including pending reports. Seven rounds per item are allowed by default. A seventh pass can close. Otherwise escalate with the unresolved findings. Reopening or retesting preserves history. Only the owner should authorize a higher `reviewMaxRounds` in configuration. Rerun integration after configuration changes.

### Documentation and ADRs

After integration, reconcile the component registry, complete affected guides, summaries, examples and current decisions before preparing review. A missing consumer guide in an affected component blocks closure. Report unrelated historical debt as a suggestion. Use `$aif-audit-docs` or `/aif-audit-docs` for a separate read-only full audit.

To replace an architecture decision, obtain human approval for the replacement and use `aif adr supersede OLD --by NEW`. Both IDs must be distinct accepted ADRs with valid approvals. Update architecture links. Verify the reciprocal links with `aif context OLD --full` and `aif context NEW --full`. The default context includes current approved decisions. Superseded records remain available by ID.

## Require unit coverage on new code

Enable the optional coverage policy in `aif/config.yaml`. The example sets **80%** as the minimum for added or modified executable lines in Python source files. Choose a whole percentage from 1 to 100. This example assumes `uv`, `pytest` and `pytest-cov` with LCOV support.

```yaml
git:
  base: origin/main
coverage:
  minimum: 80
  include: ["src/**/*.py"]
  exclude: ["src/generated/**", "src/**/test_*.py"]
tests:
  unit: [uv, run, pytest, tests/unit, --cov=src, "--cov-report=lcov:{coverage}"]
  integration: [uv, run, pytest, tests/integration]
```

- **Report** — `aif` replaces `{coverage}` with a fresh temporary filename. Use any unit runner that can write LCOV there. Include unexecuted files and lines. Use absolute or repository-relative source paths and ignore generated artifacts such as `.coverage` in Git.
- **Scope** — Set `git.base` to the integration branch and work on a separate branch. The comparison starts at the merge base with `HEAD` and includes committed, staged, unstaged and untracked changes. Patterns use repository-relative paths with `**` matching zero or more directories.
- **Threshold** — Across the whole diff, divide covered new lines by all new executable lines reported by LCOV. Unchanged lines do not count. No new executable lines means the threshold is inapplicable. A missing report, missing changed source file or missing line data fails the run.
- **Evidence** — A failed threshold moves the task to `Fixing Tests`. Add tests and rerun `aif test unit TASK`. A successful run records `UnitCoverage` in the task header. At integration, the CLI reruns the unit suite with fresh coverage before the integration suite, so integration hits cannot inflate the unit percentage.
- **Limits** — The policy relies on the configured reporter to identify executable lines. Coverage alone cannot establish that assertions are meaningful. Without a `coverage` block, only the configured suites and rules apply. A standalone `aif check` does not run the test suites.

## Start an existing plan in a worktree

After creating the feature and adding tasks, run this from the planning checkout.

```sh
aif start F-order-retry-mz1 --worktree
cd ../F-order-retry-mz1
aif status --current
```

The command creates a sibling checkout and branch named after the feature or issue. It uses the configured integration base, falls back to `HEAD` when no base resolves by default, and accepts an explicit `--base HEAD`. The chosen commit must contain `aif/config.yaml`.

The selected item's Markdown records and linked ADRs carry over even if uncommitted. Other local edits stay behind. The original plan stays in place. Continue editing in the printed worktree and commit the copied records there.

The first ready task starts in that checkout. To choose a task, use `aif start F-order-retry-mz1/T-002 --worktree`. Repeating either command reuses the checkout on the item branch and preserves its progress. It does not recopy later edits from the planning checkout. With `--json`, read `document.Worktree` and `document.Branch`. The CLI cannot change the caller's working directory or move an active agent session.

## Worktrees and dashboard

### Activity and timing history

The live panel shows **elapsed / total** in local wall time. The first clock measures the current phase. The second runs from task start or parent creation until completion, including waits. After a successful handoff the source clock freezes and the linked parent retains the original start. Reopening completed work starts a new clock and retains earlier phase measurements. Unknown times display as `?` and use -1 milliseconds in JSON. A five-second refresh can miss a short phase, but completed samples remain in history.

```text
ID              ACTIVITY         TASKS  BRANCH    ELAPSED / TOTAL  NOTES / NAME
F-api/T-004     Running Checks   3/4    api       1m43s / 18m22s   23/35 mypy, vet
F-orders/T-001  Reviewing        0/1    orders    2m15s / 12m34s   Domain consistency
```

AIF observes workflow checks and test commands directly. **Tests Passed** means the suite finished successfully. **Running Checks** includes completed/selected counts and active rules, including parallel workers. **Fixing Checks** means a required result was missing or failed. Start checks are visible even while the task is TODO. Its total remains unknown until start succeeds. Check batches include skill evidence validation, whose duration is separate from the actual review. `aif finish TASK` prints wall time and up to three slowest checks. Standalone check queries do not change activity.

Use `aif activity ID planning|implementing|documenting|reviewing` to declare work outside CLI commands. For example, run `aif activity TASK reviewing --detail "Domain consistency"`. Use brief, non-sensitive labels up to 80 characters. End with `aif activity ID end` or let the next workflow operation replace the declaration. Only the coordinator declares an independent review when delegating. Pending Review alone says nothing about whether a reviewer is running. Declared activity expires after 30 minutes and command observations after two hours. Refresh a long declaration while working. Interrupted observations are excluded from duration samples.

`aif status --json` keeps workflow labels in items and adds activities with source, phase, detail, elapsed_ms, total_ms, completed, selected and active. Use `--current` to restrict the view. `aif list` continues to show persisted state. Unit Testing remains the eligibility state after a successful test until finish.

`aif stats [ID] [--json]` reads local history across worktrees. A parent filter includes its tasks. Items show the current clocks, incomplete count and completed phase attempts, including waiting states. Rules aggregate completed batches across the selection, with counts, failures and total, integer mean and maximum milliseconds. Parallel durations overlap. Use Running Checks wall time for elapsed time. History measures observations, not active labor. No historical timing is inferred for pre-upgrade work.

The CLI keeps private JSON files per checkout path and ID under `aif-timings` in the Git common directory. History survives linked checkout removal, stays local to the clone and is retained until manually removed. Treat stored paths and labels as local data. Stop writers and back up that directory before moving it aside to reset or recover corrupt timing data. Missing or unwritable Git metadata can prevent timing collection. Normal workflow commands remain usable and activity never grants approval or changes test evidence.

```sh
aif stats
aif new feature "Order retry" --worktree
aif status
aif status --include-merged
aif status --current
aif list --all-worktrees --component orders --json
```

In an interactive terminal, `aif status` refreshes every five seconds. Press **Ctrl+C** to return to the shell. Restart any open dashboards after upgrading the CLI so they read the new configuration with the updated executable. The header shows overall task progress and the number of alerts. **Features & issues** shows open parents from planning until closure, even when every task is done. It shows progress and the latest recorded activity. Integration is ready after the last task, in progress while the checkout marks that parent as running, and has no recorded result if a pending run lost its marker. Pending Review covers both waiting and active review because delegation is external. Round numbers use the configured limit. A passed review stays visible until closure. These rows do not count as tasks.

**Branches & worktrees** shows local heads (even without a checkout) and detached checkouts against `git.base` or `--base REF`. Remote-only branches are excluded. The dashboard hides clean merged rows unless you use `--include-merged`, keeps cleanup candidates visible and limits rows on small screens. Use `--current` to omit the inventory. Task filters do not narrow it.

- `aif branches` lists all entries. Add `--json` for branch, head, worktree, status, ahead, behind, local, pending and merged fields. Status JSON also includes branches and a pending count when inventory is available. Unknown distances use -1.
- `aif branches --pending` selects rows with commits ahead of the base except possible equivalent merges. Green **Ready to merge** indicates a changed, completed AIF parent with recorded integration and independent acceptance. Check for later changes before merging. **In progress** indicates open work. Blue **Pending merge** needs manual assessment.
- Orange **Diverged** indicates commits on both sides. Git previews the merge with `git merge-tree --write-tree`. Red **Conflicts** indicates a conflicting preview or unmerged index. **Unknown** means evidence is unavailable. Orange **Possibly merged** means the preview produces the base tree, as can happen after a squash. Verify it manually.
- `aif branches --merged` selects heads reachable from the base, even with local edits. Check LOCAL for dirtiness. Yellow **Uncommitted** highlights local changes. `aif branches --cleanup` selects clean integrated linked checkouts excluding locked, detached and base branches. AIF never merges or removes them.

By default comparisons use local refs. With a remote-tracking base such as `origin/main`, interactive `aif status --fetch` fetches just that branch at startup and every five minutes. A failure shows a warning and leaves local comparisons available. Redirected output, JSON and `--current` reject this flag.

**Open tasks** lists unfinished tasks with alerts at the top. **Done tasks** shows up to ten matching tasks, newest completion first. Each table shows its last successful refresh time in local time. Parent alerts appear in the parent table. Other notices, including worktree conflicts, appear above the tables.

`aif finish` records a UTC `CompletedAt` timestamp. Reopening a task clears it for that task and its reopened dependents. For older tasks, status estimates completion order from file modification times when available. Ties use task ID. If a refresh fails, the last view stays visible with a stale warning until a read succeeds.

- **Yellow** marks failed unit or integration tests.
- **Red** marks pending or stale ADR approvals, tasks blocked on those approvals, conflicting or deleted records, inaccessible worktrees and unknown ancestry. Red takes priority over yellow.
- Ordinary dependency waits and local edits keep the default background. Set `NO_COLOR=1` for text labels without colored backgrounds.

If the screen is too small, use `aif status ID` to focus on one item or `aif list --all-worktrees` to see the full list. For a single snapshot, use `aif status --json` or redirect output with `aif status > status.txt`. Piped output, dumb terminals and `aif list` also return immediately.

Worktree creation uses the committed base, creates a sibling checkout and prints its path. Open the agent there to implement the work. The dashboard compares each local checkout to its merge base and shows divergent records as conflicts. Inspect unconfirmed branches manually, especially after squash merges. Remove a linked checkout with `git worktree remove PATH` only after verifying integration and checking for local changes.

## Follow-up corrections

Ask for a correction in plain language. The agent checks the original task and approved scope before editing, even for one line. For example, a missed lint violation in completed work can reopen the original task with `aif reopen ID/T-001 --reason "Fix missed Ruff B008 violation"`. The agent retests affected tasks, revisits documentation and repeats integration and independent review once all tasks are done. New requirements go through planning and approval. Questions alone need no task.

The agent records the cause, possible prevention and outcome in the task. It may recommend a change to an existing check, documentation or agent instructions. Applying that recommendation requires separate approval. This workflow relies on agent instructions. Git and CI do not automatically block untracked edits.

## Skill templates

The implementation skill was renamed from `aif-start` to `aif-implement`. Run `aif update --agent both --dry-run` to preview the migration. On update, the CLI retires unchanged managed copies of the old skill and preserves customized copies.

The built-in skills live in [skills/](../skills/). Each `skills/aif-<name>/SKILL.md` is the complete file installed for Codex and Claude Code, including its YAML header. Edit the Markdown directly and run `make build test` to embed changes in the standalone binary. In a consumer repository, preview changes with `aif update --agent both --dry-run` and apply them with `aif update --agent both`. Locally edited templates are preserved.

## Discover and create rules

Use the following skills in an agent session. Existing projects can preview the new templates with `aif update --agent both --dry-run` and install them with `aif update --agent both`. Choose `codex` or `claude` instead for a single client.

| Intent | Codex | Claude Code |
| --- | --- | --- |
| Audit documentation across the repository | `$aif-audit-docs` | `/aif-audit-docs` |
| Analyze a user correction | `$aif-learn` | `/aif-learn` |
| Identify missing checks from repository evidence | `$aif-suggest-rules` | `/aif-suggest-rules` |
| Turn a policy or selected suggestion into a rule | `$aif-create-rule` | `/aif-create-rule` |
| Request a review rubric specifically | `$aif-create-review` | `/aif-create-review` |

For example, ask `$aif-suggest-rules Inspect the wallets component and our CI coverage`. The agent reads source, tests, configuration and existing checks. It ranks gaps with file references, explains risks and proposes bindings. It leaves the repository unchanged. Selecting a suggestion starts the proposal stage.

You can also ask directly, for example `$aif-create-rule Prevent domain code from importing database adapters`. The agent checks for existing coverage and recommends a mechanism.

| Type | When to use it | Example |
| --- | --- | --- |
| `command` | An installed tool already provides a reliable check | Ruff in check mode |
| `go` | A project-specific policy has a deterministic test | Inspect imports against allowed layer dependencies |
| `skill` | A reviewer needs to evaluate context and evidence | Assess whether a recovery plan covers realistic failure modes |

The creation skill shows the proposed YAML, scope, triggers, required status, implementation and examples. It waits for explicit user confirmation before changing files or running the proposed checks. This is an instruction for the active agent. The CLI does not enforce approval of direct file edits.

## Checks and CI

Run `aif check` to execute global and component-bound Go and command rules once each against the working tree, even when Git has no changes.

Commands run first, followed by Go checks and any requested skill reviews. Each row gives the name, type and status. Failed checks include diagnostics underneath. The final line summarizes the run. Manual checks ignore event filters and send `manual` as the event. Explicit events still use their configured triggers and scope.

```sh
aif check --list                 # Show configured rules without running them
aif check --component orders     # Only rules bound to orders
aif check --rule domain-imports  # Run one named rule
aif check --all --task "$id"     # Include skill review evidence for this item
aif check --explain              # Preview the default selection
```

A required skill without matching evidence reports a pending review. Use `--all --explain` to preview the full selection without checking evidence. Use `--json` for machine-readable output.

Run project code only in trusted workspaces or isolated CI. Commands run from the project root without a shell. Go checks are built using Go's build cache. Each check receives JSON on stdin containing `version`, `event`, `id`, `components` and `paths`. Print findings to stdout and exit nonzero on failure. Use `expectEmptyStdout: true` for commands such as `gofmt -l .`.

- Preview selection with `aif check --event task_finish --task TASK-ID --explain`.
- Add `aif check --event pre_commit` to an existing pre-commit hook to test a temporary copy of the Git index. Untracked dependencies are absent there.
- In CI install Go and the CLI, fetch the base and branch history, then run `aif check --event ci --base origin/dev`. This validates workflow records and runs rules bound to CI. Configure actual unit and integration test jobs in CI as well.
- For a delegated skill set `reviewer: independent` and `events: [before_close]`. Submit the entire prepared report. Command and Go rules cannot set reviewer.
- Use `type: skill` and `source: aif/rules/review/SKILL.md` for an agent rubric. Ordinary skills default to `reviewer: implementer`. Record their results with `aif review ID RULE --verdict pass --evidence "specific findings"`. Required reviews block their event until recorded. Supply `--task ID` to check a review in CI.

## Check results and execution limits

The default is sequential. To run independent checks concurrently, set `parallelism: 2` at the top level of `aif/config.yaml`. Rules of the same type share the limit. The group order remains command, Go, skill, and skill evidence is checked serially. Checks must be safe to run side by side before enabling concurrency. Each rule accepts a duration such as `timeout: 30s`. The default is ten minutes.

`aif check --json` keeps `checks` for existing consumers and includes version 1 structured `results`. Each result has a name, type, event, status, required flag, duration in milliseconds, and findings. An executable can emit a JSON array with `file`, `line` and `message` for each violation and exit nonzero. Plain text diagnostics remain supported. The following example shows a successful check.

```json
{
  "version": 1,
  "ok": true,
  "checks": [
    "lint: pass"
  ],
  "results": [
    {
      "name": "lint",
      "type": "command",
      "event": "manual",
      "status": "pass",
      "required": true,
      "duration_ms": 42,
      "findings": []
    }
  ]
}
```

## Recover an interrupted update

If a multi-file transition stops midway, recover only operations you recognize in a trusted checkout.

1. Inspect `aif/.pending.json` and the affected files.
2. Ensure no writer is running before removing a stale `aif/.lock/integration` marker and the empty `aif/.lock` directory.
3. Run `aif recover --dry-run` to check the stored paths and hashes.
4. Run `aif recover` to resume the pending writes and archive move.

Recovery refuses conflicting edits. Preserve any manual changes before resolving the conflict.

## Current limits

Approval names and review evidence are repository records. Use protected reviews in your Git host to authenticate reviewers. Documentation checks validate checklist completion and ADR references. The independent reviewer assesses accuracy against evidence. Human approval remains mandatory for ADRs. Test commands are project-wide. The terminal reads local worktrees only. A crashed writer can leave `aif/.lock` behind. A crashed integration command may leave its temporary parent ID there. Follow the recovery steps above.

See the [design and roadmap](ai-factory-plan.md) for proposed extensions.

## Developing AI Factory

This repository uses its own [configuration](../aif/config.yaml), [architecture](../aif/architecture.md), [checks](../aif/rules/) and [work records](../aif/features/). Run `make test check` for Go tests, vet, document validation and the project checks. The [package guide](../aif/overview.md) maps each responsibility to its source. Edit [Markdown and YAML templates](../templates/) to change the defaults for new projects, then rebuild.

## Build from source

Run `make build test` to build `bin/aif`, run tests and Go vet. Alternatively use `go install ./cmd/aif`. To produce and test the complete distribution from a checkout on Linux or macOS, run the following.

```sh
make test-install
sh install.sh
```

For this development workspace with a local Go toolchain, first run `export PATH="$PWD/.tools/go/bin:$PATH"`. To use the development build without installing, add `$PWD/bin` to `PATH` as well.

`make release VERSION=v0.0.7` embeds the supplied label in each binary. The default label is `dev`. The output directory contains the following files.

| System | x86-64 | ARM64 |
| --- | --- | --- |
| Linux | `aif-linux-amd64` | `aif-linux-arm64` |
| macOS | `aif-darwin-amd64` | `aif-darwin-arm64` |
| Windows | `aif-windows-amd64.exe` | `aif-windows-arm64.exe` |

Both installers and the checksum manifest are included. Checksums detect corruption. Obtain the manifest from a trusted source. Binaries are unsigned. The [release workflow](../.github/workflows/release.yml) builds and tests the distribution on manual dispatch or a `v*` tag push. A tag build prepares a draft GitHub Release after smoke tests pass. Publication is manual.
