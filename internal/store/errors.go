package store

import "errors"

var (
	// ErrNotFound is returned when a row does not exist.
	ErrNotFound = errors.New("not found")
	// ErrConflict is returned on unique constraint violations.
	ErrConflict = errors.New("conflict")
	// ErrInvalid is returned for invalid domain input.
	ErrInvalid = errors.New("invalid")
	// ErrNotEmpty is returned when deleting a non-empty container.
	ErrNotEmpty = errors.New("not empty")
	// ErrArchived is returned when operating on an archived project.
	ErrArchived = errors.New("archived")
)
