package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newStatusCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show current session status",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !app.session.Exists() {
				fmt.Println("No active session")
				return nil
			}

			sess, err := app.session.Load()
			if err != nil {
				return fmt.Errorf("load session: %w", err)
			}

			fmt.Printf("Source:\t\t%s\n", sess.Source)
			fmt.Printf("Mirror:\t\t%s\n", sess.Mirror)
			fmt.Printf("State:\t\t%s\n", sess.State)

			fmt.Printf("Pending:\t%d\n", app.queue.Len())

			if sess.LastMirrored != "" {
				short := sess.LastMirrored
				if len(short) > 7 {
					short = short[:7]
				}
				fmt.Printf("Last Mirrored:\t%s\n", short)
			} else {
				fmt.Println("Last Mirrored:\t-")
			}

			return nil
		},
	}
}
