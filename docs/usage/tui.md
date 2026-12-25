# Local management TUI

Run `make run` to configure, refresh, migrate, or uninstall local skills for Codex and
Claude Code. The TUI previews paths and changes before applying them. Native
plugins remain managed separately by each provider.

The TUI requires Git and the Go version declared in `go.mod`. Make is optional:
`go run ./cmd/agent-toolkit` starts the same interface from the checkout. The
first launch may download modules and a compatible toolchain. Startup requires
an interactive terminal and fails without changing installations when redirected.

## Home menu

Every launch opens Home. Configured installations offer three areas:

| Area | Purpose |
| --- | --- |
| Workflows | Browse task requirements, results, and examples. |
| Skills | Browse skills and review selections and content updates. |
| Settings | Manage agents, agent guidance, and shared Markdown storage. |

When no agents are configured, Home shows **Set up**, **Explore workflows**, and **Browse skills**,
with **Set up** selected. Choose it to begin installation. Skills remains
browsable with search and descriptions. Settings appears after setup.

Breadcrumbs show the route used to open a view, including its setup action.
For example, workflow setup follows **Home › Workflows › Plan a change › Set up
required skills › Skills**. Switching installation tabs changes the final page;
details and reviews extend the same route. Returning restores the parent route.

## Configure an installation

Choose **Set up** on Home for Agents → Skills → Review. Select at least one agent,
then choose skills independently for each agent; no starter set is preselected.
Review and confirm installation to open full Home. Start a new agent session to
use the skills; optionally customize guidance and storage in Settings.
Leaving setup with pending edits offers Save, Discard, or Cancel.

Open **Skills** directly for everyday selection. Agent membership stays fixed;
use `p` to switch configured agents. Press `s` to save selection changes and installed content updates across all
configured agents after review and confirmation. Save reads the current checkout,
including uncommitted changes.
Keep selections unchanged to update installed content using the existing choices.

Open **Settings → Agents**, choose Codex or Claude Code, then **Global settings**, **Add agent**, **Manage skills**,
or **Remove toolkit from this agent**. Adding uses manual skill selection and keeps
existing agents' preferences. Removing the last agent performs complete uninstall.
Agent removal removes toolkit content, preserving the agent application.
**Settings → Agents** offers linked-install migration when applicable.
**Settings → Uninstall** opens **Review changes** with removal staged for all agents.
Cancel returns to Settings without removing anything.

Skills, Agents, and Settings use separate editing sessions. Leaving changes offers
Save, Discard changes, or Cancel. Setup steps retain one draft. A
workflow handoff cannot apply a separate Settings draft. Cancelled reviews and
errors preserve the active draft. Setup reached from a workflow returns to its
guide after apply; it does not automatically select additional workflow skills.

Settings contains **Agents**, **Markdown storage**, and **Uninstall**.
Choose an agent, then **Global settings** to configure coding guidance,
documentation guidance, and concise replies across all repositories. Only the
selected agent's preferences are edited. Press `v` there to reveal installed
instruction paths. Esc returns to the agent menu, resolving pending changes
with Save, Discard, or Cancel. Saving returns to the agent menu.
Markdown storage remains shared across agents. Agents also offers `v` for source
and storage details.
Supporting details use muted text; selected actions have a visible
marker. Home, workflow navigation and steps, agent menus, and Settings navigation
use labelled tables with action and description columns. Within a workflow guide,
the step list shows skill names and brief descriptions; the preview gives the full
step details. Descriptions use
regular-weight muted text. At narrow widths, each description sits below its
label, indented two spaces beyond it; wrapped lines retain that indentation.
Labels and descriptions wrap without truncation. Status and selection remain
understandable without colour.

Skills shows one agent at a time, with a hierarchical **Skill / category**
column, **Installed**, and **Notes**. Installed shows `✓` for installed skills
and stays blank for other skills and categories. Checkboxes describe the selection
after applying changes. Category checkboxes show none, some, or all selected,
without counters. The summary shows current installations and pending additions
and removals. Review includes changes for all agents.

Press `p` to switch enabled agents. Each agent keeps its selections, search,
expanded categories, focus, and scroll position. With one agent the switcher is
hidden. Enter expands or collapses a category; Space selects its eligible
members. Enter or Space toggles a skill.
Press `a` to select or deselect eligible skills for the current agent. While
searching, category and bulk actions affect matching skills only, including
collapsed matches. Required helpers may still be included automatically.

