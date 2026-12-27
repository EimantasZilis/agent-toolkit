package render

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestMenuTableColumnsAndFocus(t *testing.T) {
	blocks := []Block{Heading("Menu"), Paragraph(""), MenuItem("short", "Short", "First description.", true), MenuItem("long", "Longer action", "Second description.", false)}
	rows := Blocks(blocks, 80, "Action").Rows
	plain := strings.Split(ansi.Strip(strings.Join(rows, "\n")), "\n")
	first := strings.Index(plain[4], "First description.")
	second := strings.Index(plain[5], "Second description.")
	if first < 0 || first != second || first != strings.Index(plain[2], "Description") {
		t.Fatalf("table columns do not align: %q", plain)
	}
	if !strings.Contains(rows[4], Style("First description.", "muted")) ||
		!strings.HasPrefix(rows[4], Style(PadLine("> Short", first-2), "selected")) ||
		!strings.HasPrefix(rows[5], Style("  Longer action   ", "value")) {
		t.Fatalf("table lost label/description roles: %q", rows)
	}
	blocks[2].Entry.Selected, blocks[3].Entry.Selected = false, true
	moved := Blocks(blocks, 80, "Action").Rows
	if len(moved) != len(rows) || strings.Index(ansi.Strip(moved[4]), "First") != first ||
		strings.Index(ansi.Strip(moved[5]), "Second") != second {
		t.Fatal("moving focus changed the table layout")
	}
}

func TestMenuTableWrappingAndEscaping(t *testing.T) {
	for _, width := range []int{1, 4, 20, 53, 54, 80, 120} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			rows := Blocks([]Block{MenuItem("long", "Long 界界 label that wraps across lines", "A description with averylongunbrokenwordthatmustwrap and terminal \x1b[31m bytes.", true)}, width, "Action").Rows
			for _, row := range rows {
				if ansi.StringWidth(row) > width {
					t.Fatalf("row exceeds width %d: %q", width, row)
				}
			}
			if strings.Contains(strings.Join(rows, "\n"), "\x1b[31m") {
				t.Fatal("description injected terminal styles")
			}
			if width >= 20 && width < 54 {
				found := false
				for _, row := range rows {
					plain := ansi.Strip(row)
					if strings.HasPrefix(plain, "    A description") && row == Style(plain, "muted") {
						found = true
					}
				}
				if !found {
					t.Fatal("stacked description lost its indentation or muted style")
				}
			}
		})
	}
}

func TestMenuTableKeepsTabsInProseVisible(t *testing.T) {
	for _, line := range []string{"/checkout/with\ta tab", "\tstatus", "    indented\tdescription"} {
		rows := Blocks([]Block{Paragraph(line)}, 100, "Action").Rows
		if len(rows) != 1 || !strings.Contains(ansi.Strip(rows[0]), `\t`) {
			t.Fatalf("prose tab was mistaken for a table column: %q", rows)
		}
	}
}
