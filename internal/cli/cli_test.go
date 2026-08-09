package cli_test

import (
	"bytes"
	"encoding/json"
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
	if !strings.Contains(errb, "not found") {
		t.Fatalf("expected not found on stderr, got %q", errb)
	}
	// missing project
	_, errb, code = run(t, db, "create", "NOPE", "x")
	if code == 0 {
		t.Fatal("expected missing project error")
	}
	_ = errb
}

func TestJSONMode(t *testing.T) {
	db := filepath.Join(t.TempDir(), "t.db")

	out, errb, code := run(t, db, "--json", "project", "create", "ENG", "Engineering")
	if code != 0 {
		t.Fatalf("project create: %s", errb)
	}
	var proj map[string]any
	if err := json.Unmarshal([]byte(out), &proj); err != nil {
		t.Fatalf("json: %v out=%q", err, out)
	}
	if proj["key"] != "ENG" || proj["name"] != "Engineering" {
		t.Fatalf("project: %v", proj)
	}

	out, errb, code = run(t, db, "--json", "create", "ENG", "Wire OAuth", "--priority", "high", "-l", "backend")
	if code != 0 {
		t.Fatalf("create: %s", errb)
	}
	var iss map[string]any
	if err := json.Unmarshal([]byte(out), &iss); err != nil {
		t.Fatalf("json: %v out=%q", err, out)
	}
	if iss["key"] != "ENG-1" || iss["status"] != "todo" {
		t.Fatalf("issue: %v", iss)
	}
	labels, ok := iss["labels"].([]any)
	if !ok || len(labels) != 1 || labels[0] != "backend" {
		t.Fatalf("labels: %v", iss["labels"])
	}
	if _, has := iss["comments"]; has {
		t.Fatalf("create should omit comments field: %v", iss)
	}

	out, errb, code = run(t, db, "--json", "list", "ENG")
	if code != 0 {
		t.Fatalf("list: %s", errb)
	}
	var list []map[string]any
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatalf("list json: %v out=%q", err, out)
	}
	if len(list) != 1 || list[0]["key"] != "ENG-1" {
		t.Fatalf("list: %v", list)
	}

	out, errb, code = run(t, db, "--json", "comment", "add", "ENG-1", "-d", "Need PKCE")
	if code != 0 {
		t.Fatalf("comment: %s", errb)
	}
	var cmt map[string]any
	if err := json.Unmarshal([]byte(out), &cmt); err != nil {
		t.Fatalf("comment json: %v", err)
	}
	if cmt["body"] != "Need PKCE" || cmt["issue_key"] != "ENG-1" {
		t.Fatalf("comment: %v", cmt)
	}

	out, errb, code = run(t, db, "--json", "show", "ENG-1")
	if code != 0 {
		t.Fatalf("show: %s", errb)
	}
	if err := json.Unmarshal([]byte(out), &iss); err != nil {
		t.Fatalf("show json: %v", err)
	}
	comments, ok := iss["comments"].([]any)
	if !ok || len(comments) != 1 {
		t.Fatalf("show comments: %v", iss["comments"])
	}

	out, errb, code = run(t, db, "--json", "start", "ENG-1")
	if code != 0 {
		t.Fatalf("start: %s", errb)
	}
	if err := json.Unmarshal([]byte(out), &iss); err != nil {
		t.Fatal(err)
	}
	if iss["status"] != "in_progress" {
		t.Fatalf("status: %v", iss["status"])
	}

	// JSON error on stderr
	_, errb, code = run(t, db, "--json", "show", "ENG-99")
	if code == 0 {
		t.Fatal("expected error")
	}
	var jerr map[string]any
	if err := json.Unmarshal([]byte(errb), &jerr); err != nil {
		t.Fatalf("error json: %v errb=%q", err, errb)
	}
	if jerr["code"] != "not_found" {
		t.Fatalf("error code: %v", jerr)
	}

	out, errb, code = run(t, db, "--json", "version")
	if code != 0 {
		t.Fatalf("version: %s", errb)
	}
	var ver map[string]any
	if err := json.Unmarshal([]byte(out), &ver); err != nil || ver["version"] == nil {
		t.Fatalf("version: %q %v", out, err)
	}
}
