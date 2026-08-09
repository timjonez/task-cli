package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/timjonez/task-cli/internal/store"
)

// Version is set at build time via -ldflags or defaults here.
var Version = "0.1.0"

// App holds shared CLI state.
type App struct {
	Stdout io.Writer
	Stderr io.Writer
	// DBPath is resolved after flag parsing.
	DBPath string
	// Quiet suppresses non-essential human output (ignored for --json results).
	Quiet bool
	// JSON enables machine-readable JSON on stdout (errors as JSON on stderr).
	JSON bool

	// openStore is overridable in tests.
	openStore func(path string) (*store.Store, error)
}

// NewApp constructs an App with process defaults.
func NewApp() *App {
	return &App{
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
		openStore: store.Open,
	}
}

// Execute runs the root command with args (args[0] is program name, optional).
// Returns process exit code.
func (a *App) Execute(args []string) int {
	root := a.rootCmd()
	root.SetOut(a.Stdout)
	root.SetErr(a.Stderr)
	if args != nil {
		root.SetArgs(args)
	}
	if err := root.Execute(); err != nil {
		// cobra already prints usage for flag errors; print our domain errors once.
		if !errors.Is(err, errSilent) {
			if a.JSON {
				a.writeJSONError(err)
			} else {
				fmt.Fprintln(a.Stderr, err.Error())
			}
		}
		return 1
	}
	return 0
}

// errSilent means the message was already printed.
var errSilent = errors.New("silent")

func (a *App) rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "taskcli",
		Short:         "Local Linear/Jira-style issue tracker",
		Long:          "taskcli is a local-first project/issue tracker backed by SQLite.",
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	defaultDB := defaultDBPath()
	root.PersistentFlags().StringVar(&a.DBPath, "db", "", "path to SQLite database (default: "+defaultDB+")")
	root.PersistentFlags().BoolVarP(&a.Quiet, "quiet", "q", false, "minimal human output")
	root.PersistentFlags().BoolVar(&a.JSON, "json", false, "JSON output on stdout; errors as JSON on stderr")

	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if a.DBPath == "" {
			if env := os.Getenv("TASKCLI_DB"); env != "" {
				a.DBPath = env
			} else {
				a.DBPath = defaultDB
			}
		}
		return nil
	}

	root.AddCommand(a.versionCmd())
	root.AddCommand(a.dbCmd())
	root.AddCommand(a.projectCmd())
	root.AddCommand(a.issueCmd())
	root.AddCommand(a.commentCmd())
	root.AddCommand(a.labelCmd())

	// Top-level shorthands (same handlers as issue subcommands).
	root.AddCommand(a.issueCreateCmd())
	root.AddCommand(a.issueListCmd())
	root.AddCommand(a.issueShowCmd())
	root.AddCommand(a.issueStatusShortcutCmd("start", "in_progress"))
	root.AddCommand(a.issueStatusShortcutCmd("done", "done"))
	root.AddCommand(a.issueStatusShortcutCmd("cancel", "cancelled"))
	root.AddCommand(a.issueStatusShortcutCmd("reopen", "todo"))

	root.AddCommand(a.completionCmd(root))

	return root
}
func (a *App) withStore(fn func(*store.Store) error) error {
	open := a.openStore
	if open == nil {
		open = store.Open
	}
	s, err := open(a.DBPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer s.Close()
	return fn(s)
}

func (a *App) versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.emitAlways(map[string]string{"version": Version}, func() {
				fmt.Fprintln(a.Stdout, Version)
			})
		},
	}
}

func (a *App) dbCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "db",
		Short: "Database helpers",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "path",
		Short: "Print resolved database path",
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.emitAlways(map[string]string{"path": a.DBPath}, func() {
				fmt.Fprintln(a.Stdout, a.DBPath)
			})
		},
	})
	return cmd
}

func (a *App) completionCmd(root *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:       "completion [bash|zsh|fish]",
		Short:     "Generate shell completion script",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"bash", "zsh", "fish"},
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return root.GenBashCompletion(a.Stdout)
			case "zsh":
				return root.GenZshCompletion(a.Stdout)
			case "fish":
				return root.GenFishCompletion(a.Stdout, true)
			default:
				return fmt.Errorf("unsupported shell %q", args[0])
			}
		},
	}
}

func defaultDBPath() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "taskcli", "taskcli.db")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "taskcli.db")
	}
	return filepath.Join(home, ".local", "share", "taskcli", "taskcli.db")
}
