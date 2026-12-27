package native

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"sort"
)

func marketplacePath(provider string) string {
	if provider == "claude" {
		return ".claude-plugin/marketplace.json"
	}
	return ".agents/plugins/marketplace.json"
}

func writeMarketplace(root, provider string, selections []string, bundles map[string][]string, combined bool) error {
	entries := []map[string]any{}
	for _, selection := range selections {
		name := packageName(selection, bundles)
		path := marketplaceSource(provider, name, combined)
		e := map[string]any{"name": name, "source": path}
		if provider == "codex" {
			e["source"] = map[string]string{"source": "local", "path": path}
			e["policy"] = map[string]string{"installation": "AVAILABLE", "authentication": "ON_INSTALL"}
			e["category"] = "Developer Tools"
		}
		entries = append(entries, e)
	}
	m := map[string]any{"name": "agent-toolkit", "plugins": entries}
	if provider == "claude" {
		m["owner"] = map[string]string{"name": publisher}
	} else {
		m["interface"] = map[string]string{"displayName": "agent-toolkit"}
	}
	if !combined {
		root = filepath.Join(root, provider)
	}
	return writeJSON(filepath.Join(root, marketplacePath(provider)), m)
}

func validateMarketplace(root, provider string, names []string, combined bool) error {
	base := root
	if !combined {
		base = filepath.Join(root, provider)
	}
	var m struct {
		Name    string
		Owner   struct{ Name string }
		Plugins []struct {
			Name   string
			Source json.RawMessage
			Policy map[string]string
		}
	}
	if err := readJSON(filepath.Join(base, marketplacePath(provider)), &m); err != nil {
		return err
	}
	if m.Name != "agent-toolkit" || (provider == "claude" && m.Owner.Name == "") {
		return fmt.Errorf("invalid marketplace identity")
	}
	actual := []string{}
	for _, e := range m.Plugins {
		actual = append(actual, e.Name)
		expected := marketplaceSource(provider, e.Name, combined)
		var path string
		if provider == "codex" {
			var source struct{ Source, Path string }
			if err := json.Unmarshal(e.Source, &source); err != nil {
				return err
			}
			if source.Source != "local" || !reflect.DeepEqual(e.Policy, map[string]string{"installation": "AVAILABLE", "authentication": "ON_INSTALL"}) {
				return fmt.Errorf("invalid marketplace policy")
			}
			path = source.Path
		} else if err := json.Unmarshal(e.Source, &path); err != nil {
			return err
		}
		if path != expected {
			return fmt.Errorf("invalid marketplace source: %s", path)
		}
	}
	sort.Strings(actual)
	if !reflect.DeepEqual(actual, names) {
		return fmt.Errorf("marketplace membership mismatch: %s", provider)
	}
	return nil
}

func marketplaceSource(provider, name string, combined bool) string {
	if combined {
		return "./" + provider + "/plugins/" + name
	}
	return "./plugins/" + name
}
