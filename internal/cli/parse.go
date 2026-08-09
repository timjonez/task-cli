package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/timjonez/task-cli/internal/model"
)

// parseDue parses due date input: YYYY-MM-DD, today, tomorrow, +Nd, or "none"/"" to clear.
// Returns (nil, nil) when clear is requested via none/empty with allowClear.
func parseDue(s string, allowClear bool) (*string, error) {
	s = strings.TrimSpace(s)
	if s == "" || strings.EqualFold(s, "none") {
		if allowClear {
			return nil, nil
		}
		return nil, fmt.Errorf("due date must not be empty")
	}

	today := time.Now().Local()
	switch strings.ToLower(s) {
	case "today":
		d := today.Format("2006-01-02")
		return &d, nil
	case "tomorrow":
		d := today.AddDate(0, 0, 1).Format("2006-01-02")
		return &d, nil
	}

	if strings.HasPrefix(s, "+") && strings.HasSuffix(strings.ToLower(s), "d") {
		nStr := s[1 : len(s)-1]
		n, err := strconv.Atoi(nStr)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("invalid relative due %q (want +Nd, e.g. +3d)", s)
		}
		d := today.AddDate(0, 0, n).Format("2006-01-02")
		return &d, nil
	}

	if _, err := time.Parse("2006-01-02", s); err != nil {
		return nil, fmt.Errorf("invalid due date %q (want YYYY-MM-DD, today, tomorrow, or +Nd)", s)
	}
	return &s, nil
}

func parseIssueArg(s string) (model.IssueRef, error) {
	return model.ParseIssueKey(s)
}

// readBody resolves comment/description body from -d, -F, or trailing args.
func readBody(flagD, flagF string, args []string) (string, error) {
	set := 0
	if flagD != "" {
		set++
	}
	if flagF != "" {
		set++
	}
	if len(args) > 0 {
		set++
	}
	if set == 0 {
		return "", fmt.Errorf("body required (use -d, -F, or trailing arguments)")
	}
	if set > 1 {
		return "", fmt.Errorf("use only one of -d, -F, or trailing arguments for body")
	}
	if flagD != "" {
		return flagD, nil
	}
	if flagF != "" {
		if flagF == "-" {
			b, err := os.ReadFile("/dev/stdin")
			if err != nil {
				return "", err
			}
			return string(b), nil
		}
		b, err := os.ReadFile(flagF)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	return strings.Join(args, " "), nil
}