Columns stay together on the left, with the name column sized to the scoped
catalog. Filtering and folding categories do not move the columns. Rows stay
on one line; narrow terminals omit Notes first. The description pane always
shows the focused skill's description and selection notes, or a brief summary
of the focused group's purpose. It sits to the right on wide terminals and
below the list on narrow terminals. Page Up/Down scrolls the description;
arrow keys move between skills and reset the preview to its start.
Keyboard help shows actions for the current row.

**Settings → Markdown storage** controls storage for all agents.
**Settings → Agents → [agent] → Global settings** controls that agent's
instructions across repositories, with descriptions and optional installed file
paths. Agents shows installed skill counts for Codex and Claude Code.
Use Page Up/Page Down to inspect long lists. Draft edits do not change the
installed overview until applied.
Skills save plans, reviews, and other Markdown files. Markdown storage gives
agents a shared policy for saving and finding these files in later workflow
steps. Choose **Local repo** to keep generated files alongside the code for
review and version control. Choose **External path** (recommended) to keep
generated files outside repositories, organized by repository, skill, and branch.
It displays `<global-path>/<repo>/<skill>/<branch>/` for external storage and
`<repo-root>/<skill>/<branch>/` for repo-local storage. Existing settings that
separate artifacts into `/codex/` or `/claude/` folders retain their layout.
Installation details and review show the saved layout.

Existing artifacts stay in place. Discovery checks shared and provider folders
together, then previous branch/skill layouts. Multiple plausible matches require
a choice. Artifacts beneath a replaced root require an explicit path.

Configure saves shared storage in version 4 settings. Older settings remain
readable without writes. When provider locations agree, Configure reuses that
location. Otherwise choose one shared location in Settings before saving.
Linked-install migration preserves legacy preferences until Save
applies the shared policy.

| Control | Action |
| --- | --- |
| Up / Down | Move between rows |
| ↵ | Open a menu item or toggle a setting, skill, or category |
| Tab / Shift+Tab | Move to the next / previous setup step |
| Space | Toggle the focused selection |
| `?` | Open or close keyboard help |
| `a` | Select or deselect all skills for the provider of the focused row |
| `s` | Save changes in the active editing session after review and confirmation |
| ↵ on Path | Edit the output path; ↵ accepts, Esc or Ctrl+C cancels |
| Page Up / Page Down | Scroll long pages and previews |
| `y` in review | Apply all listed changes |
| Esc / Backspace | Return to the previous page or menu |
| `q` | Quit; changed drafts offer Save, Discard changes, or Cancel |

When leaving with unsaved changes, a centered dialog overlays the current
screen. The message has padding inside the border, with shortcuts in a separate
bottom banner. Press `s` to save, `d` to discard, or Esc to cancel.

Errors preserve your draft. Conflicts show the affected paths and stop apply.
The conflict screen starts with the reason and any migration guidance. Use
Up/Down or Page Up/Page Down to scroll paths, then ↵, Esc, or Backspace to return
without applying changes.
Wait for installation or rollback to finish before quitting. Handled signals
also let an active transaction finish or roll back. Failed recovery reports the
location of retained backups.

While editing a path, Backspace deletes the previous character. Esc or Ctrl+C restores
the original path and leaves editing.

The header and footer stay visible while content scrolls. Skill descriptions come from each skill's `SKILL.md` metadata and stay visible in the description pane. Long descriptions wrap and can be scrolled with Page Up/Down.
Partially selected categories use `[-]` without selection counts. Review keeps its confirmation visible while details scroll.

## Settings

- **Skills:** required helpers are included automatically. Removing a parent
  keeps its installed helpers for that provider; remove unused helpers individually.
  Press `a` to select or deselect eligible skills for the current agent, limited
  to matching skills while searching. Enter expands or collapses a category;
  Space toggles its eligible matching skills. Automatic concise loading and retained helpers
  follow the same rules as category selection.
- **Settings — storage:** choose one repo-local or external absolute path for all
  providers. Output is grouped by skill and branch, with repository first for
  external output. Optionally separate artifacts by provider.
