package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/timjonez/task-cli/internal/model"
)

// CreateIssueInput is the payload for creating an issue.
type CreateIssueInput struct {
	ProjectKey  string
	Title       string
	Description string
	Status      string
	Priority    string
	DueOn       *string
	Labels      []string
}

// IssueListFilter controls issue listing.
type IssueListFilter struct {
	ProjectKey  string // optional
	Status      string // concrete status, "open", "all", or empty (=open)
	Priority    string // optional
	Label       string // optional
	Overdue     bool
	DueToday    bool
	DueThisWeek bool
	Today       string // YYYY-MM-DD local today (required if due filters set)
	WeekEnd     string // YYYY-MM-DD end of week window
}

// CreateIssue allocates the next number and inserts the issue (+ labels) in one transaction.
func (s *Store) CreateIssue(in CreateIssueInput) (*model.Issue, error) {
	if in.Title == "" {
		return nil, fmt.Errorf("%w: title must not be empty", ErrInvalid)
	}
	if in.Status == "" {
		in.Status = model.StatusTodo
	}
	if !model.IsValidStatus(in.Status) {
		return nil, fmt.Errorf("%w: invalid status %q", ErrInvalid, in.Status)
	}
	if model.IsTerminal(in.Status) {
		return nil, fmt.Errorf("%w: cannot create issue in terminal status %q", ErrInvalid, in.Status)
	}
	if in.Priority == "" {
		in.Priority = model.PriorityNone
	}
	if !model.IsValidPriority(in.Priority) {
		return nil, fmt.Errorf("%w: invalid priority %q", ErrInvalid, in.Priority)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		projectID int64
		archived  int
		number    int
		projKey   string
	)
	err = tx.QueryRow(
		`SELECT id, key, archived, next_issue_number FROM projects WHERE key = ? COLLATE NOCASE`,
		in.ProjectKey,
	).Scan(&projectID, &projKey, &archived, &number)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: project %s", ErrNotFound, strings.ToUpper(in.ProjectKey))
	}
	if err != nil {
		return nil, err
	}
	if archived != 0 {
		return nil, fmt.Errorf("%w: project %s is archived", ErrArchived, strings.ToUpper(projKey))
	}

	now := nowUTC()
	var completedAt any
	res, err := tx.Exec(
		`INSERT INTO issues (project_id, number, title, description, status, priority, due_on, completed_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		projectID, number, in.Title, in.Description, in.Status, in.Priority, in.DueOn, completedAt, now, now,
	)
	if err != nil {
		return nil, err
	}
	issueID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(
		`UPDATE projects SET next_issue_number = ?, updated_at = ? WHERE id = ?`,
		number+1, now, projectID,
	); err != nil {
		return nil, err
	}

	if err := attachLabelsTx(tx, issueID, in.Labels); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetIssueByKey(strings.ToUpper(projKey), number)
}

// GetIssueByKey loads an issue by project key + number.
func (s *Store) GetIssueByKey(projectKey string, number int) (*model.Issue, error) {
	row := s.db.QueryRow(
		`SELECT i.id, i.project_id, p.key, i.number, i.title, i.description, i.status, i.priority,
		        i.due_on, i.completed_at, i.created_at, i.updated_at
		 FROM issues i
		 JOIN projects p ON p.id = i.project_id
		 WHERE p.key = ? COLLATE NOCASE AND i.number = ?`,
		projectKey, number,
	)
	iss, err := scanIssue(row)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%w: issue %s", ErrNotFound, model.FormatIssueKey(projectKey, number))
		}
		return nil, err
	}
	labels, err := s.labelsForIssue(iss.ID)
	if err != nil {
		return nil, err
	}
	iss.Labels = labels
	return iss, nil
}

// GetIssueByID loads an issue by internal id.
func (s *Store) GetIssueByID(id int64) (*model.Issue, error) {
	row := s.db.QueryRow(
		`SELECT i.id, i.project_id, p.key, i.number, i.title, i.description, i.status, i.priority,
		        i.due_on, i.completed_at, i.created_at, i.updated_at
		 FROM issues i
		 JOIN projects p ON p.id = i.project_id
		 WHERE i.id = ?`, id,
	)
	iss, err := scanIssue(row)
	if err != nil {
		return nil, err
	}
	labels, err := s.labelsForIssue(iss.ID)
	if err != nil {
		return nil, err
	}
	iss.Labels = labels
	return iss, nil
}

// ListIssues returns issues matching the filter.
func (s *Store) ListIssues(f IssueListFilter) ([]model.Issue, error) {
	var (
		conds []string
		args  []any
	)

	status := f.Status
	if status == "" {
		status = "open"
	}
	switch status {
	case "open":
		conds = append(conds, `i.status NOT IN ('done','cancelled')`)
	case "all":
		// no status filter
	default:
		if !model.IsValidStatus(status) {
			return nil, fmt.Errorf("%w: invalid status %q", ErrInvalid, status)
		}
		conds = append(conds, `i.status = ?`)
		args = append(args, status)
	}

	if f.ProjectKey != "" {
		conds = append(conds, `p.key = ? COLLATE NOCASE`)
		args = append(args, f.ProjectKey)
	}
	if f.Priority != "" {
		if !model.IsValidPriority(f.Priority) {
			return nil, fmt.Errorf("%w: invalid priority %q", ErrInvalid, f.Priority)
		}
		conds = append(conds, `i.priority = ?`)
		args = append(args, f.Priority)
	}
	if f.Label != "" {
		conds = append(conds, `EXISTS (
			SELECT 1 FROM issue_labels il
			JOIN labels l ON l.id = il.label_id
			WHERE il.issue_id = i.id AND l.name = ? COLLATE NOCASE
		)`)
		args = append(args, f.Label)
	}
	if f.Overdue {
		conds = append(conds, `i.due_on IS NOT NULL AND i.due_on < ? AND i.status NOT IN ('done','cancelled')`)
		args = append(args, f.Today)
	}
	if f.DueToday {
		conds = append(conds, `i.due_on = ?`)
		args = append(args, f.Today)
	}
	if f.DueThisWeek {
		conds = append(conds, `i.due_on IS NOT NULL AND i.due_on >= ? AND i.due_on <= ?`)
		args = append(args, f.Today, f.WeekEnd)
	}

	q := `SELECT i.id, i.project_id, p.key, i.number, i.title, i.description, i.status, i.priority,
	             i.due_on, i.completed_at, i.created_at, i.updated_at
	      FROM issues i
	      JOIN projects p ON p.id = i.project_id`
	if len(conds) > 0 {
		q += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	q += ` ORDER BY p.key COLLATE NOCASE, i.number`

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Issue
	for rows.Next() {
		iss, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *iss)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range out {
		labels, err := s.labelsForIssue(out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Labels = labels
	}
	return out, nil
}

// UpdateIssueFields patches mutable issue fields. Nil pointer means "leave unchanged".
type UpdateIssueFields struct {
	Title       *string
	Description *string
	Priority    *string
	DueOn       **string // pointer to pointer: nil=unchanged, &nil=clear, &date=set
	AddLabels   []string
	RmLabels    []string
}

// UpdateIssue applies field patches.
func (s *Store) UpdateIssue(projectKey string, number int, fields UpdateIssueFields) (*model.Issue, error) {
	iss, err := s.GetIssueByKey(projectKey, number)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	title := iss.Title
	if fields.Title != nil {
		if strings.TrimSpace(*fields.Title) == "" {
			return nil, fmt.Errorf("%w: title must not be empty", ErrInvalid)
		}
		title = *fields.Title
	}
	desc := iss.Description
	if fields.Description != nil {
		desc = *fields.Description
	}
	priority := iss.Priority
	if fields.Priority != nil {
		if !model.IsValidPriority(*fields.Priority) {
			return nil, fmt.Errorf("%w: invalid priority %q", ErrInvalid, *fields.Priority)
		}
		priority = *fields.Priority
	}
	dueOn := iss.DueOn
	if fields.DueOn != nil {
		dueOn = *fields.DueOn
	}

	now := nowUTC()
	if _, err := tx.Exec(
		`UPDATE issues SET title = ?, description = ?, priority = ?, due_on = ?, updated_at = ? WHERE id = ?`,
		title, desc, priority, dueOn, now, iss.ID,
	); err != nil {
		return nil, err
	}

	if len(fields.AddLabels) > 0 {
		if err := attachLabelsTx(tx, iss.ID, fields.AddLabels); err != nil {
			return nil, err
		}
	}
	for _, name := range fields.RmLabels {
		if _, err := tx.Exec(
			`DELETE FROM issue_labels WHERE issue_id = ? AND label_id = (
				SELECT id FROM labels WHERE name = ? COLLATE NOCASE
			)`, iss.ID, name,
		); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetIssueByKey(projectKey, number)
}

// SetIssueStatus updates status and completed_at rules.
func (s *Store) SetIssueStatus(projectKey string, number int, status string) (*model.Issue, error) {
	if !model.IsValidStatus(status) {
		return nil, fmt.Errorf("%w: invalid status %q", ErrInvalid, status)
	}
	iss, err := s.GetIssueByKey(projectKey, number)
	if err != nil {
		return nil, err
	}

	now := nowUTC()
	var completedAt any
	if model.IsTerminal(status) {
		if iss.CompletedAt != nil {
			completedAt = *iss.CompletedAt
		} else {
			completedAt = now
		}
	} else {
		completedAt = nil
	}

	if _, err := s.db.Exec(
		`UPDATE issues SET status = ?, completed_at = ?, updated_at = ? WHERE id = ?`,
		status, completedAt, now, iss.ID,
	); err != nil {
		return nil, err
	}
	return s.GetIssueByKey(projectKey, number)
}

// DeleteIssue hard-deletes an issue (labels/comments cascade).
func (s *Store) DeleteIssue(projectKey string, number int) error {
	iss, err := s.GetIssueByKey(projectKey, number)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(`DELETE FROM issues WHERE id = ?`, iss.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: issue %s", ErrNotFound, iss.Key())
	}
	return nil
}

func scanIssue(row scannable) (*model.Issue, error) {
	iss := &model.Issue{}
	var dueOn, completedAt sql.NullString
	err := row.Scan(
		&iss.ID, &iss.ProjectID, &iss.ProjectKey, &iss.Number, &iss.Title, &iss.Description,
		&iss.Status, &iss.Priority, &dueOn, &completedAt, &iss.CreatedAt, &iss.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: issue", ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	iss.ProjectKey = strings.ToUpper(iss.ProjectKey)
	if dueOn.Valid {
		iss.DueOn = &dueOn.String
	}
	if completedAt.Valid {
		iss.CompletedAt = &completedAt.String
	}
	return iss, nil
}

func (s *Store) labelsForIssue(issueID int64) ([]string, error) {
	rows, err := s.db.Query(
		`SELECT l.name FROM labels l
		 JOIN issue_labels il ON il.label_id = l.id
		 WHERE il.issue_id = ?
		 ORDER BY l.name COLLATE NOCASE`, issueID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		names = append(names, n)
	}
	return names, rows.Err()
}

func attachLabelsTx(tx *sql.Tx, issueID int64, labels []string) error {
	for _, raw := range labels {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		var labelID int64
		err := tx.QueryRow(`SELECT id FROM labels WHERE name = ? COLLATE NOCASE`, name).Scan(&labelID)
		if errors.Is(err, sql.ErrNoRows) {
			res, err := tx.Exec(`INSERT INTO labels (name) VALUES (?)`, name)
			if err != nil {
				return err
			}
			labelID, err = res.LastInsertId()
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO issue_labels (issue_id, label_id) VALUES (?, ?)`,
			issueID, labelID,
		); err != nil {
			return err
		}
	}
	return nil
}

// LocalToday returns today's date in the local timezone as YYYY-MM-DD.
func LocalToday() string {
	return time.Now().Local().Format("2006-01-02")
}

// LocalWeekEnd returns the date 6 days after today (7-day window inclusive).
func LocalWeekEnd() string {
	return time.Now().Local().AddDate(0, 0, 6).Format("2006-01-02")
}
