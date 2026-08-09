package store_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/timjonez/task-cli/internal/model"
	"github.com/timjonez/task-cli/internal/store"
)

func openTestDB(t *testing.T) *store.Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestMigrateIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.db")
	s1, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s1.Close()
	s2, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s2.Close()
}

func TestProjectCRUD(t *testing.T) {
	s := openTestDB(t)
	p, err := s.CreateProject("ENG", "Engineering", "day job")
	if err != nil {
		t.Fatal(err)
	}
	if p.Key != "ENG" || p.NextIssueNumber != 1 {
		t.Fatalf("unexpected project: %+v", p)
	}

	_, err = s.CreateProject("eng", "dup", "")
	if !errors.Is(err, store.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}

	if _, err := s.RenameProject("ENG", "Eng Team"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetProjectArchived("ENG", true); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListProjects(false)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("expected archived hidden, got %d", len(list))
	}
	list, err = s.ListProjects(true)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 with --all, got %d %v", len(list), err)
	}

	if err := s.DeleteProject("ENG", false); err != nil {
		t.Fatal(err)
	}
}

func TestIssueLifecycle(t *testing.T) {
	s := openTestDB(t)
	if _, err := s.CreateProject("ENG", "Engineering", ""); err != nil {
		t.Fatal(err)
	}

	i1, err := s.CreateIssue(store.CreateIssueInput{
		ProjectKey: "ENG",
		Title:      "First",
		Priority:   model.PriorityHigh,
		Labels:     []string{"backend"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if i1.Key() != "ENG-1" || i1.Status != model.StatusTodo {
		t.Fatalf("got %+v", i1)
	}
	if len(i1.Labels) != 1 || i1.Labels[0] != "backend" {
		t.Fatalf("labels: %v", i1.Labels)
	}

	i2, err := s.CreateIssue(store.CreateIssueInput{ProjectKey: "eng", Title: "Second"})
	if err != nil {
		t.Fatal(err)
	}
	if i2.Key() != "ENG-2" {
		t.Fatalf("expected ENG-2, got %s", i2.Key())
	}

	// default list hides done
	open, err := s.ListIssues(store.IssueListFilter{Status: "open", ProjectKey: "ENG"})
	if err != nil || len(open) != 2 {
		t.Fatalf("open list: %d %v", len(open), err)
	}

	done, err := s.SetIssueStatus("ENG", 1, model.StatusDone)
	if err != nil {
		t.Fatal(err)
	}
	if done.CompletedAt == nil {
		t.Fatal("expected completed_at set")
	}
	open, err = s.ListIssues(store.IssueListFilter{Status: "open", ProjectKey: "ENG"})
	if err != nil || len(open) != 1 {
		t.Fatalf("after done open=%d err=%v", len(open), err)
	}

	re, err := s.SetIssueStatus("ENG", 1, model.StatusTodo)
	if err != nil {
		t.Fatal(err)
	}
	if re.CompletedAt != nil {
		t.Fatal("expected completed_at cleared on reopen")
	}

	// archived project blocks create
	if _, err := s.SetProjectArchived("ENG", true); err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateIssue(store.CreateIssueInput{ProjectKey: "ENG", Title: "nope"})
	if !errors.Is(err, store.ErrArchived) {
		t.Fatalf("expected archived, got %v", err)
	}
	if _, err := s.SetProjectArchived("ENG", false); err != nil {
		t.Fatal(err)
	}

	// delete guard
	if err := s.DeleteProject("ENG", false); !errors.Is(err, store.ErrNotEmpty) {
		t.Fatalf("expected not empty, got %v", err)
	}
	if err := s.DeleteProject("ENG", true); err != nil {
		t.Fatal(err)
	}
}

func TestComments(t *testing.T) {
	s := openTestDB(t)
	if _, err := s.CreateProject("ENG", "Engineering", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateIssue(store.CreateIssueInput{ProjectKey: "ENG", Title: "Work"}); err != nil {
		t.Fatal(err)
	}

	c1, err := s.AddComment("ENG", 1, "first note")
	if err != nil {
		t.Fatal(err)
	}
	c2, err := s.AddComment("ENG", 1, "second note")
	if err != nil {
		t.Fatal(err)
	}
	if c1.ID >= c2.ID {
		t.Fatalf("ids should increase: %d %d", c1.ID, c2.ID)
	}

	list, err := s.ListComments("ENG", 1)
	if err != nil || len(list) != 2 {
		t.Fatalf("list: %d %v", len(list), err)
	}
	if list[0].Body != "first note" || list[1].Body != "second note" {
		t.Fatalf("order wrong: %+v", list)
	}

	_, err = s.AddComment("ENG", 1, "   ")
	if !errors.Is(err, store.ErrInvalid) {
		t.Fatalf("expected invalid empty, got %v", err)
	}

	edited, err := s.EditComment(c1.ID, "updated")
	if err != nil {
		t.Fatal(err)
	}
	if edited.Body != "updated" || edited.UpdatedAt == edited.CreatedAt {
		// UpdatedAt may equal CreatedAt if same second — allow equal but body must change
		if edited.Body != "updated" {
			t.Fatalf("edit failed: %+v", edited)
		}
	}

	if err := s.DeleteIssue("ENG", 1); err != nil {
		t.Fatal(err)
	}
	_, err = s.GetComment(c1.ID)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected cascade delete, got %v", err)
	}
}

func TestDueAndLabelFilters(t *testing.T) {
	s := openTestDB(t)
	if _, err := s.CreateProject("HOME", "Home", ""); err != nil {
		t.Fatal(err)
	}
	today := store.LocalToday()
	past := "2000-01-01"
	_, err := s.CreateIssue(store.CreateIssueInput{
		ProjectKey: "HOME",
		Title:      "Overdue one",
		DueOn:      &past,
		Labels:     []string{"chore"},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateIssue(store.CreateIssueInput{
		ProjectKey: "HOME",
		Title:      "Due today",
		DueOn:      &today,
		Priority:   model.PriorityUrgent,
	})
	if err != nil {
		t.Fatal(err)
	}

	overdue, err := s.ListIssues(store.IssueListFilter{
		Overdue: true,
		Today:   today,
		Status:  "open",
	})
	if err != nil || len(overdue) != 1 || overdue[0].Title != "Overdue one" {
		t.Fatalf("overdue: %+v %v", overdue, err)
	}

	todays, err := s.ListIssues(store.IssueListFilter{
		DueToday: true,
		Today:    today,
		Status:   "open",
	})
	if err != nil || len(todays) != 1 {
		t.Fatalf("today: %d %v", len(todays), err)
	}

	labeled, err := s.ListIssues(store.IssueListFilter{Label: "chore", Status: "open"})
	if err != nil || len(labeled) != 1 {
		t.Fatalf("label: %d %v", len(labeled), err)
	}

	high, err := s.ListIssues(store.IssueListFilter{Priority: model.PriorityUrgent, Status: "open"})
	if err != nil || len(high) != 1 {
		t.Fatalf("priority: %d %v", len(high), err)
	}
}
