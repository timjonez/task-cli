package cli

import "testing"

func TestParseDue(t *testing.T) {
	d, err := parseDue("2026-08-08", false)
	if err != nil || d == nil || *d != "2026-08-08" {
		t.Fatalf("got %v %v", d, err)
	}
	d, err = parseDue("today", false)
	if err != nil || d == nil {
		t.Fatal(err)
	}
	d, err = parseDue("+3d", false)
	if err != nil || d == nil {
		t.Fatal(err)
	}
	d, err = parseDue("none", true)
	if err != nil || d != nil {
		t.Fatalf("clear: %v %v", d, err)
	}
	if _, err := parseDue("nope", false); err == nil {
		t.Fatal("expected error")
	}
}
