# Contributing to agent-toolkit

See the [repository overview](docs/overview.md) for how the shared skill library,
local installation, and plugin publication fit together.

Skills live at `.agents/skills/<category>/<skill-name>/SKILL.md`. The front
matter `name` must match the skill directory, and `description` must state the
trigger. Keep this source tree provider-neutral. Codex metadata belongs under
`.agents/providers/codex/`; Claude invocation metadata belongs under
`.agents/providers/claude/`.

## Cross-provider skill compatibility

Every source skill under `.agents/skills/` must be usable by both Codex and
Claude. Keep `SKILL.md` provider-neutral: use standard Markdown and YAML front
matter, keep `name` and the trigger-focused `description` valid for both
providers, use relative Markdown links to files within the skill, and do not
include provider-specific metadata, paths, tools, or syntax.

Put provider-specific behavior in `.agents/providers/<provider>/` and have the
installer render or attach it for that provider. When adding or changing a
skill, run `make verify`; verification must cover installation for both Codex
and Claude.

Codex adapters belong at
`.agents/providers/codex/skills/<category>/<skill-name>/agents/openai.yaml`;
Claude explicit-only entries use the same `<category>/<skill-name>` key.
Adapters are optional, but every adapter and explicit-only entry must resolve
to a source skill. Move or remove adapters when moving or removing a skill;
`make validate` checks these references before `make verify` checks both
providers' installed metadata.

Global settings live in `.agents/global/`. Internal coding and documentation
instructions use `instructions.md` and `documentation.md`, respectively. Storage
and discovery rules use `markdown-output.md`. These modules live outside skill discovery and must not
be registered as invokable skills. Global provider files route directly to
selected modules and the installed `concise-output` skill, and record the chosen
artifact location. Keep the checkout available while those links are installed.
Local Markdown-producing skills link to the shared storage module. Native
packages carry one portable copy under `settings/`, outside their skills directory.
Choose providers and guidance in the TUI started by `make run` or
`go run ./cmd/agent-toolkit`. Local Markdown links are relative to their
source file; rendering resolves cross-skill links for the installed layout.

Declare only required in-session skill loads and invocations in
`.agents/dependencies.txt`: ticket planning requires plan review, and Rails
standards require the Ruby baseline. Dependencies are installed transitively
and deduplicated. Keep this registry synchronized when changing a workflow.
Do not include optional integrations, entry-point routing, or recommendations
for later workflows. The detailed optional-integration policy lives in
`.agents/global/instructions.md`. Each skill with optional integrations must
include one compact, self-contained rule covering all of them, so standalone
installation does not require global guidance. Keep only skill names and
task-specific fallback behaviour at individual use sites; do not repeat the
general policy for every integration. Explicit repository requirements and
mandatory helpers remain binding.

`plan-writing-conventions` owns plan authoring, while
`plan-execution-conventions` owns interpreting plans and tracking execution.
Keep creation and execution skills usable without those optional conventions.
Maintain compatibility through the plan format and artifact discovery rules,
not a required installation of the plan's producer skill.

Markdown-producing or discovery workflows also need task-local output rules;
maintain the shared consumer registry in
`.agents/markdown-output-skills.txt` when adding one. Both local installation
and native packaging read this registry; each entry must name an existing skill.
Validate selective and full-catalog installation for both providers with `make verify`.

## Markdown artifact outputs

Skills that write Markdown must follow the installed output-location policy.
When no path is supplied, write beneath the current repository's skill and
branch directory in repo-local mode, or beneath the configured
`<output-root>/<repo>/<skill>/<branch>/` hierarchy in external mode. Explicit
user-provided paths always win. Keep all files from one invocation beneath the
skill directory, avoid overwriting existing artifacts, and report the exact
written path. Do not hardcode `docs/` as the default destination for new
skills.

Before changing a skill, preserve its public behavior, update the catalog, and
run `make verify`. Keep references in Markdown rather than adding editor
rules, routers, or unsupported configuration.

When adding or amending skills, keep the skill summaries in `README.md`
grouped by category, with categories ordered alphabetically. Within each
category, follow the workflow order where one exists; otherwise, order skills
alphabetically by name. Put shared guidance before the workflow steps it
supports, and order independent skills alphabetically.

