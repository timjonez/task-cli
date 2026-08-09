package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/timjonez/task-cli/internal/model"
	"github.com/timjonez/task-cli/internal/store"
)

func (a *App) commentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "Manage issue comments",
	}
	cmd.AddCommand(a.commentAddCmd())
	cmd.AddCommand(a.commentListCmd())
	cmd.AddCommand(a.commentEditCmd())
	cmd.AddCommand(a.commentRmCmd())
	return cmd
}

func (a *App) commentAddCmd() *cobra.Command {
	var (
		bodyD string
		bodyF string
	)
	cmd := &cobra.Command{
		Use:   "add <ISSUE> [body...]",
		Short: "Add a comment to an issue",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseIssueArg(args[0])
			if err != nil {
				return err
			}
			body, err := readBody(bodyD, bodyF, args[1:])
			if err != nil {
				return err
			}
			issueKey := model.FormatIssueKey(ref.ProjectKey, ref.Number)
			return a.withStore(func(s *store.Store) error {
				c, err := s.AddComment(ref.ProjectKey, ref.Number, body)
				if err != nil {
					return err
				}
				return a.emit(commentJSON(c, issueKey), true, func() {
					fmt.Fprintf(a.Stdout, "Created comment #%d on %s\n", c.ID, issueKey)
				})
			})
		},
	}
	cmd.Flags().StringVarP(&bodyD, "body", "d", "", "comment body")
	cmd.Flags().StringVarP(&bodyF, "file", "F", "", "read body from file (`-` for stdin)")
	return cmd
}

func (a *App) commentListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <ISSUE>",
		Short: "List comments on an issue (oldest first)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseIssueArg(args[0])
			if err != nil {
				return err
			}
			issueKey := model.FormatIssueKey(ref.ProjectKey, ref.Number)
			return a.withStore(func(s *store.Store) error {
				cs, err := s.ListComments(ref.ProjectKey, ref.Number)
				if err != nil {
					return err
				}
				if cs == nil {
					cs = []model.Comment{}
				}
				return a.emitAlways(commentsJSON(cs, issueKey), func() {
					printCommentList(a.Stdout, cs)
				})
			})
		},
	}
}

func (a *App) commentEditCmd() *cobra.Command {
	var (
		bodyD string
		bodyF string
	)
	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Edit a comment by id",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid comment id %q", args[0])
			}
			body, err := readBody(bodyD, bodyF, nil)
			if err != nil {
				return err
			}
			return a.withStore(func(s *store.Store) error {
				c, err := s.EditComment(id, body)
				if err != nil {
					return err
				}
				return a.emit(commentJSON(c, ""), true, func() {
					fmt.Fprintf(a.Stdout, "Updated comment #%d\n", c.ID)
				})
			})
		},
	}
	cmd.Flags().StringVarP(&bodyD, "body", "d", "", "comment body")
	cmd.Flags().StringVarP(&bodyF, "file", "F", "", "read body from file (`-` for stdin)")
	return cmd
}

func (a *App) commentRmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <id>",
		Short: "Delete a comment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid comment id %q", args[0])
			}
			return a.withStore(func(s *store.Store) error {
				if err := s.DeleteComment(id); err != nil {
					return err
				}
				return a.emit(deletedJSON(fmt.Sprintf("#%d", id)), true, func() {
					fmt.Fprintf(a.Stdout, "Deleted comment #%d\n", id)
				})
			})
		},
	}
}
