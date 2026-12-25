package tui

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/charmbracelet/x/ansi"
)

func TestReviewProjectsOnlyChangedItems(t *testing.T) {
	m, _ := readyModel(t, false)
	m.saved = settings{Providers: []string{"codex", "claude"}, FullTemplate: true, Output: "/existing"}
	m.preview.Desired = clone(m.saved)
	m.preview.Operations = []operation{
		{Provider: "codex", Name: "same-name", Action: "install", Path: "/codex/same-name"},
		{Provider: "claude", Name: "same-name", Action: "remove", Path: "/claude/same-name"},
		{Provider: "codex", Name: "updated", Action: "update"},
		{Provider: "claude", Name: "unchanged", Action: "keep"},
	}
	m.preview.Plan.SelectionByProvider = map[string][]install.Selection{"codex": {{Name: "same-name", Role: "required"}}}
	m.preview.Changes = []install.ContentChange{{Provider: "codex", Name: "updated", Path: "/updated/file", Lines: []string{"- old", "+ new"}}}
	items := m.reviewItems()
	if len(items) != 3 {
		t.Fatalf("unexpected items: %+v", items)
	}
	for i, group := range []string{"Install", "Remove", "Change"} {
		if items[i].group != group {
			t.Fatalf("group %d = %s", i, items[i].group)
		}
	}
	if items[0].provider == items[1].provider || !strings.Contains(strings.Join(items[0].details, "\n"), "required") {
		t.Fatal("agent identity or required helper lost")
	}
	if len(items[2].changes) != 1 {
		t.Fatal("update lost content diff")
	}
	text := strings.Join(m.reviewLines(), "\n")
	for _, absent := range []string{"unchanged", "Markdown storage", "Global settings", "/existing", "Skills selected"} {
		if strings.Contains(text, absent) {
			t.Fatalf("unchanged information leaked: %q", absent)
		}
	}
}

func TestReviewNormalizesLegacySettingsAndShowsPreferenceOnlyChanges(t *testing.T) {
	m, _ := readyModel(t, false)
	m.saved = settings{Providers: []string{"codex"}, FullTemplate: true, Output: "/existing"}
	doc := true
	m.preview.Desired = settings{Providers: []string{"codex"}, SharedStorage: true, Output: "/existing", ByProvider: map[string]install.ProviderSettings{"codex": {FullTemplate: true, Documentation: &doc}}}
	if items := m.reviewItems(); len(items) != 0 {
		t.Fatalf("equivalent settings appeared: %+v", items)
	}
	p := m.preview.Desired.ByProvider["codex"]
	p.Requested = []string{"commit-message"}
	m.preview.Desired.ByProvider["codex"] = p
	items := m.reviewItems()
	if len(items) != 1 || items[0].name != "commit-message" || !strings.Contains(items[0].details[0], "explicit selection") {
		t.Fatalf("preference-only change lost: %+v", items)
	}
	p.Concise = true
	m.preview.Desired.ByProvider["codex"] = p
	m.preview.Operations = []operation{{Provider: "codex", Name: "guidance", Action: "write-guidance", Path: "/AGENTS.md"}}
	items = m.reviewItems()
	guidance := 0
	for _, item := range items {
		if item.name != "Global settings" {
			continue
		}
		guidance++
		details := strings.Join(item.details, "\n")
		if !strings.Contains(details, "Concise replies: Off → On") || strings.Contains(details, "Coding guidance:") {
			t.Fatal(details)
		}
	}
	if guidance != 1 {
		t.Fatal("guidance and settings duplicated")
	}
}

func TestNoChangeReviewCannotApply(t *testing.T) {
	m, b := readyModel(t, false)
	m.preview.Desired = clone(m.saved)
	m.preview.Operations = []operation{{Provider: "codex", Action: "keep", Name: "unchanged"}}
	m.setReviewDialogs(m.confirmations())
	if text := ansi.Strip(m.View().Content); !strings.Contains(text, "No changes to apply") || strings.Contains(text, "[y/N]") || strings.Contains(text, "y Apply") {
		t.Fatal(text)
	}
	m, cmd := press(m, "y")
	if cmd != nil || len(b.calls) != 0 || !m.reviewVisible() {
		t.Fatal("empty review applied")
	}
	m, cmd = press(m, "esc")
	if cmd != nil || m.reviewVisible() || len(b.calls) != 0 {
		t.Fatal("back performed I/O")
	}
}

type recordingReviewBackend struct {
	backend
	calls     int
	plan      install.Preview
	confirmed install.Confirmations
}

