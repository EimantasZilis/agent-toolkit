package skills_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestFreshProvidersWithoutStarter(t *testing.T) {
	for _, providers := range [][]string{{"codex"}, {"claude"}, {"codex", "claude"}} {
		t.Run(strings.Join(providers, "+"), func(t *testing.T) {
			b := &testkit.FakeBackend{}
			m := app.New(b, t.TempDir())
			next, _ := m.Update(app.Loaded{Catalog: testkit.SelectionCatalog()})
			m = next.(app.Model)
			m.BeginInstallation()
			if !m.Wizard || len(m.Draft.Providers) != 0 || len(m.Draft.Requested) != 0 {
				t.Fatal("incorrect fresh defaults")
			}
			blocked, cmd := testkit.Press(m, "tab")
			if cmd != nil || blocked.Page != 0 || blocked.Err == "" {
				t.Fatal("empty provider selection continued")
			}
			blocked.Page = 3
			blocked, cmd = testkit.Press(blocked, "s")
			if cmd != nil || blocked.Err == "" || len(b.Calls) != 0 {
				t.Fatal("empty setup applied")
			}

			for _, id := range providers {
				m.Cursor = slices.Index(session.ProviderIDs, id)
				m, _ = testkit.Press(m, "enter")
			}
			m, cmd = testkit.Press(m, "tab")
			if cmd != nil || m.Page != 1 || len(m.Draft.Providers) != len(providers) {
				t.Fatal("explicit selection did not continue")
			}
		})
	}
}

func TestSavedAndImportedSelections(t *testing.T) {
	for _, installed := range []bool{true, false} {
		m := app.New(&testkit.FakeBackend{}, t.TempDir())
		saved := install.Settings{
			Providers: []string{"claude", "codex"},
			ByProvider: map[string]install.ProviderSettings{
				"claude": {Requested: []string{"ticket-to-plan", "plan-review"}, FullTemplate: true},
				"codex":  {Requested: []string{"ticket-to-plan", "plan-review"}, FullTemplate: true},
			},
		}
		next, _ := m.Update(app.Loaded{Catalog: testkit.SelectionCatalog(), Status: install.Status{Desired: saved, Installed: installed}})
		m = next.(app.Model)
		if m.Wizard || m.Dirty() || !slices.Equal(m.Draft.Providers, saved.Providers) || !slices.Equal(m.Draft.Requested, saved.ForProvider("codex").Requested) || !m.Draft.FullTemplate {
			t.Fatal("saved/imported choices changed")
		}
	}
}

func TestBundlesChildrenAndRequiredHelpers(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Catalog, m.Page = testkit.SelectionCatalog(), 1
	rows := m.SkillRows()
	if len(rows) != 3 || rows[0].Category != "productivity" {
		t.Fatal("categories not grouped")
	}
	m, _ = testkit.Press(m, "right")
	if len(m.SkillRows()) != 5 {
		t.Fatal("category did not expand")
	}
	m, _ = testkit.Press(m, "space")
	if m.Selected()["commit-message"] == "" || m.Selected()["concise-output"] == "" {
		t.Fatal("bundle did not select children")
	}
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	if m.Selected()["commit-message"] != "" || strings.Contains(strings.Join(m.SelectionLines(), "\n"), "[x] ▾ productivity") {
		t.Fatal("child deselection did not clear bundle checkbox")
	}

	m.ToggleSkill("ticket-to-plan")
	if m.Selected()["plan-review"] != "required" {
		t.Fatal("helper not selected automatically")
	}
	m.ToggleSkill("plan-review")
	if m.Selected()["plan-review"] != "required" || !strings.Contains(m.Notice, "ticket-to-plan") {
		t.Fatal("required helper was removed or unexplained")
	}
	if len(b.Calls) != 0 {
		t.Fatal("editing invoked backend")
	}

	m.Status.Observed = map[string][]string{"codex": {"ticket-to-plan", "plan-review"}}
	m.ToggleSkill("ticket-to-plan")
	if m.Selected()["plan-review"] != "retained" {
		t.Fatal("parent removal lost installed helper")
	}
	m.ToggleSkill("plan-review")
	if m.Selected()["plan-review"] != "" || !slices.Contains(m.Removed, "plan-review") {
		t.Fatal("unused helper cannot be explicitly removed")
	}
}

