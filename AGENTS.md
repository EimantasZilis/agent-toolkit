# Agent guide — agent-toolkit

This repository ships reusable skills for Codex and Claude. Provider-neutral
skills live in `.agents/skills/`, provider adapters in `.agents/providers/`, and
the optional global guidance template in `.agents/global/instructions.md`.

Local management runs through the Go TUI in `cmd/agent-toolkit/` and the typed
installation service under `internal/install/`. Shared catalog and rendering
packages also support self-contained native plugins. Start local management
with `make run` or `go run ./cmd/agent-toolkit`; scripted local management has
been removed. Native build and validation commands are maintainer tools.
See the [documentation index](docs/README.md) for usage and maintenance
guides.

## Example prompts

Make example prompts visibly distinct from explanations, commands, results,
and editable input fields. Apply this convention wherever example prompts
appear in the TUI or repository documentation:

- Use the explicit label **Example prompt** above each prompt block. Use one
  label for a single multiline prompt; label separate prompts individually.
- In Markdown, use a blockquote with italic prompt text. Keep the label outside
  the quote. Preserve literal syntax and whitespace when needed using a fenced
  block inside the quote instead of italics.
- In the TUI, use a read-only quote block with a thin, muted left rule, inset
  padding, a clearly visible background shade distinct from selection, and italic
  prompt text in the normal foreground. Keep the label above the block in
  regular-weight muted text, matching the supporting body text. Do not use
  selection styling, an input cursor, or a
  heavy enclosing border. The label and left rule must identify the prompt
  when colour or italics are unavailable.
- Keep the full prompt inside the block. Wrapped and scrolled lines retain
  their indentation, quote rule, and styling. Fit the block to the available
  width without clipping; do not add quote markers to copied prompt text.
- Explain placeholders once near the first example, rather than repeating the
  same instruction for every step. Use exact skill names in workflow step
  titles, with descriptions in the adjacent column or underneath when stacked.

For example:

**Example prompt**

> *Use ticket-context for \<ticket\>.*

## TUI presentation

Render the app title and exactly one breadcrumb trail together on one shared
header row: `agent-toolkit: <breadcrumbs>`. Do not add separate title or
breadcrumb rows. Separate this header from page content with a thin, muted
horizontal divider in framed layouts. On very narrow terminals, prioritize
the current page over the app prefix and older ancestors. Apply the shared
header to all pages, subpages, help, and installation reviews.

Use the shared fixed input area near the bottom for all free-text entry,
outside scrolling content and above status and keyboard help. Show it while editing, with an explicit field label and visible cursor.
Retain agent-labelled search filters while browsing Skills until all visible
agents’ filters are cleared; show no input cursor while browsing. Keep long
values on one line by scrolling horizontally around the cursor. Use existing
focus styling and thin, muted dividers. Keep the field visible at narrow widths
and short heights, reducing description space first. Verify search and path
editing across split, stacked, and compact layouts. Confirmation prompts retain
their existing footer or dialog presentation.


