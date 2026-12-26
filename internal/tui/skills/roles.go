package skills

import (
	"slices"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

// Helpers identifies the skills retained as installation helpers.
func (c Catalog) Helpers() map[string]bool {
	helpers := map[string]bool{"concise-output": true}
	for _, s := range c {
		for _, h := range s.Helpers {
			helpers[h] = true
		}
	}
	return helpers
}

// Roles resolves the editable selection, installed helpers and transitive dependencies.
func (c Catalog) Roles(draft install.ProviderSettings, removed, observed, applied []string) map[string]string {
	roles := map[string]string{}
	for _, name := range draft.Requested {
		roles[name] = "requested"
	}
	for _, name := range draft.Retained {
		if !slices.Contains(removed, name) && roles[name] == "" {
			roles[name] = "retained"
		}
	}
	helpers := c.Helpers()
	for _, inventory := range [][]string{observed, applied} {
		for _, name := range inventory {
			if helpers[name] && !slices.Contains(removed, name) && roles[name] == "" {
				roles[name] = "retained"
			}
		}
	}
	if draft.Concise {
		roles["concise-output"] = "automatic"
	}

	// Resolve transitively, retaining a required role even when a helper was
	// also explicitly requested. A parent must be removed before its helper.
	for changed := true; changed; {
		changed = false
		for _, s := range c {
			if roles[s.Name] == "" {
				continue
			}
			for _, h := range s.Helpers {
				if roles[h] == "" {
					changed = true
				}
				if roles[h] != "automatic" {
					roles[h] = "required"
				}
			}
		}
	}
	return roles
}

// Details explains why a skill is retained or required.
func (c Catalog) Details(name string, roles map[string]string, observed []string) string {
	switch roles[name] {
	case "required":
		var reasons []string
		for _, parent := range c {
			if roles[parent.Name] == "" || !slices.Contains(parent.Helpers, name) {
				continue
			}
			state := "selected"
			if slices.Contains(observed, parent.Name) {
				state = "installed"
			}
			reasons = append(reasons, "Required by the "+state+" "+parent.Name+" skill")
		}
		return strings.Join(reasons, "; ")
	case "retained":
		return "Previously installed; kept until explicitly removed"
	case "automatic":
		return "Included by Concise replies in Global settings"
	}
	return ""
}
