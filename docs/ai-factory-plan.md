# AI Factory implementation plan

Design and roadmap · See the [README](../README.md) for implemented commands and first-iteration limits.

## First useful outcome

A developer initializes an existing repository, asks an agent to plan a feature, and hands the work to a fresh session. With one command the next agent can identify a ready task, see applicable rules and earlier decisions, and understand what must pass before closing the feature. A developer can answer the same questions with standard shell tools.

Use a standalone Go CLI with embedded templates. Borrow [OpenSpec's separation of setup, workflow commands and JSON queries](https://github.com/Fission-AI/OpenSpec/blob/main/docs/cli.md). Keep the first prototype independent so we can test task dependencies, component rules and test transitions together with Go as the common build tool. Revisit integration if users already maintain OpenSpec specs.

## Confirmed scope

- Support projects in any language. Ship the CLI in Go and use Go for custom static checks. Require Go on developer machines and CI runners.
- Check the installed version during initialization and before building rules. Report the required version and how to resolve a mismatch.
- Configure test and lint commands per component.
- Keep configuration and rule sources in the consuming repository. Cross-repository rule distribution is out of scope.
- Ship a terminal dashboard first and defer graphical interfaces.

## What lives in a consuming repository

Example after initializing a repository with two components and starting two work items. Paths for installed skills depend on the selected agent.

```text
README.md
AGENTS.md
.agents/skills/aif-implement/SKILL.md
aif/
  config.yaml
  overview.md
  architecture.md
  rules.md
  adr/
    ADR-001-order-ownership.md
  rules/
    check-imports/main.go
    review-boundaries/SKILL.md
  components/
    orders/
      architecture.md
      rules.md
    billing/
      rules.md
  features/
    open/
      F-order-retry-mz1/
        plan.md
        decision-001.md
        task-001.md
        task-002.md
    done/
  issues/
    open/
      I-double-charge-p7r/
        investigation.md
        solution.md
        decision-001.md
        task-001.md
    done/
services/orders/
services/billing/
```

- Use a visible `aif/` directory so default search tools find the work. Map component names to existing source directories. Link to existing component documentation when available. Create optional documents when needed.
- Keep the overview focused on the project map and entry points. Architecture covers deployment, queues, topics, diagrams and data ownership. Rules prose explains intent. YAML selects executable checks.
- Record each decision with context, alternatives, outcome and consequences. Use stable IDs such as `F-order-retry-mz1/D-001`. Link a superseding decision to its predecessor. Keep architectural decisions in the central ADR directory and link them by ID from affected components and work items.
- Treat Markdown as authoritative. Keep generated reports and build caches out of Git. Resolve links by ID across open and done so archiving preserves references. Reject duplicate IDs, including those introduced by branch merges.

## IDs and optional worktree creation

Use the full ID as the directory name. Prefix a lowercase, hyphenated slug with `F-` or `I-` and append three random lowercase letters or digits, as in `F-order-retry-mz1`. Keep IDs stable when titles change. Retain numbered task and decision IDs within each parent. Check open and archived records across local worktrees and retry on collision. Independent clones can still collide, so validate uniqueness in CI.

`aif new feature order-retry --worktree` and `aif new issue double-charge --worktree` create a branch from the resolved integration ref, a sibling worktree named after the ID and starter documents in that checkout. Print ID, branch, path and the next step. Fail clearly if the base is unavailable or a path or branch already exists. Report partial creation without deleting user work. Without the flag, scaffold in the current checkout. Creating a worktree does not move an existing agent session into it.

## Header and queries

Every work document starts with a bounded YAML header. Write one field per line in a fixed order, a single-line description and compact lists. Quote free text as needed. Example from `task-002.md` after task 001 passes.

```markdown
---
ID: F-order-retry-mz1/T-002
Kind: task
Name: Handle duplicate requests
Status: Working
Description: Return the existing order when a retry repeats its key.
Components: [orders, billing]
DependsOn: [F-order-retry-mz1/T-001]
---

## Acceptance criteria

- Two requests with the same key produce one charge.

## Unit tests

Cover matching and mismatched payloads.
```

Plan and investigation headers use the parent ID, the same core fields and the overall workflow status. Use separate decision statuses (`Proposed`, `Accepted`, `Rejected`, `Superseded`). A solution records the selected fix and how to verify it. Keep detailed evidence in the body.

```sh
find aif/features/open aif/issues/open -name 'task-*.md' -exec grep -H '^Status: Working$' {} +
aif status F-order-retry-mz1
aif list --kind task --status TODO --ready --json
aif context F-order-retry-mz1/T-002 --json
```

Grep is a quick approximation because a body can contain matching text. The CLI parses only the opening header for lists, reports malformed files with paths and returns a stable, sorted, versioned JSON result. Include ID, kind, path, status, components, dependencies, readiness and reasons for blocking. Context adds relevant document paths, decision summaries, checks and next actions. Load bodies on demand. No persistent index for the first release.

## Workflow and consistency

1. **Design or investigate.** A feature plan states the goal, constraints, acceptance examples and non-goals. An issue starts with reproduction, expected and actual behavior, evidence and cause. Record the proposed fix in `solution.md` before implementation.
2. **Break down work.** Give each task a testable outcome, affected components and prerequisite IDs. Validate missing references and cycles. Initially restrict dependencies to tasks in the same item. Readiness is computed from prerequisites and plan approval. Track blockers separately from phase.
3. **Implement and unit test each task.** Start a ready task, implement it, write unit tests, run the configured unit suite and task checks. A failure moves the task to `Fixing Tests`. Diagnose code, test or environment before retrying. Record the command and outcome. Only successful required checks permit `Done`.
4. **Integrate once all tasks pass.** Create integration tests from the parent acceptance examples and run the relevant suites. On failure retain the failed phase, reopen affected tasks as needed and rerun their checks before retrying integration. An unavailable suite remains visibly pending. Allow explicit project configuration for inapplicable suites with a recorded reason.
5. **Close and archive.** Check acceptance criteria, required reviews, integration evidence and documentation updates. Mark the parent `Done` and move the whole directory to `done/` in one CLI operation. Support reopening with a reason.

| Parent header | How the CLI selects it |
| --- | --- |
| `TODO` | Planning or awaiting the first task |
| `Working` | Implementation underway or more tasks remain after a completed task |
| `Unit Testing` | A task is running its unit suite |
| `Fixing Tests` | An unresolved unit or integration failure exists |
| `Integration Tests` | All tasks passed and integration or final review is pending |
| `Done` | Closure succeeded |

Use task states `TODO`, `Working`, `Unit Testing`, `Fixing Tests` and `Done`. Keep approval separate from status. Store integration progress on the parent. Derive the parent summary on transitions with failure taking precedence, then integration, unit testing, working and `TODO`. An empty task list never qualifies for integration. Show counts alongside the summary. If a prerequisite reopens, mark dependent results stale and require revalidation.

Use atomic file replacement and a per-item local lock for writes. Multi-file updates can be interrupted. `aif validate` detects inconsistent headers, missing evidence and misplaced folders. `aif sync --dry-run` previews repairs to derived fields. Preserve Markdown bodies and unknown fields. Git remains responsible for cross-branch reconciliation.

## Architecture approval and documentation

Keep ordinary implementation decisions with the work item. For changes to service boundaries, data ownership, public contracts, infrastructure or comparable architectural constraints, create an architecture decision record (ADR) under `aif/adr/`. Include ID, status, scope, affected components, work IDs, context, alternatives, decision, consequences and affected document paths.

1. Propose the ADR during planning or pause affected work if the decision arises later. Require explicit human acceptance before implementing that decision. An agent may draft the record and request review.
2. Record reviewer, date, approval reference and digest of the decision content. Changes to the proposal invalidate approval. Preserve accepted history by superseding accepted ADRs. A typed reviewer name alone cannot authenticate approval. Use trusted review evidence such as a verified PR approval for enforcement in CI.
3. Require a documentation impact checklist for every feature and issue. Cover overview, root and component architecture, rules, README and other affected documentation. For each, record an updated path or a reason it remains current. An architectural change requires an actual update to the root or relevant component architecture with an ADR link.
4. Before `aif close` and again in CI, compare against the work's base, check required document diffs and links, and reject missing, stale or unapproved ADRs and incomplete checklists. Recheck archived items in the diff so editing a status manually cannot bypass CI. Require passing CI on the integration branch through repository merge policy. Reviewers assess whether the text accurately describes the implemented system.

## Terminal dashboard and worktrees

`aif status` shows the repository dashboard by default. `aif status --current` limits it to this checkout. Support `--all-worktrees` on `aif list` and `aif status`, including JSON, and `--include-merged` for cleanup review. Workflow updates target the current checkout by default. `aif start ID --worktree` creates or resumes the item branch and starts work in its checkout. Explicit creation with `--worktree` scaffolds in the new checkout.

```text
Base origin/dev @ 61cdb82       3 active worktrees
ITEM                 BRANCH        PHASE                TASKS
F-order-retry-mz1    order-retry   Unit Testing          2/4 *
I-double-charge-p7r  billing-fix   Integration Tests     3/3
F-search-j42         search        Working               1/2 *
* uncommitted changes
```

- Resolve the integration ref from `--base`, then `git.base` in `aif/config.yaml`, then the local symbolic ref `origin/HEAD`. Let `aif init` suggest and save a choice. Use `dev` for local integration or `origin/dev` for the last fetched remote state. Display the resolved ref and commit. Never fetch implicitly. If unresolved, list all checkouts as unknown with guidance to set the base. Never infer the integration branch from the current or first worktree.
- Enumerate local registered checkouts with [`git worktree list --porcelain -z`](https://git-scm.com/docs/git-worktree). Include the primary checkout and detached heads. Flag inaccessible, missing or locked entries. Skip bare entries. Branches without checkouts and other developers' machines are outside this view.
- Read the base commit once. For each HEAD, use [`git merge-base --is-ancestor HEAD BASE`](https://git-scm.com/docs/git-merge-base) with the actual commit IDs. Hide clean integrated checkouts from the active view. Include uncommitted work even if HEAD is already integrated, including staged, unstaged and untracked files. Distinguish errors from negative ancestry. Squashes and rebases can leave original commits unreachable from the base. Label these as unconfirmed by ancestry until independently verified.
- Overlay only work documents changed since each checkout's merge base, including local edits, additions, deletions and archive moves. Read the working files without switching branches or executing rules. Show unchanged base items once. Match by ID, retain source path, branch and HEAD, and show divergent versions side by side if multiple checkouts or the base changed the same record differently. Count conflicted IDs once and exclude them from ready totals. Never choose by modification time. Distinguish workflow `Done` from Git integration.
- Recommend removing a linked worktree after confirming integration and checking for local changes. Never auto-remove, force removal or delete branches. Keep uncertain entries visible. See [Git worktree removal](https://git-scm.com/docs/git-worktree).

## Reusable rules

Define a rule once. Bind it globally or to several components. This example shows a task spanning both services.

```yaml
version: 1
git:
  base: origin/dev
rules:
  imports:
    type: go
    package: ./aif/rules/check-imports
    events: [task_finish, pre_commit, ci]
    required: true
  boundaries:
    type: skill
    source: aif/rules/review-boundaries/SKILL.md
    events: [plan_ready, before_close]
    required: false
  format:
    type: command
    argv: [gofmt, -l, .]
    expectEmptyStdout: true
    events: [task_finish]
    required: true
global: [format]
components:
  orders:
    paths: [services/orders/**]
    rules: [imports, boundaries]
  billing:
    paths: [services/billing/**]
    rules: [imports]
```

- Resolve components from declared scope plus changed paths. For pre-commit use the staged snapshot. For CI use the base-to-head diff. Include both sides of renames. Apply all matching bindings, deduplicate per rule and scope, and flag unassigned source paths. Run global rules once at the repository root. Restrict the example format check to Go projects.
- `aif check --event task_finish --task F-order-retry-mz1/T-002 --explain` previews selected checks and why. Also support task start, unit test, integration and CI events. Hooks are opt-in. Preserve existing hooks. CI reruns required checks in a clean checkout.
- Build custom Go checks as separate executables with a versioned JSON input over stdin containing scope, paths and work IDs. Return structured findings with file, line, explanation and suggested fix. Distinguish pass, violation and execution error. Handle timeouts, missing tools and malformed output explicitly. Command adapters run existing linters and formatters. Default to check-only mode. Offer fixes as an explicit action.
- A skill rule produces a review request for the active agent with the rubric, inputs and expected findings. Record verdict, evidence, reviewer and reviewed revision. A required pending or failed review blocks closure. A CLI can verify that the report exists and matches the inputs. Independent review needs a separate reviewer or trusted CI integration.
- Bind results to the relevant source, tests, rule and config digest, excluding mutable status and report fields. Invalidate stale results. Keep concise summaries in Git and raw logs local. Avoid secrets in evidence.
- Reading a repository or initializing it must never execute project-supplied checks. Run checks only in trusted workspaces or isolated CI with appropriate permissions. Treat rule changes as executable code in review.

### Reviewer assignment and documentation consistency

See the [reviewer contract](reviewer-assignment.md) for rule ownership, the closure review, ADR replacement and migration requirements.

### Project-specific Go checks

Keep rule source and its own Go module under `aif/rules/` so a Python, Java or TypeScript project can compile rules without modifying its application dependencies. Build from the module root, pin dependencies and cache binaries by source, dependency versions, Go version and target platform. CI runs `aif check --event ci` to build and execute selected binaries and return a nonzero exit code for required failures or execution errors. A compiled check can also run directly with the documented JSON input contract.

| Example policy | What to inspect |
| --- | --- |
| Domain-driven design boundaries | Resolve imports and reject dependencies from domain code to infrastructure. |
| Class naming | Parse class declarations and enforce patterns by role or directory. |
| SQL pagination | Check list queries for the configured limit and pagination strategy. Define exceptions for single-row lookups and aggregates. |
| Package consistency | Resolve imports and aliases against an approved package list. |

Each rule declares its supported languages, file types and dialects. Prefer parsers over text matches for structural checks. Include passing, failing and unsupported fixtures. Report unparseable or dynamic inputs explicitly so a required check cannot silently pass incomplete coverage.

## Who performs the work

The developer invokes a skill in an existing agent session. The agent calls the CLI. The CLI manages documents and state, runs configured binaries and test commands, and returns next actions. It never starts an agent or calls a model itself. No provider credentials are needed for built-in CLI operations.

- **Whole item** — `$aif-implement F-order-retry-mz1` directs the active agent to select ready tasks, implement and test each, then create and run integration tests and attempt closure. Pause on required human approval or a blocker that needs outside input.
- **Single task** — `$aif-implement F-order-retry-mz1/T-002` limits the agent to that task and its checks. Stop after reporting the result, even if integration is now ready.
- **Terminal alone** — `aif start <id>` validates prerequisites, starts or resumes the selected task (the next ready one for a parent ID) and prints context and next steps. It writes no application code. If all tasks are complete, return the integration or closure step. Repeating the command resumes active work.
- **LLM rules** — When a review is due, return a pending action to the calling skill. The agent applies the rubric and submits evidence. In unattended CI, validate existing evidence and fail a missing required review without waiting for an interactive session.

## Installation and agent experience

Ship versioned Go binaries for Linux, macOS and Windows with checksums and a Go install option once the module path is chosen. Embed default templates and skill sources in the binary. Keep initialization usable offline.

```sh
aif init --agent codex --dry-run
aif init --agent codex
aif new feature order-retry
aif new issue double-charge
aif task add F-order-retry-mz1 "Handle duplicate requests" --after F-order-retry-mz1/T-001
aif start F-order-retry-mz1/T-002
aif test unit F-order-retry-mz1/T-002
aif finish F-order-retry-mz1/T-002
aif test integration F-order-retry-mz1
aif close F-order-retry-mz1
aif validate --json
```

Examples assume existing IDs. Creation prints the assigned ID. Make `aif init` safe to repeat. Preview managed files, merge a short marked block into `AGENTS.md` and preserve user content. Track template versions and checksums so `aif update` can show conflicts before replacing edited files. Leave `README.md` and existing docs untouched by default.

| Skill | Responsibility |
| --- | --- |
| `aif-create-feature` | Clarify goals, draft a plan, record decisions and create tasks |
| `aif-investigate` | Reproduce an issue, collect evidence, propose a solution and create regression tasks |
| `aif-implement` | Read context, select ready work, implement, unit test and run task checks |
| `aif-integrate` | Create and run integration tests, handle failures and close eligible work |
| `aif-suggest-rules` | Inspect repository evidence and rank missing checks without making edits |
| `aif-audit-docs` | Read-only project-wide documentation audit |
| `aif-create-rule` | Recommend a command, Go or skill rule, confirm the proposal with the user, then implement and verify |
| `aif-create-review` | Use the confirmed creation workflow for an explicitly requested review rubric |
| `aif-review` | Apply a selected rubric and record findings with evidence |

Generate client-specific skill folders from shared templates. In [Claude Code](https://code.claude.com/docs/en/skills), install `.claude/skills/aif-implement/SKILL.md` for `/aif-implement`. Existing custom commands remain supported. In [Codex CLI](https://learn.chatgpt.com/docs/build-skills), install `.agents/skills/aif-implement/SKILL.md` for `$aif-implement` or selection via `/skills`. Keep all workflow state changes available from the terminal. Skills coordinate the work through the CLI.

## Delivery sequence

| Milestone | Build | Acceptance test |
| --- | --- | --- |
| 1. Contract and queries | Example repository, header parser, dependency graph, list, status, validate and JSON fixtures | A fresh session finds the next task in one call. Bad headers, duplicate IDs, missing dependencies and cycles produce actionable errors. |
| 2. First complete workflow | Go CLI, init, slug IDs, optional worktree creation, transitions, unit and integration commands, archive, reopen, ADR approval and documentation checks | Test ID collisions and verify worktree creation leaves the original checkout untouched. Reject missing architecture updates and changed proposals without fresh approval. Run one feature and one issue through failure, retry and closure. Repeat `aif init` without changing existing files. Interrupt an update and preview recovery. |
| 3. Terminal dashboard | Aggregate worktrees and report conflicts in text and JSON | Test a non-default base, duplicate records, detached HEAD, dirty integrated checkout, squash merge and missing base. |
| 4. Component rules | YAML resolution, command adapters, Go runner, test evidence, optional hook and CI examples | Build and run a Go rule locally and in CI against a non-Go fixture. A two-component change runs exactly the expected checks. A failed, missing or stale required check blocks completion. |
| 5. Agent release | Install skills, review reports, safe updates, tagged binaries and setup guide | Verify both agent modes and CLI-only operation without model credentials. In a clean consumer project, create a rule, plan a feature, resume in a new session and finish it. Verify a required review blocks until recorded. |

Keep implementation in `cmd/aif`, focused internal packages for documents, workflow, rules and agent installation, embedded templates, and fixture repositories under `testdata/`. Start with a two-service fixture. Use the framework on its own development once milestone 2 works. Defer hosted storage, background agent orchestration and a writable UI until a concrete need emerges.

## Proposed defaults to confirm

- Start with Codex and a portable CLI. Add more agent adapters after the first end-to-end handoff.
- Ask for human approval once the plan or solution and task breakdown are ready. Record approval against their scope and acceptance criteria. Material scope changes reopen approval. Routine status updates do not.
- Make LLM reviews advisory by default. Allow individual rules to require a passing review.
- Start with one active agent per feature or issue. Different items can proceed in parallel. Concurrent agents within an item would need task claims and reconciliation across worktrees.
