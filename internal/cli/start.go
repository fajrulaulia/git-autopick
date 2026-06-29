package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func newStartCmd(app *App) *cobra.Command {
	var mirror string

	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start a new autopick session",
		RunE: func(cmd *cobra.Command, args []string) error {
			if mirror == "" {
				return fmt.Errorf("--mirror flag is required")
			}

			if err := app.engine.Start(context.Background(), mirror); err != nil {
				return fmt.Errorf("start: %w", err)
			}

			fmt.Printf("Autopick started\n")
			return nil
		},
	}

	cmd.Flags().StringVar(&mirror, "mirror", "", "Target mirror branch")
	return cmd
}
