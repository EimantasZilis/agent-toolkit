package install

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestSharedOutputDirectoryRollback(t *testing.T) {
	s := testService(t)
	initial := Settings{Providers: []string{"codex", "claude"}, ByProvider: map[string]ProviderSettings{"codex": {}, "claude": {}}}
	before := applyFor(t, s, previewFor(t, s, Request{Desired: initial}))
	initial.Output = filepath.Join(s.Root, "new outputs", "shared")
	plan := previewFor(t, s, Request{Desired: initial})
	injected := errors.New("output rollback")
	s.fail = func(point string) error {
		if point == "after-settings" {
			return injected
		}
		return nil
	}
	if _, err := s.Apply(context.Background(), plan, Confirmations{CreateOutput: true}); !errors.Is(err, injected) {
		t.Fatal(err)
	}
	s.fail = nil
	status, err := s.Status(context.Background())
	if err != nil || status.Revision != before.Revision || exists(filepath.Join(s.Root, "new outputs")) {
		t.Fatal("rollback retained output changes", err)
	}
}