## Adding or changing a skill

The Skills browser discovers each skill from its directory and reads its
description from `SKILL.md`. Update the README summary when its purpose changes.
Review the provider and dependency registries above when their behavior changes.

- For a new category, add its purpose to
  [groups.json](.agents/catalog/groups.json). Update that description when
  the group's scope changes and remove it when the last skill leaves the group.
- Review [workflows.json](.agents/catalog/workflows.json) for relevant
  guides when adding a skill or changing its inputs, results, or handoffs.
  Standalone skills need only their skill definition for the TUI.
- Each guide has a name, purpose, and ordered steps. Each skill step names
  its skill, description, when to use it, required inputs, example prompt,
  and result. Add optional status and next steps where applicable. Use named
  alternative paths to show distinct sequences.
- Run `make workflow-index` after editing workflows. Review the surrounding
  examples and guidance, then run `make verify`.

## Test skill changes locally

Use Development to try instruction and resource edits before committing. Draft
skills remain selectable, and no eligibility change is required.

1. Edit the skill and its resources in your checkout without committing.
2. Run `make run` or `go run ./cmd/agent-toolkit` from that checkout.
3. Select the skill in initial setup, or open **Skills** and choose **Save** to reuse
   saved preferences. Review pending updates, destinations, and settings changes,
   then apply.
4. Start a new agent session for each selected provider and test the behavior.
5. Repeat the loop before committing. Run the required repository checks before
   reporting the change complete.

Source edits leave installed copies unchanged until apply. Pull upstream changes
separately when needed. The [TUI guide](docs/usage/tui.md) explains scrolling,
cancellation, conflicts, and stale-review retries.

Committed, eligible versioned snapshots for a later lifecycle workflow are
future work. Current native package builds and publication remain separate;
follow the existing [build guide](docs/maintenance/build-native.md).

## Skill examples

Keep examples in `docs/examples/` focused on the skill's value, an example
prompt, and the result it produces. Include a `Why use it` section in every
example. Use one short paragraph to explain the practical benefit beyond the
sample scenario. Aim for two or three sentences without repeating the
introduction or result. Ground benefits in the skill's actual behavior and avoid
unsupported promises. Apply this structure to new and existing examples.

