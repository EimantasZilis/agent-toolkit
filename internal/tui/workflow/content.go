package workflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"strings"

	content "github.com/EimantasZilis/agent-toolkit/.agents/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
)

type group struct{ Name, Description string }

func readContent[T any](files fs.FS, name string) ([]T, error) {
	data, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var entries []T
	if err := decoder.Decode(&entries); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if decoder.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("%s: unexpected trailing content", name)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("%s: empty collection", name)
	}
	return entries, nil
}

// Guides reads the bundled workflows in menu order.
func Guides() []Guide {
	guides, err := readContent[Guide](content.Files, "workflows.json")
	if err != nil {
		panic(err)
	}
	return guides
}

var descriptions = func() map[string]string {
	groups, err := readContent[group](content.Files, "groups.json")
	if err != nil {
		panic(err)
	}
	result := map[string]string{}
	for _, g := range groups {
		result[g.Name] = g.Description
	}
	return result
}()

// GroupDescription supplies the preview for a skill category.
func GroupDescription(name string) string {
	if description, ok := descriptions[name]; ok {
		return description
	}
	return "Skills grouped under " + name + "."
}

// Validate checks authored content against the source skill catalog.
func Validate(files fs.FS, c *catalog.Catalog) error {
	groups, err := readContent[group](files, "groups.json")
	if err != nil {
		return err
	}
	categories := map[string]bool{}
	for _, s := range c.Skills {
		categories[s.Category] = true
	}
	seen := map[string]bool{}
	for _, g := range groups {
		if seen[g.Name] {
			return fmt.Errorf("groups.json: duplicate group %q", g.Name)
		}
		if !categories[g.Name] {
			return fmt.Errorf("groups.json: unknown group %q", g.Name)
		}
		if strings.TrimSpace(g.Description) == "" {
			return fmt.Errorf("groups.json: missing description for group %q", g.Name)
		}
		seen[g.Name] = true
	}
	for _, s := range c.Skills {
		if !seen[s.Category] {
			return fmt.Errorf("groups.json: missing description for group %q", s.Category)
		}
	}
	guides, err := readContent[Guide](files, "workflows.json")
	if err != nil {
		return err
	}
	names := map[string]bool{}
	for _, g := range guides {
		if names[g.Name] {
			return fmt.Errorf("workflows.json: duplicate workflow %q", g.Name)
		}
		if strings.TrimSpace(g.Name) == "" || strings.TrimSpace(g.Purpose) == "" {
			return fmt.Errorf("workflows.json: workflow %q requires a name and purpose", g.Name)
		}
		names[g.Name] = true
		if err := validateSteps(g.Steps, c); err != nil {
			return fmt.Errorf("workflows.json: %s: %w", g.Name, err)
		}
	}
	return nil
}

func validateSteps(steps []Step, c *catalog.Catalog) error {
	if len(steps) == 0 {
		return fmt.Errorf("expected at least one step")
	}
	skills := map[string]bool{}
	for i, s := range steps {
		if s.Alternatives != nil {
			if len(s.Alternatives) < 2 || s.Optional || s.Skill+s.Description+s.When+s.Requires+s.Prompt+s.Returns+s.Next != "" {
				return fmt.Errorf("step %d: expected only alternative paths", i+1)
			}
			paths := map[string]bool{}
			for _, p := range s.Alternatives {
				if strings.TrimSpace(p.Name) == "" || paths[p.Name] {
					return fmt.Errorf("step %d: missing or duplicate path name %q", i+1, p.Name)
				}
				paths[p.Name] = true
				if err := validateSteps(p.Steps, c); err != nil {
					return fmt.Errorf("path %q: %w", p.Name, err)
				}
			}
			continue
		}
		if _, err := c.Lookup(s.Skill); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}
		if skills[s.Skill] {
			return fmt.Errorf("duplicate step %q", s.Skill)
		}
		skills[s.Skill] = true
		for _, f := range []struct{ name, value string }{{"description", s.Description}, {"when", s.When}, {"requires", s.Requires}, {"returns", s.Returns}, {"prompt", s.Prompt}} {
			if strings.TrimSpace(f.value) == "" {
				return fmt.Errorf("step %q: missing %s", s.Skill, f.name)
			}
		}
	}
	return nil
}
