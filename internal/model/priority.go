package model

// Issue priority values.
const (
	PriorityNone   = "none"
	PriorityLow    = "low"
	PriorityMed    = "med"
	PriorityHigh   = "high"
	PriorityUrgent = "urgent"
)

// ValidPriorities is the full set of allowed priority values.
var ValidPriorities = []string{
	PriorityNone,
	PriorityLow,
	PriorityMed,
	PriorityHigh,
	PriorityUrgent,
}

// IsValidPriority reports whether p is a known priority.
func IsValidPriority(p string) bool {
	for _, v := range ValidPriorities {
		if p == v {
			return true
		}
	}
	return false
}
