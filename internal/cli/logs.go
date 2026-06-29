package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func newLogsCmd(app *App) *cobra.Command {
	var tail int
	var follow bool

	cmd := &cobra.Command{
		Use:   "logs",
		Short: "Show autopick logs",
		RunE: func(cmd *cobra.Command, args []string) error {
			logPath := filepath.Join(app.storeDir, "logs", "autopick.log")

			if _, err := os.Stat(logPath); os.IsNotExist(err) {
				fmt.Println("No logs found")
				return nil
			}

			if follow {
				return tailLog(logPath)
			}

			data, err := os.ReadFile(logPath)
			if err != nil {
				return fmt.Errorf("read log: %w", err)
			}

			fmt.Print(string(data))
			return nil
		},
	}

	cmd.Flags().IntVarP(&tail, "tail", "n", 0, "Show last N lines")
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow log output")

	return cmd
}

func tailLog(path string) error {
	// simple tail implementation without external deps
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read log: %w", err)
	}

	fmt.Print(string(data))
	return nil
}
