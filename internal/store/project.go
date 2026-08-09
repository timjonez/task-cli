package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/timjonez/task-cli/internal/model"
)

// CreateProject inserts a new project. key must already be normalized (uppercase).
func (s *Store) CreateProject(key, name, description string) (*model.Project, error) {
	now := nowUTC()
	res, err := s.db.Exec(
		`INSERT INTO projects (key, name, description, archived, next_issue_number, created_at, updated_at)
		 VALUES (?, ?, ?, 0, 1, ?, ?)`,
		key, name, description, now, now,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("%w: project key %s already exists", ErrConflict, key)
		}
		if isCheckViolation(err) {
			return nil, fmt.Errorf("%w: invalid project key %q", ErrInvalid, key)
		}
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetProjectByID(id)
}

// GetProjectByKey loads a project by key (case-insensitive).
func (s *Store) GetProjectByKey(key string) (*model.Project, error) {
	p, err := s.scanProject(s.db.QueryRow(
		`SELECT id, key, name, description, archived, next_issue_number, created_at, updated_at
		 FROM projects WHERE key = ? COLLATE NOCASE`, key,
	))
	if err != nil && errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("%w: project %s", ErrNotFound, strings.ToUpper(key))
	}
	return p, err
}

// GetProjectByID loads a project by internal id.
func (s *Store) GetProjectByID(id int64) (*model.Project, error) {
	return s.scanProject(s.db.QueryRow(
		`SELECT id, key, name, description, archived, next_issue_number, created_at, updated_at
		 FROM projects WHERE id = ?`, id,
	))
}

// ListProjects returns projects. If includeArchived is false, archived are omitted.
func (s *Store) ListProjects(includeArchived bool) ([]model.Project, error) {
	q := `SELECT id, key, name, description, archived, next_issue_number, created_at, updated_at
	      FROM projects`
	if !includeArchived {
		q += ` WHERE archived = 0`
	}
	q += ` ORDER BY key COLLATE NOCASE`
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Project
	for rows.Next() {
		p, err := scanProjectRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

// RenameProject updates the display name only.
func (s *Store) RenameProject(key, newName string) (*model.Project, error) {
	res, err := s.db.Exec(
		`UPDATE projects SET name = ?, updated_at = ? WHERE key = ? COLLATE NOCASE`,
		newName, nowUTC(), key,
	)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, fmt.Errorf("%w: project %s", ErrNotFound, strings.ToUpper(key))
	}
	return s.GetProjectByKey(key)
}

// SetProjectArchived sets the archived flag.
func (s *Store) SetProjectArchived(key string, archived bool) (*model.Project, error) {
	val := 0
	if archived {
		val = 1
	}
	res, err := s.db.Exec(
		`UPDATE projects SET archived = ?, updated_at = ? WHERE key = ? COLLATE NOCASE`,
		val, nowUTC(), key,
	)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, fmt.Errorf("%w: project %s", ErrNotFound, strings.ToUpper(key))
	}
	return s.GetProjectByKey(key)
}

// DeleteProject removes a project. If force is false and issues exist, returns ErrNotEmpty.
func (s *Store) DeleteProject(key string, force bool) error {
	p, err := s.GetProjectByKey(key)
	if err != nil {
		return err
	}

	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM issues WHERE project_id = ?`, p.ID).Scan(&count); err != nil {
		return err
	}
	if count > 0 && !force {
		return fmt.Errorf("%w: project %s has issues; use --force to delete", ErrNotEmpty, p.Key)
	}

	res, err := s.db.Exec(`DELETE FROM projects WHERE id = ?`, p.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: project %s", ErrNotFound, p.Key)
	}
	return nil
}

// CountIssues returns how many issues belong to a project.
func (s *Store) CountIssues(projectID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM issues WHERE project_id = ?`, projectID).Scan(&n)
	return n, err
}

type scannable interface {
	Scan(dest ...any) error
}

func (s *Store) scanProject(row *sql.Row) (*model.Project, error) {
	return scanProjectRow(row)
}

func scanProjectRow(row scannable) (*model.Project, error) {
	p := &model.Project{}
	var archived int
	err := row.Scan(&p.ID, &p.Key, &p.Name, &p.Description, &archived, &p.NextIssueNumber, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: project", ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	p.Key = strings.ToUpper(p.Key)
	p.Archived = archived != 0
	return p, nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") || strings.Contains(msg, "constraint failed")
}

func isCheckViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "check constraint")
}
