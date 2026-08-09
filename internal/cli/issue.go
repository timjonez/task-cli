package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/timjonez/task-cli/internal/model"
	"github.com/timjonez/task-cli/internal/store"
)

func (a *App) issueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "issue",
		Short: "Manage issues",
	}
	cmd.AddCommand(a.issueCreateCmd())
	cmd.AddCommand(a.issueListCmd())
	cmd.AddCommand(a.issueShowCmd())
	cmd.AddCommand(a.issueEditCmd())
	cmd.AddCommand(a.issueStatusCmd())
	cmd.AddCommand(a.issueStatusShortcutCmd("start", model.StatusInProgress))
	cmd.AddCommand(a.issueStatusShortcutCmd("done", model.StatusDone))
	cmd.AddCommand(a.issueStatusShortcutCmd("cancel", model.StatusCancelled))
	cmd.AddCommand(a.issueStatusShortcutCmd("reopen", model.StatusTodo))
	cmd.AddCommand(a.issueRmCmd())

	// Nested comment aliases
	cmt := &cobra.Command{Use: "comment", Short: "Comments on an issue"}
	cmt.AddCommand(a.commentAddCmd())
	cmt.AddCommand(a.commentListCmd())
	cmd.AddCommand(cmt)

	return cmd
}

func (a *App) issueCreateCmd() *cobra.Command {
	var (
		desc     string
		status   string
		priority string
		due      string
		labels   []string
	)
	cmd := &cobra.Command{
		Use:   "create <KEY> <title>",
		Short: "Create an issue in a project",
		// Also registered at root as `taskcli create`
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, err := model.NormalizeProjectKey(args[0])
			if err != nil {
				return err
			}
			var dueOn *string
			if due != "" {
				dueOn, err = parseDue(due, false)
				if err != nil {
					return err
				}
			}
			if status == "" {
				status = model.StatusTodo
			}
			if priority == "" {
				priority = model.PriorityNone
			}
			return a.withStore(func(s *store.Store) error {
				iss, err := s.CreateIssue(store.CreateIssueInput{
					ProjectKey:  key,
					Title:       args[1],
					Description: desc,
					Status:      status,
					Priority:    priority,
					DueOn:       dueOn,
					Labels:      labels,
				})
				if err != nil {
					return err
				}
				return a.emit(issueJSON(iss, nil), true, func() {
					fmt.Fprintf(a.Stdout, "Created %s  %s\n", iss.Key(), iss.Title)
				})
			})
		},
	}
	cmd.Flags().StringVarP(&desc, "description", "d", "", "issue description")
	cmd.Flags().StringVar(&status, "status", model.StatusTodo, "initial status (backlog|todo|in_progress)")
	cmd.Flags().StringVar(&priority, "priority", model.PriorityNone, "priority (none|low|med|high|urgent)")
	cmd.Flags().StringVar(&due, "due", "", "due date (YYYY-MM-DD|today|tomorrow|+Nd)")
	cmd.Flags().StringArrayVarP(&labels, "label", "l", nil, "label (repeatable)")
	return cmd
}

func (a *App) issueListCmd() *cobra.Command {
	var (
		status   string
		priority string
		label    string
		overdue  bool
		due      string
		all      bool
	)
	cmd := &cobra.Command{
		Use:   "list [KEY]",
		Short: "List issues (default: open only)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			f := store.IssueListFilter{
				Today:   store.LocalToday(),
				WeekEnd: store.LocalWeekEnd(),
			}
			if len(args) == 1 {
				key, err := model.NormalizeProjectKey(args[0])
				if err != nil {
					return err
				}
				f.ProjectKey = key
			}
			if all {
				f.Status = "all"
			} else if status != "" {
				f.Status = status
			} else {
				f.Status = "open"
			}
			f.Priority = priority
			f.Label = label
			f.Overdue = overdue
			if due != "" {
				switch strings.ToLower(due) {
				case "today":
					f.DueToday = true
				case "week":
					f.DueThisWeek = true
				default:
					return fmt.Errorf("invalid --due filter %q (want today|week)", due)
				}
			}
			return a.withStore(func(s *store.Store) error {
				issues, err := s.ListIssues(f)
				if err != nil {
					return err
				}
				return a.emitAlways(issuesJSON(issues), func() {
					printIssueTable(a.Stdout, issues)
				})
			})
		},
	}
	cmd.Flags().StringVar(&status, "status", "", "filter: backlog|todo|in_progress|done|cancelled|open|all")
	cmd.Flags().StringVar(&priority, "priority", "", "filter by priority")
	cmd.Flags().StringVarP(&label, "label", "l", "", "filter by label")
	cmd.Flags().BoolVar(&overdue, "overdue", false, "only overdue open issues")
	cmd.Flags().StringVar(&due, "due", "", "due window filter: today|week")
	cmd.Flags().BoolVar(&all, "all", false, "include done and cancelled")
	return cmd
}

