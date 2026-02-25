package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/jammythedreamer/ai-concealer/internal/config"
	"github.com/jammythedreamer/ai-concealer/internal/gitutil"
	"github.com/jammythedreamer/ai-concealer/internal/linker"
	"github.com/jammythedreamer/ai-concealer/internal/logging"
	"github.com/jammythedreamer/ai-concealer/internal/ui"
	"github.com/spf13/cobra"
)

var concealCmd = &cobra.Command{
	Use:   "conceal",
	Short: "Save to vault and remove AI files from project",
	Long: `Back up AI config files to vault, then physically delete them from the project.
The save must succeed before any files are deleted.
Use 'aic restore' to bring them back.`,
	Example: `  aic conceal`,
	RunE:    runConceal,
}

func init() {
	rootCmd.AddCommand(concealCmd)
}

func runConceal(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	projectDir, err := gitutil.TopLevel(cwd)
	if err != nil {
		return fmt.Errorf("not a git repository: %w", err)
	}

	state, err := config.LoadState()
	if err != nil {
		return fmt.Errorf("load state: %w", err)
	}

	projectID, ps := state.FindByPath(projectDir)
	if ps == nil {
		return ui.ErrorWithHint("project not initialized", "run 'aic init' first")
	}

	patterns, commitHash, err := doSave(projectDir, projectID, ps.Vault)
	if err != nil {
		return fmt.Errorf("save failed, aborting conceal: %w", err)
	}

	if commitHash != "" {
		ps.LastSaveHash = commitHash
		ps.LastSaveAt = time.Now().UTC().Format(time.RFC3339)
		if err := state.Save(); err != nil {
			logging.Error("update state: %v", err)
		}
	}

	deleted, err := linker.DeleteMatches(projectDir, patterns)
	if err != nil {
		logging.Error("delete: %v", err)
	}

	if deleted > 0 {
		logging.Info("Concealed %d entries", deleted)
	} else {
		logging.Info("Nothing to conceal")
	}

	return nil
}
