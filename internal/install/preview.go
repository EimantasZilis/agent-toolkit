package install

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
)

// Preview resolves configure, refresh or uninstall without mutations.
func (s *Service) Preview(ctx context.Context, request Request) (Preview, error) {
	status, err := s.Status(ctx)
	if err != nil {
		return Preview{}, err
	}
	inputs, source, err := s.captureSource()
	if err != nil {
		return Preview{}, err
	}
	snapshot, err := os.MkdirTemp("", "agent-toolkit-source-")
	if err != nil {
		return Preview{}, err
	}
	defer os.RemoveAll(snapshot)
	if err := writePayload(filepath.Join(snapshot, ".agents"), inputs); err != nil {
		return Preview{}, err
	}
	c, err := catalog.Load(snapshot)
	if err != nil {
		return Preview{}, err
	}
	if request.Intent == "" {
		request.Intent = Configure
	}
	desired := request.Desired
	switch request.Intent {
	case Configure:
	case Refresh:
		if !status.Installed {
			return Preview{}, problem("setup_required", "", "no saved installation")
		}
		desired = status.Desired
		request.RemovedByProvider = nil
	case Uninstall:
		desired = Settings{}
		request.RemovedByProvider = nil
	default:
		return Preview{}, problem("invalid_intent", "", string(request.Intent))
	}
	if err := validSettings(desired); err != nil {
		return Preview{}, err
	}
	desired.Providers = unique(desired.Providers)
	selections := map[string][]string{}
	var selected []string
	profiles := make(map[string]ProviderSettings, len(desired.Providers))
	for _, provider := range desired.Providers {
		preferences, names, err := resolveSelection(c, desired.ForProvider(provider), status, provider, request.RemovedByProvider[provider])
		if err != nil {
			return Preview{}, err
		}
		profiles[provider], selections[provider] = preferences, names
		selected = append(selected, names...)
	}
	desired.ByProvider = profiles
	selected = unique(selected)
	preview := Preview{Request: request, Desired: desired, Revision: status.Revision, Source: source, payloads: map[string]payload{}}
	preview.guidance = map[string]string{}
	for _, provider := range desired.Providers {
		block, err := s.guidanceBlockFrom(snapshot, provider, desired.ByProvider[provider], desired.Output)
		if err != nil {
			return Preview{}, err
		}
		preview.guidance[provider] = block
	}
	preview.SelectionByProvider = map[string][]Selection{}
	for _, provider := range desired.Providers {
		preferences := desired.ByProvider[provider]
		for _, name := range selections[provider] {
			role := "required"
			if contains(preferences.Requested, name) {
				role = "requested"
			} else if preferences.Concise && name == "concise-output" {
				role = "automatic"
			} else if contains(preferences.Retained, name) {
				role = "retained"
			}
			preview.SelectionByProvider[provider] = append(preview.SelectionByProvider[provider], Selection{name, role})
		}
	}
	add := func(op Operation) {
		if op.Action == "conflict" && op.Reason == "" {
			op.Reason = s.conflictReason(op.Path)
			op.Recovery = "Back up local edits and restore the matching managed installation and state, then preview again."
		}
		preview.Operations = append(preview.Operations, op)
		if op.Action == "conflict" {
			preview.Conflicts = append(preview.Conflicts, op)
		}
		if strings.HasPrefix(op.Action, "remove") || op.Action == "strip-guidance" {
			preview.Confirmation = true
		}
	}
	for _, provider := range providerIDs {
		if err := ctx.Err(); err != nil {
			return Preview{}, err
		}
		selected := selections[provider]
		root, guidance := s.destinations(provider)
		base := s.Homes.Agents
		if provider == "claude" {
			base = s.Homes.Claude
		}
		guidanceBase := s.Homes.Codex
		if provider == "claude" {
			guidanceBase = s.Homes.Claude
		}
		if !realDirectoryPath(root, base) || !realDirectoryPath(filepath.Dir(guidance), guidanceBase) {
			add(Operation{Provider: provider, Action: "conflict", Name: "skills", Path: root, Reason: "Installation parent is inaccessible, symlinked, or not a real directory.", Recovery: "Inspect the provider paths and restore real directories before retrying."})
			continue
		}
		if contains(desired.Providers, provider) {
			for _, name := range selected {
				expected, err := skillPayload(c, name, provider, root, s.Root, selected)
				if err != nil {
					return Preview{}, err
				}
				preview.payloads[provider+"/"+name] = expected
				path := filepath.Join(root, name)
				action, err := s.skillAction(path, expected)
				if err != nil {
					return Preview{}, err
				}
				add(Operation{Provider: provider, Action: action, Name: name, Path: path})
			}
		}
		for _, name := range unique(append(append([]string(nil), status.Observed[provider]...), status.Applied[provider]...)) {
			if contains(desired.Providers, provider) && contains(selected, name) {
				continue
			}
			path := filepath.Join(root, name)
			action := "conflict"
			if s.safeCopied(path) {
				action = "remove"
			}
			if request.Intent == Refresh {
				return Preview{}, problem("setup_required", path, "refresh would remove a skill; review setup")
			}
			add(Operation{Provider: provider, Action: action, Name: name, Path: path})
		}
		op, err := s.planGuidance(provider, desired, preview.guidance[provider])
		if err != nil {
			return Preview{}, err
		}
		if op != nil {
			add(*op)
		}
	}
	if request.Intent == Uninstall {
		preview.Confirmation = true
	}
	if request.Intent == Refresh && preview.Confirmation {
		return Preview{}, problem("setup_required", "", "refresh would remove managed content; review setup")
	}
	preview.Native, err = s.nativeNotice(c, selected)
	if err != nil {
		return Preview{}, err
	}
	preview.Changes, err = s.contentChanges(preview)
	if err != nil {
		return Preview{}, err
	}
	if err := s.checkFailure("after-payload"); err != nil {
		return Preview{}, err
	}
	revision, err := s.revision()
	if err != nil {
		return Preview{}, err
	}
	if revision != status.Revision {
		return Preview{}, problem("stale_revision", "", "source or destination changed during payload preparation")
	}
	preview.seal = previewSignature(preview)
	return preview, nil
}