When adding or changing a TUI view, follow the presentation conventions in
[CONTRIBUTING.md](CONTRIBUTING.md#tui-presentation). Make information that
affects the user's next action easy to scan, including installation status,
pending changes, prerequisites, and required next steps.

- Show keyboard shortcuts only when their actions apply to the current view,
  focus, and state. Hide unavailable or no-op actions to keep help concise.
- Avoid confusing, vague, or redundant helper text in the TUI. Keep guidance
  only when it explains a concrete consequence, prerequisite, or next step
  that is not already clear from labels, status, breadcrumbs, or keyboard help.
  Remove unnecessary hints rather than replacing them with generic wording.
- Keep shortcut descriptions in the fixed bottom keyboard-help area. Do not
  repeat them in main content, list columns, descriptions, or empty states.
  Dedicated Help pages and confirmation dialogs may explain their controls.
- Separate important status and guidance from supporting descriptions with
  headings, spacing, or dedicated rows. Put them near the relevant action.
- Use existing theme roles consistently: bold text for key values, `selected`
  for focus, `notice` for success, and `accent` or `error` where attention is
  needed. Keep supporting descriptions muted. Highlight only the key phrases
  when a longer description contains important information.
- Preserve meaning without colour through explicit labels and layout. Keep
  informational text visually distinct from selectable actions.
- Keep description and preview panes allocated throughout a list view, even
  when the selected category, bulk action, or empty result has no details.
  Selection changes must update content without changing column widths,
  divider positions, or list viewport height. Apply this to stacked layouts
  too, and verify transitions between rows with and without details at narrow
  and wide terminal sizes.
- Use thin, muted dividers for multi-pane layouts. When only one pane is
  interactive and the others are read-only, show focus on the selected item
  only; do not outline an active pane. Show a pane focus indicator only when
  users can move keyboard focus between multiple interactive panes. Keep that
  indicator subtle and consistent with the existing selection theme; do not
  use bright warning colours or heavy box borders. Verify split and stacked
  layouts at narrow and wide terminal sizes.
- Present each workflow as one guide containing its steps and example prompts,
  with one setup action. Do not add a separate example usage view or toggle.
- Show breadcrumbs at the top of every page and subpage, including workflow
  guides, settings sections, skill details, help, and installation reviews.
  Preserve the actual entry route and action labels across shared views;
  do not substitute a fixed hierarchy that the user did not visit. For example,
  workflow setup follows `Home › Workflows › Plan a change › Set up required
  skills › Skills`. Keep that route through tabs, details, help, and reviews,
  and restore the parent route when returning. Sibling tabs replace the current
  page rather than accumulating navigation history. Keep the current page
  visible when narrowing the terminal, and verify breadcrumbs when entering
  and leaving nested views.
- Use tabular views for repeated entries with shared fields: navigation menus,
  workflows and their steps, agents, skills, settings, and installation summaries
  where columns aid comparison. Reuse shared table renderers with explicit column
  labels, aligned cells, and thin, muted dividers. Keep column widths stable when
  focus changes. Keep prose, example prompts, previews, errors, and confirmation
  dialogs in layouts suited to their content; do not force them into tables.
- Render menu action labels in bold and the focused action with `selected`.
  Keep descriptions in a separate, regular-weight `muted` column. When columns
  cannot fit, stack each record with its description two spaces beyond the label;
  retain that indentation on wrapped lines. Wrap full labels and descriptions
  without clipping. Apply styles before wrapping, keep the selected record visible
  while scrolling, and verify wide, narrow, and short terminals. Use the shared
  menu table renderer for new menus rather than adding page-specific layouts.
- Check that emphasis survives wrapping and scrolling at narrow and wide
  terminal sizes, and that important guidance remains easy to find.

## Contribution and verification

Before changing a skill, read [CONTRIBUTING.md](CONTRIBUTING.md). Keep skill
names stable, use Markdown references rather than editor-specific rules, and
preserve relative links. Skills must remain compatible with both Codex and
Claude; follow the provider-neutral source format and provider-specific adapter
rules in [CONTRIBUTING.md](CONTRIBUTING.md). When adding or editing skills,
keep [README.md](README.md) up to date with the skills and their summaries.

When adding a skill, assess how it fits existing workflows and whether it
creates a useful new skill combination. Add or update the relevant TUI workflow
guides and the [workflow documentation](docs/usage/workflows.md), keeping their
skill sequences, optional steps, handoffs, and order of use aligned. Extend an
existing guide when appropriate rather than duplicating it. Standalone skills
do not need an artificial workflow.

When adding a skill group or adding, moving, or amending skills, review the
affected group descriptions in `internal/tui/internal/screen/skill_description.go` and update
them as part of the same change whenever the group's scope or purpose changes.
Add a description for every new group. Describe what the group represents,
starting with a brief purpose statement followed by a little supporting context;
do not merely summarize its current skills. Make these updates automatically
within the task rather than leaving them as a follow-up suggestion.

Run `make verify` before reporting a structural change complete.
This covers skills, tooling, provider adapters, and installation contracts.
Run `make smoke-source` when changing startup or the TUI. It exercises actual
terminal startup from current source in isolated homes. CI runs both checks
on macOS and Linux. Go and Git are tooling prerequisites; Make is optional
for local management but required by the source smoke check.

For plans or ordinary documentation, use artifact checks unless a specific
claim needs an executable check.
