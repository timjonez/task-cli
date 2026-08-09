package model

// Comment is a chronological work-log note on an issue.
type Comment struct {
	ID        int64
	IssueID   int64
	Body      string
	CreatedAt string
	UpdatedAt string
}