func (s *Service) skillAction(path string, expected payload) (string, error) {
	if !exists(path) {
		return "install", nil
	}
	if s.safeCopied(path) {
		actual, err := readTree(path)
		if err != nil {
			return "", err
		}
		delete(actual, markerName)
		if payloadDigest(expected) == payloadDigest(actual) {
			return "keep", nil
		}
		return "update", nil
	}
	return "conflict", nil
}

func previewSignature(p Preview) string {
	data, err := json.Marshal(struct {
		Preview  Preview
		Payloads map[string]payload
		Guidance map[string]string
	}{p, p.payloads, p.guidance})
	if err != nil {
		return ""
	}
	return digest(data)
}

func resolveSelection(c *catalog.Catalog, desired ProviderSettings, status Status, provider string, removed []string) (ProviderSettings, []string, error) {
	var err error
	desired.Requested = unique(desired.Requested)
	desired.Retained = append([]string(nil), desired.Retained...)
	for _, name := range append(append([]string(nil), desired.Requested...), desired.Retained...) {
		if _, err := c.Lookup(name); err != nil {
			return ProviderSettings{}, nil, problem("setup_required", "", err.Error())
		}
	}
	var required []string
	if len(desired.Requested) > 0 {
		required, err = c.Select(strings.Join(desired.Requested, " "), desired.Concise)
		if err != nil {
			return ProviderSettings{}, nil, err
		}
	}
	installed := append([]string(nil), status.Applied[provider]...)
	installed = append(installed, status.Observed[provider]...)
	for _, skill := range c.Skills {
		for _, helper := range skill.Helpers {
			if contains(installed, helper) && !contains(removed, helper) && !contains(required, helper) {
				desired.Retained = append(desired.Retained, helper)
			}
		}
	}
	if status.Desired.ForProvider(provider).Concise && !desired.Concise && contains(installed, "concise-output") && !contains(removed, "concise-output") {
		desired.Retained = append(desired.Retained, "concise-output")
	}
	for _, name := range removed {
		if !validName.MatchString(name) {
			return ProviderSettings{}, nil, problem("invalid_settings", "", "invalid removed skill: "+name)
		}
		desired.Requested = without(desired.Requested, name)
		desired.Retained = without(desired.Retained, name)
	}
	desired.Retained = unique(desired.Retained)
	names := append(append([]string(nil), desired.Requested...), desired.Retained...)
	var selected []string
	if len(names) > 0 || desired.Concise {
		if len(names) == 0 {
			names = []string{"concise-output"}
		}
		selected, err = c.Select(strings.Join(names, " "), desired.Concise)
		if err != nil {
			return ProviderSettings{}, nil, problem("setup_required", "", err.Error())
		}
	}
	for _, name := range removed {
		if contains(selected, name) {
			return ProviderSettings{}, nil, problem("required_helper", "", "remove parents requiring "+name+" first")
		}
	}

	return desired, selected, nil
}

func without(names []string, removed string) []string {
	var result []string
	for _, name := range names {
		if name != removed {
			result = append(result, name)
		}
	}
	return result
}

// String describes the action and number of operations for diagnostics.
func (p Preview) String() string {
	return fmt.Sprintf("%s: %d operations (%d conflicts)", p.Request.Intent, len(p.Operations), len(p.Conflicts))
}