func (a *App) issueShowCmd() *cobra.Command {
	var noComments bool
	cmd := &cobra.Command{
		Use:   "show <ISSUE>",
		Short: "Show issue detail",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseIssueArg(args[0])
			if err != nil {
				return err
			}
			return a.withStore(func(s *store.Store) error {
				iss, err := s.GetIssueByKey(ref.ProjectKey, ref.Number)
				if err != nil {
					return err
				}
				var comments []model.Comment
				if !noComments {
					comments, err = s.ListCommentsByIssueID(iss.ID)
					if err != nil {
						return err
					}
				}
				// Pass empty slice (not nil) when showing comments so JSON includes "comments":[]
				var commentsForJSON []model.Comment
				if !noComments {
					if comments == nil {
						commentsForJSON = []model.Comment{}
					} else {
						commentsForJSON = comments
					}
				}
				return a.emitAlways(issueJSON(iss, commentsForJSON), func() {
					printIssueDetail(a.Stdout, iss, comments, !noComments)
				})
			})
		},
	}
	cmd.Flags().BoolVar(&noComments, "no-comments", false, "omit comments section")
	return cmd
}

func (a *App) issueEditCmd() *cobra.Command {
	var (
		title       string
		desc        string
		priority    string
		due         string
		addLabels   []string
		rmLabels    []string
		setTitle    bool
		setDesc     bool
		setPriority bool
		setDue      bool
	)
	cmd := &cobra.Command{
		Use:   "edit <ISSUE>",
		Short: "Edit issue fields",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseIssueArg(args[0])
			if err != nil {
				return err
			}
			fields := store.UpdateIssueFields{
				AddLabels: addLabels,
				RmLabels:  rmLabels,
			}
			if setTitle {
				fields.Title = &title
			}
			if setDesc {
				fields.Description = &desc
			}
			if setPriority {
				fields.Priority = &priority
			}
			if setDue {
				d, err := parseDue(due, true)
				if err != nil {
					return err
				}
				// pointer to pointer: clear or set
				fields.DueOn = &d
			}
			return a.withStore(func(s *store.Store) error {
				iss, err := s.UpdateIssue(ref.ProjectKey, ref.Number, fields)
				if err != nil {
					return err
				}
				return a.emit(issueJSON(iss, nil), true, func() {
					fmt.Fprintf(a.Stdout, "Updated %s\n", iss.Key())
				})
			})
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "new title")
	cmd.Flags().StringVarP(&desc, "description", "d", "", "new description")
	cmd.Flags().StringVar(&priority, "priority", "", "new priority")
	cmd.Flags().StringVar(&due, "due", "", "new due date (or none to clear)")
	cmd.Flags().StringArrayVar(&addLabels, "add-label", nil, "add label")
	cmd.Flags().StringArrayVar(&rmLabels, "rm-label", nil, "remove label")
	cmd.PreRun = func(cmd *cobra.Command, args []string) {
		setTitle = cmd.Flags().Changed("title")
		setDesc = cmd.Flags().Changed("description")
		setPriority = cmd.Flags().Changed("priority")
		setDue = cmd.Flags().Changed("due")
	}
	return cmd
}

func (a *App) issueStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status <ISSUE> <status>",
		Short: "Set issue status",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseIssueArg(args[0])
			if err != nil {
				return err
			}
			status := args[1]
			return a.withStore(func(s *store.Store) error {
				iss, err := s.SetIssueStatus(ref.ProjectKey, ref.Number, status)
				if err != nil {
					return err
				}
				return a.emit(issueJSON(iss, nil), true, func() {
					fmt.Fprintf(a.Stdout, "%s → %s\n", iss.Key(), iss.Status)
				})
			})
		},
	}
}

func (a *App) issueStatusShortcutCmd(use, status string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <ISSUE>",
		Short: "Set status to " + status,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseIssueArg(args[0])
			if err != nil {
				return err
			}
			return a.withStore(func(s *store.Store) error {
				iss, err := s.SetIssueStatus(ref.ProjectKey, ref.Number, status)
				if err != nil {
					return err
				}
				return a.emit(issueJSON(iss, nil), true, func() {
					fmt.Fprintf(a.Stdout, "%s → %s\n", iss.Key(), iss.Status)
				})
			})
		},
	}
}

func (a *App) issueRmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <ISSUE>",
		Short: "Delete an issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseIssueArg(args[0])
			if err != nil {
				return err
			}
			key := model.FormatIssueKey(ref.ProjectKey, ref.Number)
			return a.withStore(func(s *store.Store) error {
				if err := s.DeleteIssue(ref.ProjectKey, ref.Number); err != nil {
					return err
				}
				return a.emit(deletedJSON(key), true, func() {
					fmt.Fprintf(a.Stdout, "Deleted %s\n", key)
				})
			})
		},
	}
}