- **Settings → Agents → [agent] → Global settings:** control coding guidance, documentation guidance,
  and concise replies independently for each provider. Global `AGENTS.md` and
  `CLAUDE.md` files route agents to the selected instructions before working.
  Concise replies loads the installed `concise-output` skill. Disabling it
  keeps that skill installed.
- **Internal instructions:** coding, documentation, and Markdown storage rules
  live in `.agents/global/`, outside invokable skill discovery. Storage rules
  always apply, including with repo-local storage and other guidance disabled.
  The installed summary shows instruction targets and the effective location.
  Keep the checkout available; edits apply on the next load without refreshing.
  Changes to enabled settings or storage require reviewed apply. Reviews and
  migration preserve each provider's separate preferences.

Removing skills or providers and creating an output directory are disclosed in
the review and included in its single explicit Apply confirmation. ↵, No, Esc, and Backspace cancel; the default is No. Apply checks that
source files and installed content still match the preview.

## Repeat the Development loop

Development installs the current working tree without a commit or eligibility
change. Draft skills remain selectable. Installed copies stay unchanged while
you edit source.

1. Edit skill instructions and resources without committing.
2. Run `make run` or `go run ./cmd/agent-toolkit` from that checkout.
3. Select skills in initial setup, or open **Skills** and choose **Save** to keep
   saved providers, skills, helper selections, and guidance/output preferences.
4. Inspect the content review and press `y` to apply. ↵, No, Esc, and Backspace cancel.
5. Start a new agent session for each selected provider and test the skill.
6. Repeat before committing. Pulling upstream changes is an optional, separate
   source-management step.

Review shows only pending changes in a full-width table with **Change**,
**Item**, **Agent**, and **Destination** columns under one **Review changes**
heading. The Item column fits its content up to a compact maximum; remaining
space goes to destinations. Long names and paths wrap without clipping. Narrow
terminals stack each record with labelled fields. There is no details pane.

Required helpers are included. Unchanged skills and settings are omitted.
Relevant settings, helper explanations, and native package overlaps appear
beneath their row. Settings changes show before → after values; output
directories that will be created are listed in Destination. Skill text diffs,
individual file listings, raw permission modes, and file counts are omitted.
Terminal control characters appear as visible escapes.

Up/Down selects a changed item. Page Up/Page Down scrolls long tables, including
wrapped destinations. A fixed footer shows combined totals to install, remove,
and change across all agents, alongside the apply confirmation. The breadcrumb
ends at **Review changes**; there is no Summary/Details toggle.

The **Apply? [y/N]** prompt is the single apply indicator; keyboard help lists
only navigation and back actions. Press `y` once to apply all listed changes,
including removals and directory creation. Enter, `n`, Esc, and Backspace return
to editing with the draft preserved.
An unchanged review says **No changes to apply** and offers no Apply action.
Existing agent sessions do not reload automatically. Copied skills work without
the checkout; the manager still needs the checkout and its saved `config/` state.

Review includes resource updates within retained skills and changes to skill
selections. Use Agents to remove providers. Edited
installed files, changed modes, missing files, and unexpected content cause
ownership conflicts. Installation rollback cannot undo checkout changes.

If source, destination, or saved state changes after review, apply refuses.
Choose **Save** (`s`) to review changes again with the draft preserved. Migration retries
through **Migrate linked installation**. Each new preview requires confirmation.

Committed, eligible versioned snapshots belong to future lifecycle work. They
are separate from the existing [native plugin tools](native-packages.md).

## Migrate a linked installation

Saved linked installations offer **Migrate linked installation** in the
Settings → Agents menu. Migration is a separate review; Save and Uninstall never convert links automatically.

1. Back up managed provider directories, guidance and its markers, and both
   saved state files together. Keep the original checkout available.
2. Choose **Migrate linked installation**. Review link-to-copy changes,
   destinations, and pending managed guidance and settings changes.
   Unchanged saved preferences are omitted. Use Page Up and Page Down to inspect long previews.
3. Press `y` to convert. ↵, No, Esc, and Backspace cancel without writes.
4. Start a new agent session after successful conversion.

The supported layout is the previous Go installer's real skill directories,
checksummed rendered manifests, and individual resource and Codex adapter links
into this checkout. Migration requires intact saved settings and inventory.
It preserves preferences and the dependency closure. It uses the current
Development checkout; source switching is outside this action. Missing output
directories are left alone. In mixed installations, verified copied skills stay
unchanged while linked skills become complete copies.

