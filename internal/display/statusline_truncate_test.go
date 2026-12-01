package display

import "testing"

func TestTruncateStatusText(t *testing.T) {
	// No truncation needed when the text fits within max.
	if got := truncateStatusText("short.go", 20); got != "short.go" {
		t.Fatalf("no-trunc: got %q", got)
	}
	// max <= 0 leaves the text unchanged.
	if got := truncateStatusText("short.go", 0); got != "short.go" {
		t.Fatalf("zero-max: got %q", got)
	}
	// A long path is truncated to exactly max display cells with an ellipsis.
	long := "/very/long/path/to/file.go"
	got := truncateStatusText(long, 10)
	if got == long {
		t.Fatalf("expected truncation, got unchanged %q", got)
	}
	if r := []rune(got); len(r) != 10 {
		t.Fatalf("expected 10 cells, got %d (%q)", len(r), got)
	}
	// max == 1 yields only the ellipsis.
	if got := truncateStatusText("abc", 1); got != "\u2026" {
		t.Fatalf("max1: got %q", got)
	}
}