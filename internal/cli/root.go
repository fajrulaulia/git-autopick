package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/fajrulaulia/git-autopick/internal/config"
	"github.com/fajrulaulia/git-autopick/internal/engine"
	"github.com/fajrulaulia/git-autopick/internal/git"
	"github.com/fajrulaulia/git-autopick/internal/lock"
	"github.com/fajrulaulia/git-autopick/internal/logger"
	"github.com/fajrulaulia/git-autopick/internal/queue"
	"github.com/fajrulaulia/git-autopick/internal/session"
	"github.com/fajrulaulia/git-autopick/internal/storage"
)

type App struct {
	rootCmd *cobra.Command

	repoPath string
	storeDir string

	cfg     *config.Manager
	session *session.Manager
	queue   *queue.Manager
	git     git.Adapter
	lock    *lock.Lock
	engine  engine.Engine
}

func New() *App {
	app := &App{}

	app.rootCmd = &cobra.Command{
		Use:   "git-autopick",
		Short: "Automate git cherry-pick between branches",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Skip init for root help
			if cmd.Name() == "git-autopick" {
				return nil
			}
			return app.initialize()
		},
	}

	app.addCommands()
	return app
}

func (a *App) initialize() error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	a.repoPath = cwd
	a.storeDir = storage.Dir(cwd)

	if err := logger.Init(a.storeDir); err != nil {
		return fmt.Errorf("init logger: %w", err)
	}

	a.cfg = config.NewManager(a.storeDir)
	a.session = session.NewManager(a.storeDir)
	a.queue = queue.NewManager(a.storeDir)
	a.git = git.NewAdapter(cwd)
	a.lock = lock.New(a.storeDir)
	a.engine = engine.NewMirrorEngine(a.cfg, a.session, a.queue, a.git, a.lock)

	return nil
}

func (a *App) addCommands() {
	a.rootCmd.AddCommand(newStartCmd(a))
	a.rootCmd.AddCommand(newStopCmd(a))
	a.rootCmd.AddCommand(newSyncCmd(a))
	a.rootCmd.AddCommand(newResumeCmd(a))
	a.rootCmd.AddCommand(newStatusCmd(a))
	a.rootCmd.AddCommand(newQueueCmd(a))
	a.rootCmd.AddCommand(newDoctorCmd(a))
	a.rootCmd.AddCommand(newLogsCmd(a))
}

func (a *App) Execute() {
	if err := a.rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
