package installation_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/backend"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestNoChangeReviewCannotApply(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Preview.Desired = session.CloneSettings(m.Saved)
	m.Preview.Operations = []install.Operation{{Provider: "codex", Action: "keep", Name: "unchanged"}}
	m.SetReviewDialogs(m.Confirmations())
	if text := ansi.Strip(m.View().Content); !strings.Contains(text, "No changes to apply") || strings.Contains(text, "[y/N]") || strings.Contains(text, "y Apply") {
		t.Fatal(text)
	}
	m, cmd := testkit.Press(m, "y")
	if cmd != nil || len(b.Calls) != 0 || !m.ReviewVisible() {
		t.Fatal("empty review applied")
	}
	m, cmd = testkit.Press(m, "esc")
	if cmd != nil || m.ReviewVisible() || len(b.Calls) != 0 {
		t.Fatal("back performed I/O")
	}
}

type recordingReviewBackend struct {
	backend.Service
	calls     int
	plan      install.Preview
	confirmed install.Confirmations
}

func (b *recordingReviewBackend) Apply(ctx context.Context, p install.Preview, c install.Confirmations) (install.Status, error) {
	b.calls++
	b.plan, b.confirmed = p, c
	return b.Service.Apply(ctx, p, c)
}

func TestSingleApplyConfirmsRemovalsAndDirectoryCreation(t *testing.T) {
	m, base := testkit.Installation(t)
	m.Draft = session.NewDraft(install.Settings{
		Providers: []string{"codex"},
		ByProvider: map[string]install.ProviderSettings{
			"codex": {Requested: []string{"commit-message"}},
		},
	})
	m = testkit.SaveFixture(t, m)
	recorder := &recordingReviewBackend{Service: m.Backend}
	m.Backend = recorder
	m.Draft.Requested = []string{"ticket-to-plan"}
	output := filepath.Join(base, "new output")
	m.Draft.Output, m.OutputPath, m.GlobalOutput = output, output, true
	m = previewAction(t, m, install.Configure)
	expected := m.Preview
	text := strings.Join(m.ReviewItems().Lines(), "\n")
	for _, value := range []string{"Install", "Remove", "commit-message", "ticket-to-plan", "plan-review", "Markdown output directory"} {
		if !strings.Contains(text, value) {
			t.Fatalf("missing %q: %s", value, text)
		}
	}
	if len(m.Dialogs) != 1 {
		t.Fatal("multiple confirmations")
	}
	m, cmd := testkit.Press(m, "y")
	if cmd == nil || !m.Working() || len(m.Dialogs) != 0 {
		t.Fatal("single apply did not start")
	}
	if _, duplicate := testkit.Press(m, "y"); duplicate != nil {
		t.Fatal("duplicate apply")
	}
	m, _ = testkit.Complete(m, cmd)
	if m.Err != "" || recorder.calls != 1 || !recorder.confirmed.Removals || !recorder.confirmed.CreateOutput || !reflect.DeepEqual(recorder.plan, expected) {
		t.Fatalf("incorrect apply: %s %+v", m.Err, recorder.confirmed)
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatal(err)
	}
	testkit.AssertFile(t, filepath.Join(base, "agents/skills/agent-toolkit/commit-message"), false)
}

