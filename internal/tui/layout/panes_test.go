package layout

import "testing"

func TestPaneAllocationKeepsBothRegions(t *testing.T) {
	for _, kind := range []PaneKind{Skills, Workflow} {
		for _, width := range []int{20, 40, 80, 89, 90, 99, 100, 180} {
			for height := 2; height <= 20; height++ {
				p := Allocate(width, height, kind)
				if p.ListHeight < 1 || p.PreviewHeight < 1 {
					t.Fatalf("missing pane at %dx%d: %+v", width, height, p)
				}
			}
		}
	}
}
