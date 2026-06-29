package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func newStopCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the current autopick session",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !app.session.Exists() {
				return fmt.Errorf("no active session")
			}

			if err := app.engine.Stop(context.Background()); err != nil {
				return fmt.Errorf("stop: %w", err)
			}

			fmt.Println("Autopick session stopped")
			return nil
		},
	}
}