func (b *recordingReviewBackend) Apply(ctx context.Context, p install.Preview, c install.Confirmations) (install.Status, error) {
	b.calls++
	b.plan, b.confirmed = p, c
	return b.backend.Apply(ctx, p, c)
}

func TestSingleApplyConfirmsRemovalsAndDirectoryCreation(t *testing.T) {
	m, base := backendFixture(t)
	m.draft = settings{Providers: []string{"codex"}, Requested: []string{"commit-message"}}
	m = saveFixture(t, m)
	recorder := &recordingReviewBackend{backend: m.backend}
	m.backend = recorder
	m.draft.Requested = []string{"ticket-to-plan"}
	output := filepath.Join(base, "new output")
	m.draft.Output, m.outputPath, m.globalOutput = output, output, true
	m = previewAction(t, m, install.Configure)
	expected := m.preview.Plan
	text := strings.Join(m.reviewLines(), "\n")
	for _, value := range []string{"Install", "Remove", "commit-message", "ticket-to-plan", "plan-review", "Markdown output directory"} {
		if !strings.Contains(text, value) {
			t.Fatalf("missing %q: %s", value, text)
		}
	}
	if len(m.dialogs) != 1 {
		t.Fatal("multiple confirmations")
	}
	m, cmd := press(m, "y")
	if cmd == nil || !m.working() || len(m.dialogs) != 0 {
		t.Fatal("single apply did not start")
	}
	if _, duplicate := press(m, "y"); duplicate != nil {
		t.Fatal("duplicate apply")
	}
	m, _ = complete(m, cmd)
	if m.err != "" || recorder.calls != 1 || !recorder.confirmed.Removals || !recorder.confirmed.CreateOutput || !reflect.DeepEqual(recorder.plan, expected) {
		t.Fatalf("incorrect apply: %s %+v", m.err, recorder.confirmed)
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatal(err)
	}
	assertFile(t, filepath.Join(base, "agents/skills/agent-toolkit/commit-message"), false)
}

func TestReviewLayoutFitsAndKeepsColumnsStable(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {4, 5}, {12, 6}, {24, 12}, {40, 12}, {80, 24}, {120, 35}, {180, 40}} {
		m, _ := readyModel(t, false)
		m.width, m.height = size[0], size[1]
		m.preview.Desired = clone(m.saved)
		m.preview.Operations = []operation{{Provider: "codex", Name: "short", Action: "install"}, {Provider: "claude", Name: strings.Repeat("long-name-", 8), Action: "update", Path: strings.Repeat("/long-path", 20)}}
		m.setReviewDialogs(m.confirmations())
		width, _ := m.viewportSize()
		before := m.bodyRows(width)
		m, _ = press(m, "down")
		after := m.bodyRows(width)
		if len(before) != len(after) {
			t.Fatalf("pane height changed at %v", size)
		}
		for _, line := range strings.Split(m.View().Content, "\n") {
			if ansi.StringWidth(line) > m.width {
				t.Fatalf("width overflow %v: %q", size, line)
			}
		}
		if rows := strings.Split(m.View().Content, "\n"); len(rows) > m.height {
			t.Fatalf("height overflow %v", size)
		}
		if width >= 100 {
			for i := range before {
				if strings.Index(ansi.Strip(before[i]), " │ ") != strings.Index(ansi.Strip(after[i]), " │ ") {
					t.Fatalf("divider moved at %v", size)
				}
			}
		}
	}
}

func TestReviewTableAndConciseDetails(t *testing.T) {
	m, _ := readyModel(t, false)
	m.width, m.height = 180, 40
	m.preview.Desired = clone(m.saved)
	m.preview.Desired.Requested = append(m.preview.Desired.Requested, "fixture")
	m.preview.Operations = []operation{{Provider: "codex", Name: "fixture", Action: "install", Path: "/skills/fixture"}}
	m.preview.Changes = []install.ContentChange{
		{Provider: "codex", Name: "fixture", Kind: "added", Path: "/skills/fixture/SKILL.md", After: &install.ContentState{Type: "file", Mode: 0644}, Lines: []string{"+ skill source text"}},
		{Provider: "codex", Name: "fixture", Kind: "mode", Path: "/skills/fixture/run.sh"},
	}
	m.setReviewDialogs(m.confirmations())
	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"Change", "Item", "Agent", "Destination", "Install", "fixture", "Codex", "/skills/fixture"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q: %s", want, view)
		}
	}
	for _, unwanted := range []string{"Selection preference", "Not explicitly selected", "SKILL.md", "0644", "absent", "skill source text", "Files:"} {
		if strings.Contains(view, unwanted) {
			t.Fatalf("review contains %q: %s", unwanted, view)
		}
	}
	var header string
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "Item") && strings.Contains(line, "Agent") {
			header = line
		}
	}
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "> fixture") {
			if strings.Index(line, "Codex") != strings.Index(header, "Agent") {
				t.Fatalf("agent column is misaligned: %q / %q", header, line)
			}
			if strings.Index(line, "/skills/fixture") != strings.Index(header, "Destination") {
				t.Fatalf("destination column is misaligned: %q / %q", header, line)
			}
			if strings.Index(header, "Agent")-strings.Index(header, "Item") > 34 {
				t.Fatalf("item column is too wide: %q", header)
			}
		}
	}
}

