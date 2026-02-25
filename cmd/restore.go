package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jammythedreamer/ai-concealer/internal/config"
	"github.com/jammythedreamer/ai-concealer/internal/gitutil"
	"github.com/jammythedreamer/ai-concealer/internal/linker"
	"github.com/jammythedreamer/ai-concealer/internal/logging"
	"github.com/jammythedreamer/ai-concealer/internal/ui"
	"github.com/jammythedreamer/ai-concealer/internal/vault"
	"github.com/spf13/cobra"
)

var restoreForce bool

var restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore AI config files from vault",
	Long: `Copy AI config files from vault to project.
Aborts if project has unsaved local changes (use --force to overwrite).`,
	Example: `  aic restore
  aic restore --force`,
	RunE: runRestore,
}

func init() {
	restoreCmd.Flags().BoolVarP(&restoreForce, "force", "f", false, "Overwrite local changes without checking")
	rootCmd.AddCommand(restoreCmd)
}

func runRestore(cmd *cobra.Command, args []string) error {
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

	vaultName := ps.Vault
	vaultDir := vault.ProjectDir(vaultName, projectID)
	vaultRoot := vault.VaultDir(vaultName)

	if gitutil.HasRemote(vaultRoot) {
		if err := ui.RunWithSpinner("Pulling vault", func() error {
			return gitutil.SafePull(vaultRoot)
		}); err != nil {
			logging.Error("Pull failed: %v (restoring from local vault)", err)
		}
	}

	globalCfg, err := config.LoadGlobalConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	localCfg, _ := config.LoadLocalConfig(filepath.Join(vaultDir, ".aic.yml"))
	patterns := config.MergePatterns(globalCfg, localCfg)

	if !restoreForce {
		changed, err := linker.HasLocalChanges(projectDir, vaultDir, patterns)
		if err != nil {
			return fmt.Errorf("check changes: %w", err)
		}

		if len(changed) > 0 {
			logging.Error("Unsaved local changes detected:")
			for _, c := range changed {
				fmt.Fprintln(os.Stderr, "  "+ui.Warning.Render(c))
			}
			return ui.ErrorWithHint(
				"local changes would be overwritten by restore",
				"run 'aic save' first, or 'aic restore --force' to overwrite",
			)
		}
	}

	result, err := linker.RestoreAll(projectDir, vaultDir, patterns)
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}

	if !result.HasChanges() {
		logging.Info("Already up to date (%d files synced)", result.Total())
		return nil
	}

	printSyncDetails(result)
	logging.Info("Restored %d entries from vault (%d new, %d modified)",
		result.ChangedCount(), len(result.New), len(result.Modified))

	return nil
}