Altered manifests, missing or extra resources, foreign links, symlinked parents,
unavailable skills, and changed dependency selections block migration. Diagnostics
identify the affected path and preserve the linked installation. Restore matching
source/state or resolve the affected path, then choose migration again. A stale
preview also requires another review.

Failure or cancellation during apply restores old links, modes, guidance, and
both state files. If rollback fails, keep the reported recovery backups and
restore the complete pre-migration provider/state backup. Reverting manager code
does not undo conversion. Use the copied-format manager or restore the full
backup; do not downgrade ownership records in place. After conversion, checkout
resource edits take effect only through normal reviewed refresh.

## Uninstall

Choose **Settings → Uninstall**, review the managed paths, and explicitly confirm the final
prompt. Cancellation changes nothing. Successful uninstall removes verified
managed content and saved settings, then returns to the start menu. User guidance
outside managed blocks and existing Markdown artifacts remain in place.

Start a new agent session after configuring, refreshing, or uninstalling.
Keep the checkout and saved state to manage copied installations.

## Saved state and supported entry point

Settings and provider-home overrides retain their existing formats. Copied
installations use version 2 ownership and inventory records, including the
canonical Development checkout and a digest of current `.agents/` inputs.
Legacy records remain readable. Conversion requires a separate migration review
and independent verification of every linked skill.
The TUI reads saved values as data without shell evaluation. Save
previews pending preferences and updates to installed content.

Local management uses the TUI. The former Bash scripts and installation, update,
and uninstall Make targets have been removed. See [INSTALL.md](../../INSTALL.md)
for installation paths, output rules, and recovery.

Review includes pending selections and content updates together. Cancelling preserves
the draft. The footer keeps an unsaved-configuration indicator alongside notices.

Conflicts show the agent, affected item, path, cause, and recovery guidance. Press `e` when an error is shown to read its full message in a scrollable view; Enter or Esc returns. No recovery action changes files automatically.

Small terminals reserve space for input and confirmation before the scrolling
body. When framing would leave fewer than three body rows, the TUI omits the
frame and secondary status. Skills and workflow guides keep the selected row
and preview together whenever at least two body rows fit, omitting their divider
when necessary. Very short previews omit supporting titles and blank space;
workflow installation counts yield space to the guide. Resizing preserves
selection and clamps each scrolling region to its new bounds.

The Agents page selects Codex and Claude Code. On Skills, press `/` to search names and descriptions for the focused agent. Enter accepts and Esc restores the previous query. Press `c` while browsing to clear the focused agent’s filter. Each agent retains its own search. Category toggles and `a` affect search matches only. Clearing search restores the previous expansion state.

Skills opens directly for configured agents. Add another agent through Agents. Workflow setup skips its agent picker
when the sole configured agent is installed and opens that agent’s required
skills. With multiple configured agents, the Agents view is shown.

## Discover a workflow

