package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/timjonez/task-cli/internal/model"
)

func formatDue(due *string) string {
	if due == nil || *due == "" {
		return "-"
	}
	today := time.Now().Local().Format("2006-01-02")
	if *due == today {
		return "today"
	}
	if *due < today {
		return *due + " (overdue)"
	}
	return *due
}

func formatLabels(labels []string) string {
	if len(labels) == 0 {
		return ""
	}
	return strings.Join(labels, ",")
}

func printIssueTable(w io.Writer, issues []model.Issue) {
	if len(issues) == 0 {
		fmt.Fprintln(w, "(no issues)")
		return
	}

	// Column headers
	type row struct {
		key, status, prio, due, title, labels string
	}
	rows := make([]row, 0, len(issues))
	for _, iss := range issues {
		rows = append(rows, row{
			key:    iss.Key(),
			status: iss.Status,
			prio:   iss.Priority,
			due:    formatDue(iss.DueOn),
			title:  iss.Title,
			labels: formatLabels(iss.Labels),
		})
	}

	widths := [6]int{3, 6, 4, 3, 5, 6} // min for headers
	headers := [6]string{"Key", "Status", "Prio", "Due", "Title", "Labels"}
	for _, r := range rows {
		vals := [6]string{r.key, r.status, r.prio, r.due, r.title, r.labels}
		for i, v := range vals {
			if len(v) > widths[i] {
				widths[i] = len(v)
			}
		}
	}

	printAligned := func(cols [6]string) {
		fmt.Fprintf(w, "%-*s  %-*s  %-*s  %-*s  %-*s  %s\n",
			widths[0], cols[0],
			widths[1], cols[1],
			widths[2], cols[2],
			widths[3], cols[3],
			widths[4], cols[4],
			cols[5],
		)
	}
	printAligned(headers)
	for _, r := range rows {
		printAligned([6]string{r.key, r.status, r.prio, r.due, r.title, r.labels})
	}
}

func printProjectTable(w io.Writer, projects []model.Project) {
	if len(projects) == 0 {
		fmt.Fprintln(w, "(no projects)")
		return
	}
	keyW, nameW := 3, 4
	for _, p := range projects {
		if len(p.Key) > keyW {
			keyW = len(p.Key)
		}
		if len(p.Name) > nameW {
			nameW = len(p.Name)
		}
	}
	fmt.Fprintf(w, "%-*s  %-*s  %s\n", keyW, "Key", nameW, "Name", "Archived")
	for _, p := range projects {
		arch := ""
		if p.Archived {
			arch = "yes"
		}
		fmt.Fprintf(w, "%-*s  %-*s  %s\n", keyW, p.Key, nameW, p.Name, arch)
	}
}

func printIssueDetail(w io.Writer, iss *model.Issue, comments []model.Comment, showComments bool) {
	due := formatDue(iss.DueOn)
	fmt.Fprintf(w, "%s  %s  %s  due %s\n", iss.Key(), iss.Status, iss.Priority, due)
	fmt.Fprintln(w, iss.Title)
	fmt.Fprintln(w)
	if len(iss.Labels) > 0 {
		fmt.Fprintf(w, "Labels: %s\n\n", formatLabels(iss.Labels))
	}
	if strings.TrimSpace(iss.Description) != "" {
		fmt.Fprintln(w, "Description:")
		for _, line := range strings.Split(iss.Description, "\n") {
			fmt.Fprintf(w, "  %s\n", line)
		}
		fmt.Fprintln(w)
	}
	if showComments {
		fmt.Fprintln(w, "Comments:")
		if len(comments) == 0 {
			fmt.Fprintln(w, "  (none)")
			return
		}
		for _, c := range comments {
			// created_at is RFC3339; show local-ish short form
			ts := c.CreatedAt
			if t, err := time.Parse(time.RFC3339, c.CreatedAt); err == nil {
				ts = t.Local().Format("2006-01-02 15:04")
			}
			edited := ""
			if c.UpdatedAt != c.CreatedAt {
				edited = " (edited)"
			}
			fmt.Fprintf(w, "  #%d  %s%s\n", c.ID, ts, edited)
			for _, line := range strings.Split(c.Body, "\n") {
				fmt.Fprintf(w, "      %s\n", line)
			}
			fmt.Fprintln(w)
		}
	}
}

func printCommentList(w io.Writer, comments []model.Comment) {
	if len(comments) == 0 {
		fmt.Fprintln(w, "(no comments)")
		return
	}
	for _, c := range comments {
		ts := c.CreatedAt
		if t, err := time.Parse(time.RFC3339, c.CreatedAt); err == nil {
			ts = t.Local().Format("2006-01-02 15:04")
		}
		fmt.Fprintf(w, "#%d  %s\n", c.ID, ts)
		for _, line := range strings.Split(c.Body, "\n") {
			fmt.Fprintf(w, "  %s\n", line)
		}
		fmt.Fprintln(w)
	}
}
