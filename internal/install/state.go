package install

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const stateFile = "config/state.json"

type installationState struct {
	Settings  Settings  `json:"settings"`
	Inventory inventory `json:"inventory"`
}

type inventory struct {
	Source    Provenance          `json:"source"`
	Providers map[string][]string `json:"providers"`
}

func digest(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
func exists(path string) bool   { _, err := os.Lstat(path); return !os.IsNotExist(err) }
func regularOrAbsent(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return problem("invalid_state", path, "expected regular file")
	}
	return nil
}
func unique(names []string) []string {
	seen := map[string]bool{}
	var result []string
	for _, name := range names {
		if !seen[name] {
			seen[name] = true
			result = append(result, name)
		}
	}
	sort.Strings(result)
	return result
}
func contains(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}

func validSettings(settings Settings) error {
	for provider, preferences := range settings.ByProvider {
		if !slices.Contains(providerIDs[:], provider) || !slices.Contains(settings.Providers, provider) {
			return problem("invalid_settings", "", "unexpected provider settings: "+provider)
		}
		for _, name := range slices.Concat(preferences.Requested, preferences.Retained) {
			if !validName.MatchString(name) {
				return problem("invalid_settings", "", "invalid skill: "+name)
			}
		}
	}
	for _, provider := range settings.Providers {
		if _, ok := settings.ByProvider[provider]; !ok {
			return problem("invalid_settings", "", "missing provider settings: "+provider)
		}
	}
	if (settings.Output != "" && !filepath.IsAbs(settings.Output)) || strings.ContainsAny(settings.Output, "\n\r\x00") {
		return problem("invalid_settings", settings.Output, "output path must be absolute and single-line")
	}
	return nil
}

func (s *Service) state() (Settings, map[string][]string, bool, error) {
	settings := Settings{}
	applied := make(map[string][]string, len(providerIDs))
	for _, provider := range providerIDs {
		applied[provider] = []string{}
	}
	dir := filepath.Join(s.Root, "config")
	if info, err := os.Lstat(dir); err == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
		return settings, nil, false, problem("invalid_state", dir, "state directory must be a real directory")
	} else if err != nil && !os.IsNotExist(err) {
		return settings, nil, false, err
	}
	path := filepath.Join(s.Root, stateFile)
	if err := regularOrAbsent(path); err != nil {
		return settings, nil, false, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return settings, applied, false, nil
	}
	if err != nil {
		return settings, nil, false, err
	}

	var state installationState
	if err := decodeStrict(data, &state); err != nil {
		return settings, nil, true, fmt.Errorf("decode %s: %w", path, err)
	}
	settings = state.Settings
	if settings.ByProvider == nil || settings.Providers == nil {
		return settings, nil, true, problem("invalid_state", path, "missing provider settings")
	}
	if err := validSettings(settings); err != nil {
		return settings, nil, true, err
	}
	inv := state.Inventory
	if !validProvenance(inv.Source) || len(inv.Providers) != len(providerIDs) {
		return settings, nil, true, problem("invalid_state", path, "invalid inventory")
	}
	for _, provider := range providerIDs {
		names, ok := inv.Providers[provider]
		if !ok {
			return settings, nil, true, problem("invalid_state", path, "missing provider")
		}
		for _, name := range names {
			if !validName.MatchString(name) {
				return settings, nil, true, problem("invalid_state", path, "invalid skill identity")
			}
		}
	}
	return settings, inv.Providers, true, nil
}

func stateBytes(settings Settings, applied map[string][]string, source Provenance) ([]byte, error) {
	settings.Providers = append([]string{}, unique(settings.Providers)...)
	providers := make(map[string][]string, len(providerIDs))
	for _, provider := range providerIDs {
		providers[provider] = append([]string{}, applied[provider]...)
	}
	state := installationState{Settings: settings, Inventory: inventory{Providers: providers, Source: source}}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
