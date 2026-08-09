package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/timjonez/task-cli/internal/model"
	"github.com/timjonez/task-cli/internal/store"
)

func (a *App) labelCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "label",
		Short: "Manage labels",
	}
	cmd.AddCommand(a.labelListCmd())
	cmd.AddCommand(a.labelRmCmd())
	return cmd
}

func (a *App) labelListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all labels",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withStore(func(s *store.Store) error {
				labels, err := s.ListLabels()
				if err != nil {
					return err
				}
				if labels == nil {
					labels = []model.Label{}
				}
				return a.emitAlways(labelsJSON(labels), func() {
					if len(labels) == 0 {
						fmt.Fprintln(a.Stdout, "(no labels)")
						return
					}
					for _, l := range labels {
						fmt.Fprintln(a.Stdout, l.Name)
					}
				})
			})
		},
	}
}

func (a *App) labelRmCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "rm <name>",
		Short: "Delete a label",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withStore(func(s *store.Store) error {
				if err := s.DeleteLabel(args[0], force); err != nil {
					return err
				}
				return a.emit(deletedJSON(args[0]), true, func() {
					fmt.Fprintf(a.Stdout, "Deleted label %q\n", args[0])
				})
			})
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "detach from issues and delete")
	return cmd
}
