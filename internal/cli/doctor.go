package cli

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

func newDoctorCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check system and repository health",
		RunE: func(cmd *cobra.Command, args []string) error {
			allGood := true

			// Check Git installed
			if _, err := exec.LookPath("git"); err != nil {
				fmt.Println("✗ git: not installed")
				allGood = false
			} else {
				fmt.Println("✓ git: installed")
			}

			// Check repository valid
			if app.git == nil {
				fmt.Println("✗ repository: not initialized")
				allGood = false
			} else {
				ctx := context.Background()
				if _, err := app.git.CurrentBranch(ctx); err != nil {
					fmt.Println("✗ repository: not a valid git repository")
					allGood = false
				} else {
					fmt.Println("✓ repository: valid")
				}
			}

			// Check session
			if app.session.Exists() {
				fmt.Println("✓ session: active")
			} else {
				fmt.Println("- session: no active session")
			}

			// Check queue
			if app.queue.Exists() {
				fmt.Printf("- queue: %d pending\n", app.queue.Len())
			} else {
				fmt.Println("- queue: empty")
			}

			// Check config
			if app.cfg.Exists() {
				cf, err := app.cfg.Load()
				if err != nil {
					fmt.Println("✗ config: corrupted")
					allGood = false
				} else {
					fmt.Printf("✓ config: %s → %s\n", cf.Source, cf.Mirror)
				}
			} else {
				fmt.Println("- config: not found")
			}

			// Check branches
			if app.cfg.Exists() {
				ctx := context.Background()
				cf, _ := app.cfg.Load()
				if cf != nil {
					if ok, _ := app.git.BranchExists(ctx, cf.Source); ok {
						fmt.Printf("✓ source branch: %s exists\n", cf.Source)
					} else {
						fmt.Printf("✗ source branch: %s not found\n", cf.Source)
						allGood = false
					}
					if ok, _ := app.git.BranchExists(ctx, cf.Mirror); ok {
						fmt.Printf("✓ mirror branch: %s exists\n", cf.Mirror)
					} else {
						fmt.Printf("✗ mirror branch: %s not found\n", cf.Mirror)
						allGood = false
					}
				}
			}

			if allGood {
				fmt.Println("\nAll checks passed!")
			} else {
				fmt.Println("\nSome checks failed. Fix the issues above.")
			}

			return nil
		},
	}
}
