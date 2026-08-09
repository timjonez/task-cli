package model

// Label is a freeform many-to-many tag on issues.
type Label struct {
	ID   int64
	Name string
}
