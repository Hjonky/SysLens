package tracer

import "testing"

func TestOpenStatusMissingFile(t *testing.T) {
	got := OpenStatus(-2)
	if got != "not_found" {
		t.Errorf("OpenStatus(-2) = %q, want %q", got, "not_found")
	}
}