func TestReviewUsesOneHeadingAndCombinedFooter(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 35}, {180, 40}} {
		m, _ := readyModel(t, false)
		m.width, m.height = size[0], size[1]
		m.preview.Desired = clone(m.saved)
		m.preview.Operations = []operation{
			{Provider: "codex", Name: "first", Action: "install"},
			{Provider: "claude", Name: "second", Action: "install"},
			{Provider: "claude", Name: "removed", Action: "remove"},
			{Provider: "codex", Name: "updated", Action: "update"},
		}
		m.setReviewDialogs(m.confirmations())
		for i := 0; i < len(m.preview.Operations); i++ {
			m.reviewIndex = i
			width, _ := m.viewportSize()
			body := ansi.Strip(strings.Join(m.reviewRows(width), "\n"))
			if strings.Count(body, "Review changes") != 1 {
				t.Fatalf("expected one heading at %v: %s", size, body)
			}
			for _, old := range []string{"Install (", "Remove (", "Change (", "to install"} {
				if strings.Contains(body, old) {
					t.Fatalf("unexpected heading or summary %q: %s", old, body)
				}
			}
			view := ansi.Strip(m.View().Content)
			footer := strings.Split(view, "\n")
			summary := "2 to install · 1 to remove · 1 to change"
			if strings.Count(view, summary) != 1 || !strings.Contains(footer[len(footer)-3], summary+" · Apply? [y/N]") {
				t.Fatalf("combined summary missing from footer at %v: %s", size, view)
			}
		}
	}
}

func TestReviewDetailsDoNotRepeatTableFields(t *testing.T) {
	m, _ := readyModel(t, false)
	items := []reviewItem{{group: "Install", name: "fixture", provider: "codex", details: []string{"Required by another selected skill."}}}
	details := ansi.Strip(strings.Join(m.reviewContextRows(items[0], 100), "\n"))
	if strings.TrimSpace(details) != "Required by another selected skill." {
		t.Fatalf("unexpected details: %q", details)
	}
	items[0].details = nil
	if details := m.reviewContextRows(items[0], 100); len(details) != 0 {
		t.Fatalf("table-only item has details: %v", details)
	}
}

func TestReviewWithDestinationsUsesFullWidthTable(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 35}, {180, 40}} {
		m, _ := readyModel(t, false)
		m.width, m.height = size[0], size[1]
		m.preview.Desired = clone(m.saved)
		m.preview.Operations = []operation{{Provider: "codex", Name: strings.Repeat("long-name-", 4), Action: "install", Path: "/skills/fixture"}}
		m.preview.Changes = []install.ContentChange{{Provider: "codex", Name: m.preview.Operations[0].Name, Kind: "added"}}
		m.setReviewDialogs(m.confirmations())
		width, _ := m.viewportSize()
		body := ansi.Strip(strings.Join(m.reviewRows(width), "\n"))
		if strings.Contains(body, " │ ") || strings.Contains(body, "Files:") {
			t.Fatalf("empty details rendered at %v: %s", size, body)
		}
	}
}

func TestReviewAdvertisesApplyOnlyOnce(t *testing.T) {
	for _, size := range [][2]int{{30, 8}, {80, 24}, {180, 40}} {
		m, b := readyModel(t, false)
		m.width, m.height = size[0], size[1]
		m.preview.Desired = clone(m.saved)
		m.preview.Operations = []operation{{Provider: "codex", Name: "fixture", Action: "install"}}
		m.setReviewDialogs(m.confirmations())
		view := ansi.Strip(m.View().Content)
		if strings.Count(view, "[y/N]") != 1 || strings.Contains(view, "y Apply") {
			t.Fatalf("duplicate or missing apply prompt at %v: %s", size, view)
		}
		m, cmd := press(m, "y")
		if cmd == nil || !m.working() || len(b.calls) != 0 {
			t.Fatal("apply key did not start asynchronous apply")
		}
	}
}
