package model

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var issueKeyRE = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9]*)-(\d+)$`)

// IssueRef is a parsed project key + issue number.
type IssueRef struct {
	ProjectKey string
	Number     int
}

// ParseIssueKey parses "ENG-12" (case-insensitive project key).
func ParseIssueKey(s string) (IssueRef, error) {
	s = strings.TrimSpace(s)
	m := issueKeyRE.FindStringSubmatch(s)
	if m == nil {
		return IssueRef{}, fmt.Errorf("invalid issue key %q (want KEY-N, e.g. ENG-12)", s)
	}
	n, err := strconv.Atoi(m[2])
	if err != nil || n < 1 {
		return IssueRef{}, fmt.Errorf("invalid issue key %q (want KEY-N, e.g. ENG-12)", s)
	}
	return IssueRef{
		ProjectKey: strings.ToUpper(m[1]),
		Number:     n,
	}, nil
}

// FormatIssueKey builds KEY-N with uppercase project key.
func FormatIssueKey(projectKey string, number int) string {
	return fmt.Sprintf("%s-%d", strings.ToUpper(projectKey), number)
}

// NormalizeProjectKey uppercases and validates a project key.
func NormalizeProjectKey(key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", fmt.Errorf("project key must not be empty")
	}
	if len(key) > 10 {
		return "", fmt.Errorf("project key %q too long (max 10)", key)
	}
	// Must match SQL CHECK: [A-Za-z][A-Za-z0-9]*
	for i, r := range key {
		if i == 0 {
			if (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') {
				return "", fmt.Errorf("project key %q must start with a letter", key)
			}
			continue
		}
		if (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return "", fmt.Errorf("project key %q may only contain letters and digits", key)
		}
	}
	return strings.ToUpper(key), nil
}
