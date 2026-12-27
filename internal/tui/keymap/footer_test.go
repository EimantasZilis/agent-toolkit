package keymap

import "testing"

func TestFooterKeepsWholeActions(t *testing.T) {
	got := WithExit("Enter toggle · s save · / search", "q Quit", 32)
	if got != "Enter toggle · s save · q Quit" {
		t.Fatalf("unexpected footer %q", got)
	}
}