Follow the [example prompt convention](AGENTS.md#example-prompts): label each
prompt **Example prompt** and place italic prompt text in a blockquote. An
existing `Example prompt` heading serves as the label; do not add a duplicate
label beneath it. Keep explanatory text and illustrative results outside the
prompt block.

Do not add disclaimers about examples being illustrative or commands and
application checks not being executed. This applies to both new and existing
examples.

## Source application checks

Repository tooling uses Go and Git. Go uses the version declared in `go.mod`.
The TUI calls the typed installation service directly. Catalog and rendering
packages are shared by local installation and native packaging.

| Check | Make command | Go command |
| --- | --- | --- |
| Source metadata, links, layout and registries | `make validate` | `go run ./cmd/agent-toolkit validate` |
| Package tests | `make test` | `go test ./...` |
| Tests, vet and isolated provider installations | `make verify` | Run tests, `go vet ./...`, then `go run ./cmd/agent-toolkit verify` |
| Actual TUI startup from current source | `make smoke-source` | `go run ./cmd/agent-toolkit smoke-source` |

Run `make verify` and `make smoke-source` when changing setup or the TUI.
The smoke check exercises `make run`, so that check requires Make even when
invoked through Go. Local management and native commands can run without Make.
Smoke runs in a spaced checkout, isolates provider homes, and verifies read-only
quit after a source change. CI runs both commands on macOS and Linux with
read-only repository permissions.

Tests live beside their Go packages, with fixtures under `testdata/`.
The bundled Python checker remains a skill resource. Repository checks inspect
its contents, modes, and references without executing it. Using that skill's
helper can still require Python.

See the [verification coverage map](docs/maintenance/verification.md) for behavior
preserved from earlier tooling. Native package builds are independent of local
installation; follow the [build](docs/maintenance/build-native.md) and
[manual publication](docs/maintenance/publish-native.md) guides.

## TUI presentation

The terminal entry point lives in `internal/tui/run.go`. Within
`internal/tui/internal/`, `app` dispatches Bubble Tea events and installation
commands, `screen` renders pages and computes available controls, and `session`
owns editable preferences and navigation state. Place component tests beside
their package. Cross-screen behavior is tested by feature in `internal/tui/tests/`.


Render the app title and exactly one breadcrumb trail together on one shared
header row: `agent-toolkit: <breadcrumbs>`. Do not add separate title or
breadcrumb rows. Separate this header from page content with a thin, muted
horizontal divider in framed layouts. On very narrow terminals, prioritize
the current page over the app prefix and older ancestors. Apply the shared
header to all pages, subpages, help, and installation reviews.

Breadcrumbs preserve the actual entry route, including the action that opened
a shared view. Workflow setup uses `Home › Workflows › Plan a change › Set up
required skills › Skills`; setup opened from Settings retains Settings as its
parent. Keep the route through tabs, details, help, and reviews, and restore it
when returning. Sibling tabs replace the current page rather than accumulating
navigation history. Keep the current page visible at narrow widths.

Use the shared fixed input area near the bottom for all free-text entry,
outside scrolling content and above status and keyboard help. Show it while editing, with an explicit field label and visible cursor.
Retain agent-labelled search filters while browsing Skills until all visible
agents’ filters are cleared; show no input cursor while browsing. Keep long
values on one line by scrolling horizontally around the cursor. Use existing
focus styling and thin, muted dividers. Keep the field visible at narrow widths
and short heights, reducing description space first. Verify search and path
editing across split, stacked, and compact layouts. Confirmation prompts retain
their existing footer or dialog presentation.


Use tabular layouts for repeated entries with common fields when columns help
users scan or compare them. Home, workflow navigation and steps, agent menus,
and Settings navigation share the menu table renderer; skills and guidance
use their existing tables. Give columns explicit labels and keep widths stable
as selection changes. Use thin, muted dividers. Keep
prose, previews, example prompts, errors, and confirmation dialogs in their
appropriate layouts.

Use bold `value` text for menu labels and `selected` for the focused label.
Workflow step tables show step labels and display descriptions in the preview.
Use regular-weight `muted` text for description columns. At narrow widths, stack
each record and indent its description two spaces beyond the label. Preserve
indentation and styling across wrapping. Escape source text before styling;
wrap full labels and descriptions without clipping. Verify column alignment,
selected-record visibility, and scrolling at wide, narrow, and short sizes.
Reuse the shared renderer for new menus.

Example prompts follow the [shared prompt convention](AGENTS.md#example-prompts).
Render them as labelled, read-only quote blocks rather than muted supporting
descriptions or editable fields. Keep the prompt label in regular-weight muted
text matching supporting body text, its left rule muted, and its text italic
in the normal foreground. Give
the block a clearly visible background shade distinct from selection, padded
to a consistent width. Preserve the rule, inset, and emphasis across wrapping
and scrolling at narrow and wide terminal sizes.
Verify the label and quote layout remain clear without colour or italic support.

Separate panes with thin, muted dividers. If only one pane is interactive,
the selected item identifies focus; do not outline the pane beside read-only
previews. Only distinguish pane focus when keyboard focus can move between
multiple interactive panes. Use subtle styling consistent with the selection
theme, without bright warning colours or heavy borders. Check both split and
stacked layouts at narrow and wide terminal sizes.

Keep workflow steps and example prompts together in one guide, with a single
setup shortcut in keyboard help and compact workflow skill installation status
below the guide. Do not repeat the setup action in the guide footer. State
explicitly whether all workflow skills are installed or how many are missing.
Keep preview sections flush left, with a labelled Description after the skill
name. Every skill preview includes When guidance before Requires, whether the step
is optional or required. Show Returns after the example prompt, followed by
any Next guidance.
Arrow keys select a step; Page Up/Down scroll its preview. Offer Enter for skill
setup only when an agent is configured; pre-setup workflow guides are read-only. Do not duplicate the guide in a separate
example usage page or offer a toggle for it.

Name actions by their result. Explain why an action needs no further work, and
make app-wide installation review distinct from workflow usage guidance.
Keep action labels, keyboard help, and the TUI usage guide consistent. Check
styling and navigation at both narrow and wide terminal sizes.
