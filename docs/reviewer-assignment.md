# Reviewer assignment and documentation consistency

**Available in 0.0.7.** Follow the [review workflow](../README.md#independent-review-004). Read the exact list from `aif review PARENT --prepare`. Projects on 0.0.4 through 0.0.6 keep the original three checks. Use the [migration guide](../migrations/v0.0.7/MIGRATION.md) before configuring assignments.

## Step 1. Assign each skill rule

| Rule setting | Who reviews | When |
| --- | --- | --- |
| `reviewer: implementer` | Implementing agent using `aif-review` | Configured events |
| Omitted on an ordinary skill | Same as `implementer` | Configured events |
| `reviewer: independent` | One fresh read-only subagent shared by the round | Only `before_close` |

Reject unsupported values, including `human`, `security` and `architecture`. Reject the field on command and Go rules. Reject an independent skill with any event list other than `[before_close]`. The assignment selects who reviews. Bindings select where the rule applies, and `required` determines whether it gates completion.

**Partial example. Keep the four built-in bindings.** Merge bindings with existing lists. Each source must contain its own rubric.

```yaml
global: [naming-conventions, documentation-consistency]
rules:
  naming-conventions:
    type: skill
    reviewer: implementer
    source: aif/rules/naming-conventions/SKILL.md
    required: true
    events: [task_finish]
  documentation-consistency:
    type: skill
    reviewer: independent
    source: aif/rules/documentation-consistency/SKILL.md
    required: true
    events: [before_close]
```

Preserve the three existing independent rules for older projects even when their YAML omits the field. A migration must make their assignment explicit and add the fourth required global rule. A project-specific independent skill, such as a security review bound to one component, should join the same report only when its binding applies.

## Step 2. Reconcile documentation after integration

Tasks may update docs as they go. Run the mandatory independent documentation check **once per review round for the feature or issue**, after all tasks and integration tests pass. Do the same after reopening completed work.

The implementer follows `aif-integrate`. Inspect the resulting code first, including newly introduced boundaries that the existing registry might omit. Read the full affected guides, remove obsolete claims, reconcile conflicting descriptions, register missing components and update summaries. Inspect `aif context`, `aif context PARENT --full` and relevant `aif context --component NAME --full` output. Complete the checklist before preparing review. Rerun integration if its evidence became stale.

## Step 3. Delegate one independent review

1. The CLI resolves applicable independent skills from global and component bindings, deduplicates them and returns an ordered list in `aif review PARENT --prepare`. The default order is `integration-test-quality`, `unit-test-quality`, `plan-compliance`, then `documentation-consistency`.
2. The host launches one fresh read-only subagent. Pass the preparation JSON unchanged, checkout, base revision, work ID and actual test results. Without delegation, leave review pending.
3. The reviewer reads `aif context --rule NAME` for every prepared rule and returns one result per rule in the supplied order, with evidence and actionable findings. The report's `reviewer` identifies the actual subagent. The YAML field identifies the assigned role.
4. The implementer submits the unchanged report with `aif review PARENT --report -`. Reject missing, duplicate, unexpected or stale results and ordinary single-rule verdicts for independent checks. Verify every required verdict before closure.
5. Return blocking findings to the implementer. Reopen affected tasks, correct, retest and repeat review with a fresh agent. Preserve history and the configured round limit, seven by default. Escalate unresolved findings at the limit.

## Step 4. Judge documentation against evidence

Inspect the overview, registry, affected components and their dependencies. Compare the whole current description with the code, including untouched paragraphs. Cite both the implementation and the relevant document or missing entry.

| Inspect | Evidence to compare |
| --- | --- |
| Project and component boundaries | Entry points, bounded contexts, registered paths, ownership and architecture guides |
| Inputs and outputs | API routes, handlers, commands, consumers, events, topics, producers and external clients |
| Persistence and configuration | Schemas, tables, databases, access patterns, dependencies, environment variables and defaults |
| Decisions and conventions | Active ADRs, replacement links, actual rule bindings and working examples |
| Fresh-agent context | Can a reader locate the owning component and understand its current contracts from summaries and linked details? |

- **Pass** when the evidence supports the current description. Cite representative checks even if no edits were necessary.
- **Fail** for missing, contradictory or stale information introduced by this work or affecting its components or dependencies. For example, a new consumer absent from the registry and its component guide blocks closure.
- **Pending** when material evidence is unavailable. Identify what is missing.
- **Suggestion** for unrelated historical debt. Give a concrete follow-up without blocking closure. For example, an obsolete route in an unrelated component belongs here.

## Step 5. Preserve history and verify adoption

Run `aif adr supersede ADR-001 --by ADR-007` with actual IDs of two distinct accepted, human-approved decisions. Inspect history with `aif context ADR-001 --full`. Preserve both records, link the original through `SupersededBy` and the replacement through `Supersedes`, and show current decisions by default while keeping history accessible. Validate missing references and cycles mechanically. The reviewer assesses whether the implementation follows the active decision. Never infer supersession from dates alone.

Reserve repository-wide reconciliation for the [aif-audit-docs skill](../skills/aif-audit-docs/SKILL.md), invoked explicitly or by an external scheduler. Routine closure should stay scoped to the feature or issue.

After upgrading, run `aif validate`, inspect `aif check --list` and compare preparation with `aif check --event before_close --task PARENT --explain`. Changes to the overview, architecture guides, rule summaries or ADRs invalidate review. Rerun integration and prepare a fresh report after changes.
