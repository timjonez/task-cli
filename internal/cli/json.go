package cli

import (
	"encoding/json"
	"errors"

	"github.com/timjonez/task-cli/internal/model"
	"github.com/timjonez/task-cli/internal/store"
)

// JSON DTOs use stable snake_case field names for agents/scripts.

type jsonError struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

type jsonProject struct {
	Key             string `json:"key"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	Archived        bool   `json:"archived"`
	NextIssueNumber int    `json:"next_issue_number"`
	IssueCount      *int   `json:"issue_count,omitempty"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type jsonIssue struct {
	Key         string         `json:"key"`
	ProjectKey  string         `json:"project_key"`
	Number      int            `json:"number"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Status      string         `json:"status"`
	Priority    string         `json:"priority"`
	DueOn       *string        `json:"due_on"`
	CompletedAt *string        `json:"completed_at"`
	Labels      []string       `json:"labels"`
	Comments    *[]jsonComment `json:"comments,omitempty"` // nil = omit (list/create); non-nil = include (show)
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
}

type jsonComment struct {
	ID        int64  `json:"id"`
	IssueID   int64  `json:"issue_id,omitempty"`
	IssueKey  string `json:"issue_key,omitempty"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type jsonLabel struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type jsonDeleted struct {
	Deleted string `json:"deleted"`
}

func (a *App) writeJSON(v any) error {
	enc := json.NewEncoder(a.Stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func (a *App) writeJSONError(err error) {
	_ = a.writeJSONTo(a.Stderr, jsonError{
		Error: err.Error(),
		Code:  errorCode(err),
	})
}

func (a *App) writeJSONTo(w interface{ Write([]byte) (int, error) }, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func errorCode(err error) string {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return "not_found"
	case errors.Is(err, store.ErrConflict):
		return "conflict"
	case errors.Is(err, store.ErrInvalid):
		return "invalid"
	case errors.Is(err, store.ErrNotEmpty):
		return "not_empty"
	case errors.Is(err, store.ErrArchived):
		return "archived"
	default:
		return "error"
	}
}

func projectJSON(p *model.Project, issueCount *int) jsonProject {
	return jsonProject{
		Key:             p.Key,
		Name:            p.Name,
		Description:     p.Description,
		Archived:        p.Archived,
		NextIssueNumber: p.NextIssueNumber,
		IssueCount:      issueCount,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}
}

func projectsJSON(ps []model.Project) []jsonProject {
	out := make([]jsonProject, 0, len(ps))
	for i := range ps {
		out = append(out, projectJSON(&ps[i], nil))
	}
	return out
}

func issueJSON(iss *model.Issue, comments []model.Comment) jsonIssue {
	labels := iss.Labels
	if labels == nil {
		labels = []string{}
	}
	j := jsonIssue{
		Key:         iss.Key(),
		ProjectKey:  iss.ProjectKey,
		Number:      iss.Number,
		Title:       iss.Title,
		Description: iss.Description,
		Status:      iss.Status,
		Priority:    iss.Priority,
		DueOn:       iss.DueOn,
		CompletedAt: iss.CompletedAt,
		Labels:      labels,
		CreatedAt:   iss.CreatedAt,
		UpdatedAt:   iss.UpdatedAt,
	}
	if comments != nil {
		cs := commentsJSON(comments, iss.Key())
		j.Comments = &cs
	}
	return j
}

func issuesJSON(issues []model.Issue) []jsonIssue {
	out := make([]jsonIssue, 0, len(issues))
	for i := range issues {
		out = append(out, issueJSON(&issues[i], nil))
	}
	return out
}

func commentJSON(c *model.Comment, issueKey string) jsonComment {
	return jsonComment{
		ID:        c.ID,
		IssueID:   c.IssueID,
		IssueKey:  issueKey,
		Body:      c.Body,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func commentsJSON(cs []model.Comment, issueKey string) []jsonComment {
	out := make([]jsonComment, 0, len(cs))
	for i := range cs {
		out = append(out, commentJSON(&cs[i], issueKey))
	}
	return out
}

func labelsJSON(ls []model.Label) []jsonLabel {
	out := make([]jsonLabel, 0, len(ls))
	for _, l := range ls {
		out = append(out, jsonLabel{ID: l.ID, Name: l.Name})
	}
	return out
}

// emit prints JSON when --json, otherwise runs human (skipped if quiet unless forceHuman).
func (a *App) emit(jsonVal any, quietOK bool, human func()) error {
	if a.JSON {
		return a.writeJSON(jsonVal)
	}
	if quietOK && a.Quiet {
		return nil
	}
	human()
	return nil
}

// emitAlways always prints (lists); JSON or human.
func (a *App) emitAlways(jsonVal any, human func()) error {
	if a.JSON {
		return a.writeJSON(jsonVal)
	}
	human()
	return nil
}

// deletedJSON builds a delete confirmation payload.
func deletedJSON(what string) jsonDeleted {
	return jsonDeleted{Deleted: what}
}
