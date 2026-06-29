package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func newResumeCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "resume",
		Short: "Resume cherry-pick from a conflict",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !app.session.Exists() {
				return fmt.Errorf("no active session: use 'start' first")
			}

			if err := app.engine.Resume(context.Background()); err != nil {
				return fmt.Errorf("resume: %w", err)
			}

			fmt.Println("Resume completed")
			return nil
		},
	}
}
