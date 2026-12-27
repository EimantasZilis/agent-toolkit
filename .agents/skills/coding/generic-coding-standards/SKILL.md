---
name: generic-coding-standards
description: Apply language-agnostic standards when writing, refactoring, or reviewing code for readability, cohesion, duplication, correctness, and testability.
---

# Generic coding standards

## Choose a mode

Follow repository conventions and mandatory requirements within the requested
scope. Apply the same scope and permissions to every reference and skill.

- **Implementation** applies when asked to write, edit, or refactor code. Make
  the requested change, review the resulting diff, and verify it.
- **Review** applies when asked to assess code or report findings. Leave files
  untouched. By default, inspect source, tests, and available check results.
  Execute project code or checks only when the user or governing workflow
  authorizes execution. Use read-only checks in review, including any
  formatter's check mode.

## Load relevant guidance

| Task context | Reference |
| --- | --- |
| Adding behavior or a file, changing ownership, or tracing a rule across modules | [Ownership](references/ownership.md) |
| Implementing or reviewing a directory or package reorganization | [Directory layout](references/directory-layout.md) |

Load each reference whose context applies. Read the full entrypoint of each
relevant installed language or framework skill, then load the references its
routing selects for the task. Name the exact references loaded before editing
or reviewing. Report missing or unreadable required references. If an optional
skill is absent, silently use local conventions and mode-appropriate checks.

## Shared standards

Start with the enclosing unit. Trace callers, tests, and neighboring modules
as needed to clarify behavior and risk. For shared rules, search by domain
terms, conditions, and outputs as well as names. Consult history when
ownership or rationale remains unclear.

Choose the smallest complete change. Reuse existing operations and remove
superseded logic. Require a concrete need for new abstractions, dependencies,
or options.

Give decisions that must stay consistent one owner. Compare defaults, units,
failures, and effects before merging similar logic. Keep independent policies
separate. For example, invoice preview and checkout share discount calculation
but own rendering and charging respectively. Refunds honor the original sale's
discount even when today's calculation matches.

Assess cohesion in the enclosing unit and respect project size limits. Use
size as a cue to inspect responsibilities.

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
and side effects unless the requested change alters those guarantees.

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
- Guard against likely or high-impact failures.
  Recover where possible. Otherwise propagate errors with diagnostic context.
  Avoid silent fallbacks.
- Trace normal and high-risk paths. Check that relevant tests cover observable
  outcomes and meaningful failures independently of private helpers and
  incidental call sequences.

## Complete implementation

If existing tests leave a specific regression risk unclear, use focused tests
to capture observable behavior before refactoring.

Verify incrementally where risk warrants it. Review the full in-scope diff
for duplication, obsolete branches, unclear flow, and misplaced responsibilities.
Run applicable project checks, reuse equivalent results still valid for the
current changes, and report verification gaps.

## Report review findings

Anchor diff findings to changed lines. For standalone reviews, assess the
requested code directly. Give each finding a location, concrete consequence,
and smallest useful correction. Flag readability issues only when they obscure
behavior, invite mistakes, materially increase maintenance effort, or violate
an established rule.
