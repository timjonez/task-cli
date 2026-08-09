package store

import (
	"fmt"
	"strings"

	"github.com/timjonez/task-cli/internal/model"
)

// ListLabels returns all labels ordered by name.
func (s *Store) ListLabels() ([]model.Label, error) {
	rows, err := s.db.Query(`SELECT id, name FROM labels ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Label
	for rows.Next() {
		var l model.Label
		if err := rows.Scan(&l.ID, &l.Name); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// DeleteLabel removes a label. If in use and force is false, returns ErrNotEmpty.
// With force, detaches from all issues then deletes.
func (s *Store) DeleteLabel(name string, force bool) error {
	var id int64
	err := s.db.QueryRow(`SELECT id FROM labels WHERE name = ? COLLATE NOCASE`, name).Scan(&id)
	if err != nil {
		return fmt.Errorf("%w: label %q", ErrNotFound, name)
	}

	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM issue_labels WHERE label_id = ?`, id).Scan(&count); err != nil {
		return err
	}
	if count > 0 && !force {
		return fmt.Errorf("%w: label %q is in use; use --force to detach and delete", ErrNotEmpty, name)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM issue_labels WHERE label_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM labels WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// NormalizeLabelName trims whitespace.
func NormalizeLabelName(name string) string {
	return strings.TrimSpace(name)
}
