---
name: generic-coding-standards
description: Apply language-agnostic standards when writing, refactoring, or reviewing code for readability, cohesion, duplication, correctness, and testability.
---

# Generic coding standards

## Scope and mode

Follow repository rules, configured checks, and mandatory dependencies first.
Stay within the requested scope. These limits also apply to integrated skills.

- **Implementation** — Edit and verify the requested change. Skip unrelated cleanup.
- **Review** — Leave files untouched. In static reviews, also skip code execution and project checks.

Use only relevant installed language and framework skills. Before editing or
reviewing, read each selected skill in full, load its required references for
the task, and name the exact references loaded. Report missing or unreadable
required references. For absent optional skills, silently follow local
conventions and checks. Integrations grant no extra permissions.

## Investigate proportionately

Start with the enclosing unit. Trace callers, tests, and neighboring modules
only as needed to clarify behavior and risks. For shared rules, search by
domain terms, conditions, and outputs as well as names. Consult history only
if ownership or rationale remains unclear.

## Keep decisions simple

Choose the smallest complete change. Reuse existing operations and remove
superseded logic. Require a concrete need for new abstractions, dependencies,
or options.

Give decisions that must stay consistent one owner. Compare defaults, units,
failures, and effects before merging similar logic. Keep independent policies
separate. For example, invoice preview and checkout share discount calculation
but own rendering and charging respectively. Refunds honor the original sale's
discount even when today's calculation matches.

## Organize responsibilities

Assess the whole unit after the change. Respect project limits and use size
as a cue to inspect cohesion.

| Scope | Signal | Possible change |
| --- | --- | --- |
| Function | Nesting obscures flow | Flatten exceptional paths or extract a named decision. |
| Class or component | Operations enforce unrelated invariants | Group related state and behavior. |
| File or module | Concerns change independently | Separate behind a small interface. |
| Folder or package | Related changes span unrelated folders | Group by responsibility and avoid import cycles. |

Avoid splits that add forwarding calls, pass most local state around, or hide
execution order. When callers need different flags, share only the common
decision. Separate policy from storage and transport when they vary independently.
Expose only what callers need. Preserve promised inputs, results, failures,
and effects when substituting implementations.

## Readability, state, and failures

- Check names at call sites. Use domain terms, local casing, clear predicates,
  and explicit units where needed. Preserve external names unless in scope.
- Clarify ambiguous arguments and flags with named arguments, grouped inputs,
  or distinct actions. Make effects explicit in names and execution order.
- Keep bindings near use. Name unexplained literals. Explain constraints and
  decisions in comments.
- Separate logical groups with blank lines and distinct actions with line
  breaks. Follow local formatting. Wrap conditions at logical boundaries
  and name complex decisions.
- Keep mutable state with its owner. Avoid hidden input or shared state
  mutations and repurposing variables across stages.
- Account for caller guarantees. Guard against likely or high-impact failures.
  Recover where possible. Otherwise propagate errors with diagnostic context.
  Avoid silent fallbacks.

## Verify implementation changes

Capture unclear behavior with focused tests before refactoring. Test observable
outcomes and meaningful failures without relying on private helpers or
incidental call sequences.

Verify incrementally where risk warrants it. Review the full in-scope diff
for duplication, obsolete branches, unclear flow, and misplaced responsibilities.
Trace normal and high-risk paths. Run applicable project checks, reuse equivalent
results still valid for the current changes, and report verification gaps.

## Report review findings

Anchor diff findings to changed lines. For standalone reviews, assess the
requested code directly. Give each finding a location, concrete consequence,
and smallest useful correction. Flag readability issues only when they obscure
behavior, invite mistakes, materially increase maintenance effort, or violate
an established rule.
