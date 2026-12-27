package workflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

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

// Content holds validated workflows and group descriptions from one checkout.
type Content struct {
	Guides       []Guide
	descriptions map[string]string
}

// GroupDescription supplies the preview for a skill category.
func (c Content) GroupDescription(name string) string {
	if description, ok := c.descriptions[name]; ok {
		return description
	}
	return "Skills grouped under " + name + "."
}

// Load reads the display content alongside the selected skill catalog.
func Load(c *catalog.Catalog) (Content, error) {
	files := os.DirFS(filepath.Join(c.Root, ".agents", "catalog"))
	groups, err := readContent[group](files, "groups.json")
	if err != nil {
		return Content{}, err
	}
	descriptions, err := groupDescriptions(groups, c)
	if err != nil {
		return Content{}, err
	}
	guides, err := readContent[Guide](files, "workflows.json")
	if err != nil {
		return Content{}, err
	}
	if err := validateGuides(guides, c); err != nil {
		return Content{}, err
	}
	return Content{Guides: guides, descriptions: descriptions}, nil
}

func groupDescriptions(groups []group, c *catalog.Catalog) (map[string]string, error) {
	categories := map[string]bool{}
	for _, s := range c.Skills {
		categories[s.Category] = true
	}
	descriptions := map[string]string{}
	for _, g := range groups {
		if _, ok := descriptions[g.Name]; ok {
			return nil, fmt.Errorf("groups.json: duplicate group %q", g.Name)
		}
		if !categories[g.Name] {
			return nil, fmt.Errorf("groups.json: unknown group %q", g.Name)
		}
		if strings.TrimSpace(g.Description) == "" {
			return nil, fmt.Errorf("groups.json: missing description for group %q", g.Name)
		}
		descriptions[g.Name] = g.Description
	}
	for _, s := range c.Skills {
		if _, ok := descriptions[s.Category]; !ok {
			return nil, fmt.Errorf("groups.json: missing description for group %q", s.Category)
		}
	}
	return descriptions, nil
}

func validateGuides(guides []Guide, c *catalog.Catalog) error {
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
