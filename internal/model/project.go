package model

// Project is a container of issues (Linear/Jira-style).
type Project struct {
	ID              int64
	Key             string
	Name            string
	Description     string
	Archived        bool
	NextIssueNumber int
	CreatedAt       string
	UpdatedAt       string
}