func TestReviewLayoutFitsAndKeepsColumnsStable(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {4, 5}, {12, 6}, {24, 12}, {40, 12}, {80, 24}, {120, 35}, {180, 40}} {
		m, _ := testkit.Ready(t, false)
		m.Width, m.Height = size[0], size[1]
		m.Preview.Desired = session.CloneSettings(m.Saved)
		m.Preview.Operations = []install.Operation{{Provider: "codex", Name: "short", Action: "install"}, {Provider: "claude", Name: strings.Repeat("long-name-", 8), Action: "update", Path: strings.Repeat("/long-path", 20)}}
		m.SetReviewDialogs(m.Confirmations())
		width, _ := m.ViewportSize()
		before := m.BodyRows(width)
		m, _ = testkit.Press(m, "down")
		after := m.BodyRows(width)
		if len(before) != len(after) {
			t.Fatalf("pane height changed at %v", size)
		}
		for _, line := range strings.Split(m.View().Content, "\n") {
			if ansi.StringWidth(line) > m.Width {
				t.Fatalf("width overflow %v: %q", size, line)
			}
		}
		if rows := strings.Split(m.View().Content, "\n"); len(rows) > m.Height {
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
	m, _ := testkit.Ready(t, false)
	m.Width, m.Height = 180, 40
	m.Preview.Desired = session.CloneSettings(m.Saved)
	m.Preview.Desired.Output = "/tmp/unreviewed"
	m.Preview.Operations = []install.Operation{{Provider: "codex", Name: "fixture", Action: "install", Path: "/skills/fixture"}}
	m.Preview.Changes = []install.ContentChange{
		{Provider: "codex", Name: "fixture", Kind: "added", Path: "/skills/fixture/SKILL.md", After: &install.ContentState{Type: "file", Mode: 0644}, Lines: []string{"+ skill source text"}},
		{Provider: "codex", Name: "fixture", Kind: "mode", Path: "/skills/fixture/run.sh"},
	}
	m.SetReviewDialogs(m.Confirmations())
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
		m, _ := testkit.Ready(t, false)
		m.Width, m.Height = size[0], size[1]
		m.Preview.Desired = session.CloneSettings(m.Saved)
		m.Preview.Operations = []install.Operation{
			{Provider: "codex", Name: "first", Action: "install"},
			{Provider: "claude", Name: "second", Action: "install"},
			{Provider: "claude", Name: "removed", Action: "remove"},
			{Provider: "codex", Name: "updated", Action: "update"},
		}
		m.SetReviewDialogs(m.Confirmations())
		for i := 0; i < len(m.Preview.Operations); i++ {
			m.ReviewIndex = i
			width, _ := m.ViewportSize()
			body := ansi.Strip(strings.Join(m.ReviewRows(width), "\n"))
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

func TestReviewWithDestinationsUsesFullWidthTable(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 35}, {180, 40}} {
		m, _ := testkit.Ready(t, false)
		m.Width, m.Height = size[0], size[1]
		m.Preview.Desired = session.CloneSettings(m.Saved)
		m.Preview.Operations = []install.Operation{{Provider: "codex", Name: strings.Repeat("long-name-", 4), Action: "install", Path: "/skills/fixture"}}
		m.Preview.Changes = []install.ContentChange{{Provider: "codex", Name: m.Preview.Operations[0].Name, Kind: "added"}}
		m.SetReviewDialogs(m.Confirmations())
		width, _ := m.ViewportSize()
		body := ansi.Strip(strings.Join(m.ReviewRows(width), "\n"))
		if strings.Contains(body, " │ ") || strings.Contains(body, "Files:") {
			t.Fatalf("empty details rendered at %v: %s", size, body)
		}
	}
}

func TestReviewAdvertisesApplyOnlyOnce(t *testing.T) {
	for _, size := range [][2]int{{30, 8}, {80, 24}, {180, 40}} {
		m, b := testkit.Ready(t, false)
		m.Width, m.Height = size[0], size[1]
		m.Preview.Desired = session.CloneSettings(m.Saved)
		m.Preview.Operations = []install.Operation{{Provider: "codex", Name: "fixture", Action: "install"}}
		m.SetReviewDialogs(m.Confirmations())
		view := ansi.Strip(m.View().Content)
		if strings.Count(view, "[y/N]") != 1 || strings.Contains(view, "y Apply") {
			t.Fatalf("duplicate or missing apply prompt at %v: %s", size, view)
		}
		m, cmd := testkit.Press(m, "y")
		if cmd == nil || !m.Working() || len(b.Calls) != 0 {
			t.Fatal("apply key did not start asynchronous apply")
		}
	}
}
