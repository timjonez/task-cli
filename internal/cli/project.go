package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/timjonez/task-cli/internal/model"
	"github.com/timjonez/task-cli/internal/store"
)

func (a *App) projectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage projects",
	}
	cmd.AddCommand(a.projectCreateCmd())
	cmd.AddCommand(a.projectListCmd())
	cmd.AddCommand(a.projectShowCmd())
	cmd.AddCommand(a.projectRenameCmd())
	cmd.AddCommand(a.projectArchiveCmd())
	cmd.AddCommand(a.projectUnarchiveCmd())
	cmd.AddCommand(a.projectRmCmd())
	return cmd
}

func (a *App) projectCreateCmd() *cobra.Command {
	var desc string
	cmd := &cobra.Command{
		Use:   "create <KEY> <name>",
		Short: "Create a project",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, err := model.NormalizeProjectKey(args[0])
			if err != nil {
				return err
			}
			name := args[1]
			return a.withStore(func(s *store.Store) error {
				p, err := s.CreateProject(key, name, desc)
				if err != nil {
					return err
				}
				return a.emit(projectJSON(p, nil), true, func() {
					fmt.Fprintf(a.Stdout, "Created project %s  %s\n", p.Key, p.Name)
				})
			})
		},
	}
	cmd.Flags().StringVarP(&desc, "description", "d", "", "project description")
	return cmd
}

func (a *App) projectListCmd() *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List projects",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withStore(func(s *store.Store) error {
				ps, err := s.ListProjects(all)
				if err != nil {
					return err
				}
				return a.emitAlways(projectsJSON(ps), func() {
					printProjectTable(a.Stdout, ps)
				})
			})
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "include archived projects")
	return cmd
}

func (a *App) projectShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <KEY>",
		Short: "Show a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withStore(func(s *store.Store) error {
				p, err := s.GetProjectByKey(args[0])
				if err != nil {
					return err
				}
				n, err := s.CountIssues(p.ID)
				if err != nil {
					return err
				}
				return a.emitAlways(projectJSON(p, &n), func() {
					fmt.Fprintf(a.Stdout, "%s  %s\n", p.Key, p.Name)
					if p.Description != "" {
						fmt.Fprintf(a.Stdout, "%s\n", p.Description)
					}
					arch := "no"
					if p.Archived {
						arch = "yes"
					}
					fmt.Fprintf(a.Stdout, "Archived: %s\n", arch)
					fmt.Fprintf(a.Stdout, "Issues: %d\n", n)
					fmt.Fprintf(a.Stdout, "Next number: %d\n", p.NextIssueNumber)
				})
			})
		},
	}
}

func (a *App) projectRenameCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rename <KEY> <new-name>",
		Short: "Rename a project (display name only; key is immutable)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withStore(func(s *store.Store) error {
				p, err := s.RenameProject(args[0], args[1])
				if err != nil {
					return err
				}
				return a.emit(projectJSON(p, nil), true, func() {
					fmt.Fprintf(a.Stdout, "Renamed project %s → %s\n", p.Key, p.Name)
				})
			})
		},
	}
}

func (a *App) projectArchiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "archive <KEY>",
		Short: "Archive a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withStore(func(s *store.Store) error {
				p, err := s.SetProjectArchived(args[0], true)
				if err != nil {
					return err
				}
				return a.emit(projectJSON(p, nil), true, func() {
					fmt.Fprintf(a.Stdout, "Archived project %s\n", p.Key)
				})
			})
		},
	}
}

func (a *App) projectUnarchiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unarchive <KEY>",
		Short: "Unarchive a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withStore(func(s *store.Store) error {
				p, err := s.SetProjectArchived(args[0], false)
				if err != nil {
					return err
				}
				return a.emit(projectJSON(p, nil), true, func() {
					fmt.Fprintf(a.Stdout, "Unarchived project %s\n", p.Key)
				})
			})
		},
	}
}

func (a *App) projectRmCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "rm <KEY>",
		Short: "Delete a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withStore(func(s *store.Store) error {
				key := strings.ToUpper(args[0])
				if err := s.DeleteProject(args[0], force); err != nil {
					return err
				}
				return a.emit(deletedJSON(key), true, func() {
					fmt.Fprintf(a.Stdout, "Deleted project %s\n", key)
				})
			})
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "delete project and all its issues")
	return cmd
}
