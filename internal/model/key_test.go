package model

import "testing"

func TestParseIssueKey(t *testing.T) {
	ref, err := ParseIssueKey("eng-12")
	if err != nil {
		t.Fatal(err)
	}
	if ref.ProjectKey != "ENG" || ref.Number != 12 {
		t.Fatalf("got %+v", ref)
	}

	if _, err := ParseIssueKey("12"); err == nil {
		t.Fatal("expected error for bare number")
	}
	if _, err := ParseIssueKey("ENG"); err == nil {
		t.Fatal("expected error for key only")
	}
}

func TestNormalizeProjectKey(t *testing.T) {
	k, err := NormalizeProjectKey("eng")
	if err != nil || k != "ENG" {
		t.Fatalf("got %q %v", k, err)
	}
	if _, err := NormalizeProjectKey("1ENG"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := NormalizeProjectKey("TOOLONGKEYX"); err == nil {
		t.Fatal("expected too long error")
	}
}
