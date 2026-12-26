// Package layout computes terminal pane geometry and scrolling windows.
package layout

// Panes preserves the same boundaries for empty, category and skill rows.
// Two body rows can still hold both panes by omitting their divider.
type Panes struct {
	ListWidth, ListHeight, PreviewWidth, PreviewHeight int
	Split, Divider                                     bool
}

// PaneKind selects the proportions used for skill and workflow panes.
type PaneKind uint8

const (
	Skills PaneKind = iota
	Workflow
)

// Allocate divides the available body between a list and its preview.
func Allocate(width, height int, kind PaneKind) Panes {
	threshold := 100
	if kind == Workflow {
		threshold = 90
	}
	p := Panes{ListWidth: width, ListHeight: height, PreviewWidth: width}
	if height <= 1 {
		return p
	}
	if width >= threshold {
		p.Split, p.Divider = true, true
		p.ListWidth = width * 2 / 5
		if kind == Workflow {
			p.ListWidth = width / 3
		}
		p.PreviewWidth, p.PreviewHeight = width-p.ListWidth-3, height
		return p
	}
	p.Divider = height >= 3
	space := height
	if p.Divider {
		space--
	}
	if kind == Skills { // Skills gives more space to the list when stacked.
		p.PreviewHeight = max(1, height/3)
		p.ListHeight = max(1, space-p.PreviewHeight)
	} else {
		p.ListHeight = max(1, height/3)
		p.PreviewHeight = space - p.ListHeight
	}
	return p
}

// Window selects visible rows and pads them to the requested height.
func Window(rows []string, offset, height int) []string {
	start := min(max(0, offset), max(0, len(rows)-height))
	result := append([]string{}, rows[start:min(len(rows), start+height)]...)
	for len(result) < height {
		result = append(result, "")
	}
	return result
}
