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

type inventory struct {
	Source    Provenance          `json:"source"`
	Version   int                 `json:"schema_version"`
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

const settingsVersion = "5"
const inventoryVersion = 3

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
	settingsPath, inventoryPath := filepath.Join(dir, "settings.env"), filepath.Join(dir, "inventory.json")
	for _, path := range []string{settingsPath, inventoryPath} {
		if err := regularOrAbsent(path); err != nil {
			return settings, nil, false, err
		}
	}
	if !exists(settingsPath) && !exists(inventoryPath) {
		return settings, applied, false, nil
	}
	if !exists(settingsPath) || !exists(inventoryPath) {
		return settings, nil, false, problem("invalid_state", dir, "restore settings and inventory together")
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return settings, nil, true, err
	}
	values := map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return settings, nil, true, problem("invalid_state", settingsPath, "malformed settings row")
		}
		if _, found := values[key]; found {
			return settings, nil, true, problem("invalid_state", settingsPath, "duplicate key: "+key)
		}
		values[key] = value
	}
	if values["STATE_VERSION"] != settingsVersion {
		return settings, nil, true, problem("invalid_state", settingsPath, "unsupported settings version")
	}
	for _, key := range []string{"PROVIDERS", "MARKDOWN_OUTPUT_PATH", "PROVIDER_SETTINGS"} {
		if _, ok := values[key]; !ok {
			return settings, nil, true, problem("invalid_state", settingsPath, "missing key: "+key)
		}
	}
	if len(values) != 4 {
		return settings, nil, true, problem("invalid_state", settingsPath, "unexpected settings key")
	}
	settings.Providers = strings.Fields(values["PROVIDERS"])
	settings.Output = values["MARKDOWN_OUTPUT_PATH"]
	if err := decodeStrict([]byte(values["PROVIDER_SETTINGS"]), &settings.ByProvider); err != nil {
		return settings, nil, true, fmt.Errorf("decode provider settings: %w", err)
	}
	if err := validSettings(settings); err != nil {
		return settings, nil, true, err
	}
	data, err = os.ReadFile(inventoryPath)
	if err != nil {
		return settings, nil, true, err
	}
	var inv inventory
	if err := decodeStrict(data, &inv); err != nil {
		return settings, nil, true, fmt.Errorf("decode inventory: %w", err)
	}
	if inv.Version != inventoryVersion || !validProvenance(inv.Source) || len(inv.Providers) != len(providerIDs) {
		return settings, nil, true, problem("invalid_state", inventoryPath, "invalid inventory schema")
	}
	for _, provider := range providerIDs {
		names, ok := inv.Providers[provider]
		if !ok {
			return settings, nil, true, problem("invalid_state", inventoryPath, "missing provider")
		}
		for _, name := range names {
			if !validName.MatchString(name) {
				return settings, nil, true, problem("invalid_state", inventoryPath, "invalid skill identity")
			}
		}
	}
	return settings, inv.Providers, true, nil
}

func settingsBytes(settings Settings) []byte {
	profiles, _ := json.Marshal(settings.ByProvider)
	return fmt.Appendf(nil, "STATE_VERSION=%s\nPROVIDERS=%s\nMARKDOWN_OUTPUT_PATH=%s\nPROVIDER_SETTINGS=%s\n",
		settingsVersion, strings.Join(unique(settings.Providers), " "), settings.Output, profiles)
}

func inventoryBytes(applied map[string][]string, source Provenance) ([]byte, error) {
	providers := make(map[string][]string, len(providerIDs))
	for _, provider := range providerIDs {
		providers[provider] = append([]string{}, applied[provider]...)
	}
	inv := inventory{Version: inventoryVersion, Providers: providers, Source: source}
	data, err := json.MarshalIndent(inv, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
