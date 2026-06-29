package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newQueueCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "queue",
		Short: "Show pending cherry-pick queue",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !app.queue.Exists() {
				fmt.Println("Queue is empty")
				return nil
			}

			items, err := app.queue.List()
			if err != nil {
				return fmt.Errorf("list queue: %w", err)
			}

			if len(items) == 0 {
				fmt.Println("Queue is empty")
				return nil
			}

			fmt.Printf("%-10s %-12s\n", "COMMIT", "STATUS")
			fmt.Println("------------------------")
			for _, item := range items {
				short := item.Commit
				if len(short) > 7 {
					short = short[:7]
				}
				fmt.Printf("%-10s %-12s\n", short, item.Status)
			}

			return nil
		},
	}
}
