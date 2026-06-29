package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func newSyncCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Discover and cherry-pick new commits",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !app.session.Exists() {
				return fmt.Errorf("no active session: use 'start' first")
			}

			if err := app.engine.Sync(context.Background()); err != nil {
				return fmt.Errorf("sync: %w", err)
			}

			fmt.Println("Sync completed")
			return nil
		},
	}
}