func TestToggleAllAndAutomaticConcise(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page, m.Draft.Concise = testkit.SelectionCatalog(), 1, true
	m, _ = testkit.Press(m, "a")
	if len(m.Selected()) != 4 || m.Selected()["plan-review"] != "required" {
		t.Fatal("toggle all missed dependency closure")
	}
	m.Status.Observed = map[string][]string{"codex": {"plan-review", "concise-output"}}
	m, _ = testkit.Press(m, "a")
	if m.Selected()["plan-review"] != "retained" || m.Selected()["concise-output"] != "automatic" || m.Selected()["ticket-to-plan"] != "" {
		t.Fatal("toggle all removed retained/automatic helpers")
	}
	m.ToggleSkill("concise-output")
	if !strings.Contains(m.Notice, "Global settings") || m.Selected()["concise-output"] != "automatic" {
		t.Fatal("automatic concise removal was not blocked")
	}
}

func TestRemovalsHaveSingleApplyConfirmation(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Saved.Providers = []string{"codex", "claude"}
	m.Preview.Confirmation = true
	m.Preview.Operations = []install.Operation{{Provider: "codex", Action: "remove", Name: "ticket-to-plan"}}
	if dialogs := m.Confirmations(); len(dialogs) != 1 || dialogs[0].Text != "Apply the reviewed changes? [y/N]" {
		t.Fatal(dialogs)
	}
	review := strings.Join(m.ReviewItems().Lines(), "\n")
	for _, text := range []string{"Remove", "ticket-to-plan", "Agent configuration"} {
		if !strings.Contains(review, text) {
			t.Fatalf("missing %q: %s", text, review)
		}
	}
}

func TestBackendProviderSelectionAndPreservation(t *testing.T) {
	m, root := testkit.Installation(t)
	m.Draft.Providers = []string{"codex"}
	m.Draft.Requested = []string{"ticket-to-plan"}
	m = testkit.SaveFixture(t, m)
	codex := filepath.Join(root, "agents", "skills", "agent-toolkit")
	claude := filepath.Join(root, "claude", "skills")
	testkit.AssertFile(t, filepath.Join(codex, "plan-review", "SKILL.md"), true)
	user := filepath.Join(root, "codex", "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(user), 0755); err != nil {
		t.Fatal(err)
	}
	managed, err := os.ReadFile(user)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(user, append([]byte("User instructions\n"), managed...), 0644); err != nil {
		t.Fatal(err)
	}

	m.Draft.Providers = session.Add(m.Draft.Providers, "claude")
	m.FocusProvider("claude")
	m.ToggleSkill("ticket-to-plan")
	m = testkit.SaveFixture(t, m)
	testkit.AssertFile(t, filepath.Join(claude, "ticket-to-plan", "SKILL.md"), true)
	m.ToggleSkill("ticket-to-plan")
	m = testkit.SaveFixture(t, m)
	active, other := claude, codex
	if m.Provider() == "codex" {
		active, other = codex, claude
	}
	testkit.AssertFile(t, filepath.Join(active, "ticket-to-plan"), false)
	testkit.AssertFile(t, filepath.Join(other, "ticket-to-plan"), true)
	for _, dir := range []string{codex, claude} {
		testkit.AssertFile(t, filepath.Join(dir, "plan-review", "SKILL.md"), true)
	}
	if m.Provider() == "codex" {
		m.FocusProvider("claude")
	} else {
		m.FocusProvider("codex")
	}
	m.ToggleSkill("ticket-to-plan")
	m = testkit.SaveFixture(t, m)
	m.ToggleSkill("plan-review")
	m.Draft.Providers = []string{"codex"}
	m = testkit.SaveFixture(t, m)
	testkit.AssertFile(t, filepath.Join(codex, "plan-review"), false)
	testkit.AssertFile(t, filepath.Join(claude, "plan-review"), false)
	data, err := os.ReadFile(user)
	if err != nil || !strings.HasPrefix(string(data), "User instructions\n") {
		t.Fatalf("user guidance changed: %q, %v", data, err)
	}
	if m.Dirty() {
		t.Fatal("actual applied state not accepted")
	}
}
