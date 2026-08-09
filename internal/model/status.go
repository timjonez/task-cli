package model

// Issue status values (global fixed workflow).
const (
	StatusBacklog    = "backlog"
	StatusTodo       = "todo"
	StatusInProgress = "in_progress"
	StatusDone       = "done"
	StatusCancelled  = "cancelled"
)

// ValidStatuses is the full set of allowed status values.
var ValidStatuses = []string{
	StatusBacklog,
	StatusTodo,
	StatusInProgress,
	StatusDone,
	StatusCancelled,
}

// IsValidStatus reports whether s is a known status.
func IsValidStatus(s string) bool {
	for _, v := range ValidStatuses {
		if s == v {
			return true
		}
	}
	return false
}

// IsTerminal reports whether status is done or cancelled.
func IsTerminal(status string) bool {
	return status == StatusDone || status == StatusCancelled
}

// IsOpen reports whether status is not terminal.
func IsOpen(status string) bool {
	return !IsTerminal(status)
}