The [workflow index](workflows.md#workflows-available-in-the-tui) lists every
TUI guide and its skill sequence, including the pull-request review and comment
workflow.

Choose **Explore workflows** before setup, or **Workflows** after installation. Use Up/Down to choose a task and
Enter to open its guide. The guide shows a compact step list with optional and alternative
paths. Select a step to preview its **Description**, **When**, **Requires**, example prompt,
**Returns**, and relevant **Next** guidance.
Wide terminals place the preview beside the list; narrow terminals stack them.
Requirements describe what each skill uses; returns describe its result.
For example, `ticket-context` returns a context brief that `ticket-to-plan`
can use alongside the ticket.

Each workflow step has a description beside its skill name, or underneath it
when columns cannot fit. Example prompts appear in the same guide. Workflow skill
installation status stays visible below the guide. Short layouts combine the
missing skill counts across agents to preserve room for the guide and preview.
For configured installations, keyboard help shows
Enter to set up required skills.
The status says whether all workflow skills are installed or how many are
missing for each agent. Browsing never edits an installation draft. Run the
prompts in your agent session.

Each example has an **Example prompt** label above a quote block with a thin
left rule, contrasting background shading, and italic text. The label uses
the same regular-weight muted style as supporting text. The rule remains
visible on wrapped lines and without colour. The guide explains placeholders
once near its first example. Replace placeholders such as `<ticket>` with the
relevant paths, links, or task details.

Press Enter to set up required skills, then select a configured agent and press Enter to open Skills. Opening this view adds no new selections. Select missing skills to install;
required helpers are selected automatically. Existing saved selections are kept.
This view cannot add or remove providers. Before setup, workflow guides are
read-only: they show steps and examples without a skill setup action. Choose
**Home › Set up** to configure an agent first.

The selection includes optional steps and alternative paths. The Skills screen
shows only this workflow's skills and required helpers for the chosen agent. Only relevant
categories appear. Installed skills are read-only; remove them through
**Home › Skills**. Category toggles and select-all affect only missing
skills for this workflow, limited to matching skills when search is active. Other installed
skills remain selected. Enter on a category expands or collapses it; Space toggles eligible matching skills.
Workflow review blocks skill removals.
Press `s` for a preview, then explicitly confirm apply. Installation review
also discloses any managed content refreshed during reconciliation.

Canceling review keeps the installation draft. Esc from the handoff offers
Save, Discard changes, or Cancel when edits are pending.
Discard returns to the originating workflow and reports **Changes discarded.
Nothing applied.** Successful apply also returns
there after updating the installation status and shows **Applied. Start a new
agent session.** This instruction remains visible at narrow terminal widths.
Opening setup again when every workflow skill is installed adds no selections;
an unchanged review says **No changes to apply** and cannot apply anything.

Arrow keys select a step. Page Up/Page Down scroll its preview. After installation,
Enter opens required skill setup. Esc returns from the guide to the workflow list, and from the list to
the start menu. Returning from setup preserves the guide position.


While typing a skill search or editing an output path, a fixed input area appears
above status and keyboard help. Its label identifies the field and, for search,
the target agent. Long values scroll horizontally to keep the cursor visible.
Enter accepts and Esc restores the previous value. Ctrl+u clears the field only when editing an output path.
After Enter, active search filters remain in this area, labelled by agent, while focus returns to the list. Press `/` to edit the focused agent’s filter or `c` to clear it directly. The `c clear filter` shortcut appears only when the focused agent has an active filter. All active agent filters stay visible; the area closes when all are cleared. Output-path entry closes when editing ends.

### Contextual feedback and compact controls

Skills keeps action feedback and pending configuration visible in the fixed status
area, including in compact views. Errors and active operations take priority over
installation counts. Narrow layouts use shorter counts and omit whole secondary
shortcuts rather than showing partial commands. Detailed Help retains the full
applicable controls.
Success instructions survive navigation until another action replaces them.
Protected-skill explanations clear when focus or search changes; undoing all
pending changes clears staged-selection feedback. Installation counts appear
alongside feedback only when the complete summary fits.

Workflow guides offer Page Up/Page Down when the selected preview overflows its
allocated space. While entering text, Ctrl+U clears an output path; search does
not offer that binding.

### Returning to your previous view

Back restores the parent menu's selection. Setup tabs replace the current step
without adding breadcrumb history. Agent-specific Skills keeps the
**Manage skills** entry action in its breadcrumb. Adding an agent returns to
that agent's page after apply; workflow setup returns to its originating guide,
selected step, and preview position.

Help, review, conflicts, and full errors use one overlay at a time. Closing an
overlay restores the underlying selection and scroll position. Pending edits
still require Save, Discard, or Cancel when leaving their editing session.

### Contextual keyboard actions

Keyboard help follows the current view, focus, and editing state. The footer
prioritizes the focused action, setup progression or Save, Back, and Quit.
At narrow widths it uses compact labels before omitting secondary actions;
open `?` while browsing to see all applicable controls.

On a skill category, Enter expands or collapses it and Space selects or
deselects matching eligible skills. Read-only catalog entries and protected
helpers offer no mutation shortcut. Attempting Enter on an automatic or required
helper still explains why it cannot be removed. Bulk actions are omitted when
helper-retention rules leave nothing to change.

While typing, command characters remain text. F1 opens field-specific Help;
Esc closes Help and resumes the same field. Enter accepts and Esc restores
the field; leave the editor before pressing `q` to quit. Path clear is offered
only when the path contains text. Review keeps `Apply? [y/N]` as its single
confirmation indicator; Enter returns to editing without applying.
