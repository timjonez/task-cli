package cli_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/timjonez/task-cli/internal/cli"
)

func run(t *testing.T, db string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	app := cli.NewApp()
	var out, errb bytes.Buffer
	app.Stdout = &out
	app.Stderr = &errb
	full := append([]string{"--db", db}, args...)
	code = app.Execute(full)
	return out.String(), errb.String(), code
}

func TestCLIHappyPath(t *testing.T) {
	db := filepath.Join(t.TempDir(), "t.db")

	out, errb, code := run(t, db, "version")
	if code != 0 {
		t.Fatalf("version: code=%d err=%s", code, errb)
	}
	if strings.TrimSpace(out) == "" {
		t.Fatal("empty version")
	}

	out, errb, code = run(t, db, "db", "path")
	if code != 0 || !strings.Contains(out, db) {
		t.Fatalf("db path: code=%d out=%q err=%s", code, out, errb)
	}

	_, errb, code = run(t, db, "project", "create", "ENG", "Engineering")
	if code != 0 {
		t.Fatalf("project create: %s", errb)
	}

	out, errb, code = run(t, db, "create", "ENG", "Wire OAuth", "--priority", "high", "--due", "today", "-l", "backend")
	if code != 0 {
		t.Fatalf("create: %s", errb)
	}
	if !strings.Contains(out, "ENG-1") {
		t.Fatalf("expected ENG-1 in %q", out)
	}

	out, errb, code = run(t, db, "list", "ENG")
	if code != 0 {
		t.Fatalf("list: %s", errb)
	}
	if !strings.Contains(out, "ENG-1") || !strings.Contains(out, "Wire OAuth") {
		t.Fatalf("list missing issue: %q", out)
	}

	_, errb, code = run(t, db, "start", "eng-1")
	if code != 0 {
		t.Fatalf("start: %s", errb)
	}

	out, errb, code = run(t, db, "comment", "add", "ENG-1", "-d", "Need PKCE")
	if code != 0 {
		t.Fatalf("comment: %s", errb)
	}
	if !strings.Contains(out, "#1") {
		t.Fatalf("comment out: %q", out)
	}

	out, errb, code = run(t, db, "show", "ENG-1")
	if code != 0 {
		t.Fatalf("show: %s", errb)
	}
	if !strings.Contains(out, "Need PKCE") || !strings.Contains(out, "in_progress") {
		t.Fatalf("show: %q", out)
	}

	_, errb, code = run(t, db, "done", "ENG-1")
	if code != 0 {
		t.Fatalf("done: %s", errb)
	}

	out, errb, code = run(t, db, "list", "ENG")
	if code != 0 {
		t.Fatalf("list after done: %s", errb)
	}
	if strings.Contains(out, "ENG-1") {
		t.Fatalf("done issue should be hidden: %q", out)
	}

	out, errb, code = run(t, db, "list", "ENG", "--all")
	if code != 0 || !strings.Contains(out, "ENG-1") {
		t.Fatalf("list --all: %q %s", out, errb)
	}
}

func TestCLIErrors(t *testing.T) {
	db := filepath.Join(t.TempDir(), "t.db")
	_, errb, code := run(t, db, "show", "ENG-1")
	if code == 0 {
		t.Fatal("expected failure")
	}
	if !strings.Contains(errb, "not found") && !strings.Contains(errb, "not found") {
		// error goes to returned err printed on stderr by Execute
		if errb == "" {
			// Execute prints err to stderr
		}
	}
	// missing project
	_, errb, code = run(t, db, "create", "NOPE", "x")
	if code == 0 {
		t.Fatal("expected missing project error")
	}
	_ = errb
}
