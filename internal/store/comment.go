package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/timjonez/task-cli/internal/model"
)

// AddComment appends a comment to an issue identified by KEY-N.
func (s *Store) AddComment(projectKey string, number int, body string) (*model.Comment, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, fmt.Errorf("%w: comment body must not be empty", ErrInvalid)
	}
	iss, err := s.GetIssueByKey(projectKey, number)
	if err != nil {
		return nil, err
	}
	now := nowUTC()
	res, err := s.db.Exec(
		`INSERT INTO comments (issue_id, body, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		iss.ID, body, now, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetComment(id)
}

// GetComment loads a comment by global id.
func (s *Store) GetComment(id int64) (*model.Comment, error) {
	c := &model.Comment{}
	err := s.db.QueryRow(
		`SELECT id, issue_id, body, created_at, updated_at FROM comments WHERE id = ?`, id,
	).Scan(&c.ID, &c.IssueID, &c.Body, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: comment #%d", ErrNotFound, id)
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ListComments returns comments for an issue, oldest first.
func (s *Store) ListComments(projectKey string, number int) ([]model.Comment, error) {
	iss, err := s.GetIssueByKey(projectKey, number)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(
		`SELECT id, issue_id, body, created_at, updated_at FROM comments
		 WHERE issue_id = ? ORDER BY id ASC`, iss.ID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Comment
	for rows.Next() {
		var c model.Comment
		if err := rows.Scan(&c.ID, &c.IssueID, &c.Body, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListCommentsByIssueID returns comments for an internal issue id, oldest first.
func (s *Store) ListCommentsByIssueID(issueID int64) ([]model.Comment, error) {
	rows, err := s.db.Query(
		`SELECT id, issue_id, body, created_at, updated_at FROM comments
		 WHERE issue_id = ? ORDER BY id ASC`, issueID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Comment
	for rows.Next() {
		var c model.Comment
		if err := rows.Scan(&c.ID, &c.IssueID, &c.Body, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// EditComment updates a comment body.
func (s *Store) EditComment(id int64, body string) (*model.Comment, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, fmt.Errorf("%w: comment body must not be empty", ErrInvalid)
	}
	res, err := s.db.Exec(
		`UPDATE comments SET body = ?, updated_at = ? WHERE id = ?`,
		body, nowUTC(), id,
	)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, fmt.Errorf("%w: comment #%d", ErrNotFound, id)
	}
	return s.GetComment(id)
}

// DeleteComment hard-deletes a comment.
func (s *Store) DeleteComment(id int64) error {
	res, err := s.db.Exec(`DELETE FROM comments WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: comment #%d", ErrNotFound, id)
	}
	return nil
}
