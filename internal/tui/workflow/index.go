package workflow

import (
	"fmt"
	"strings"
)

// IndexTable renders the documentation index in workflow menu order.
func IndexTable(guides []Guide) string {
	var table strings.Builder
	table.WriteString("| Workflow | Skill sequence |\n| --- | --- |\n")
	for _, g := range guides {
		fmt.Fprintf(&table, "| %s | %s |\n", strings.ReplaceAll(g.Name, "|", `\|`), sequence(g.Steps))
	}
	return table.String()
}

func sequence(steps []Step) string {
	var parts []string
	for _, s := range steps {
		label := "`" + s.Skill + "`"
		if s.Optional {
			label += " (optional)"
		}
		if len(s.Alternatives) > 0 {
			var paths []string
			for _, p := range s.Alternatives {
				paths = append(paths, sequence(p.Steps))
			}
			label = strings.Join(paths, ", or ")
		}
		parts = append(parts, label)
	}
	return strings.Join(parts, " → ")
}
