package model

// Issue is a unit of work identified publicly as KEY-N (e.g. ENG-12).
type Issue struct {
	ID          int64
	ProjectID   int64
	ProjectKey  string // denormalized for display
	Number      int
	Title       string
	Description string
	Status      string
	Priority    string
	DueOn       *string // YYYY-MM-DD or nil
	CompletedAt *string
	CreatedAt   string
	UpdatedAt   string
	Labels      []string
}

// Key returns the public identifier KEY-N.
func (i Issue) Key() string {
	return FormatIssueKey(i.ProjectKey, i.Number)
}
