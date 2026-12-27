// Package skills resolves the catalog rows and selections used by the skill browser.
package skills

import (
	"slices"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
)

// Catalog preserves the source order of skills within a category.
type Catalog []catalog.Skill

// FromCatalog copies the source entries so the browser can append unavailable skills.
func FromCatalog(source *catalog.Catalog) Catalog {
	return slices.Clone(source.Skills)
}

// Matching filters by optional workflow scope, skill name and description.
func (c Catalog) Matching(scope []string, search string) Catalog {
	query := strings.ToLower(strings.TrimSpace(search))
	var matches Catalog
	for _, s := range c {
		if scope != nil && !slices.Contains(scope, s.Name) {
			continue
		}
		if query == "" || strings.Contains(strings.ToLower(s.Name+" "+s.Description), query) {
			matches = append(matches, s)
		}
	}
	return matches
}

// Names returns the skill names in catalog order.
func (c Catalog) Names() []string {
	var names []string
	for _, s := range c {
		names = append(names, s.Name)
	}
	return names
}

// Row represents a selectable skill or a category containing the matching skills.
type Row struct {
	Provider, Category, Name string
	Members                  []string
}

// Expanded resolves provider-specific folds before the category default.
func Expanded(expanded map[string]bool, provider, category string, scoped bool) bool {
	if value, ok := expanded[provider+"/"+category]; ok {
		return value
	}
	return scoped || expanded[category]
}

// Rows groups matches by category and reveals matching skills during search.
func (c Catalog) Rows(provider string, scope []string, search string, expanded map[string]bool) []Row {
	groups := map[string][]string{}
	var categories []string
	for _, s := range c.Matching(scope, search) {
		if _, ok := groups[s.Category]; !ok {
			categories = append(categories, s.Category)
		}
		groups[s.Category] = append(groups[s.Category], s.Name)
	}
	slices.Sort(categories)
	var rows []Row
	for _, category := range categories {
		members := groups[category]
		rows = append(rows, Row{Provider: provider, Category: category, Members: members})
		if search != "" || Expanded(expanded, provider, category, scope != nil) {
			for _, name := range members {
				rows = append(rows, Row{Provider: provider, Name: name})
			}
		}
	}
	return rows
}
