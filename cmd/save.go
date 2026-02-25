package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jammythedreamer/ai-concealer/internal/config"
	"github.com/jammythedreamer/ai-concealer/internal/gitutil"
	"github.com/jammythedreamer/ai-concealer/internal/linker"
	"github.com/jammythedreamer/ai-concealer/internal/logging"
	"github.com/jammythedreamer/ai-concealer/internal/ui"
	"github.com/jammythedreamer/ai-concealer/internal/vault"
	"github.com/spf13/cobra"
)

var saveCmd = &cobra.Command{
	Use:     "save",
	Short:   "Back up AI config files to vault",
	Long:    `Copy AI config files from project to vault, commit, and push to remote if available.`,
	Example: `  aic save`,
	RunE:    runSave,
}

func init() {
	rootCmd.AddCommand(saveCmd)
}

func runSave(cmd *cobra.Command, args []string) error {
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

	_, commitHash, err := doSave(projectDir, projectID, ps.Vault)
	if err != nil {
		return err
	}

	if commitHash != "" {
		ps.LastSaveHash = commitHash
		ps.LastSaveAt = time.Now().UTC().Format(time.RFC3339)
		if err := state.Save(); err != nil {
			logging.Error("update state: %v", err)
		}
	}

	return nil
}

// doSave performs the save logic and returns merged patterns and the project
// commit hash used for the vault commit (empty if nothing was committed).
func doSave(projectDir, projectID, vaultName string) ([]string, string, error) {
	vaultDir := vault.ProjectDir(vaultName, projectID)
	vaultRoot := vault.VaultDir(vaultName)

	if gitutil.HasRemote(vaultRoot) {
		if err := ui.RunWithSpinner("Pulling vault", func() error {
			return gitutil.SafePull(vaultRoot)
		}); err != nil {
			return nil, "", fmt.Errorf("vault pull failed: %w", err)
		}
	}

	globalCfg, err := config.LoadGlobalConfig()
	if err != nil {
		return nil, "", fmt.Errorf("load config: %w", err)
	}

	localCfg, _ := config.LoadLocalConfig(filepath.Join(vaultDir, ".aic.yml"))
	patterns := config.MergePatterns(globalCfg, localCfg)

	result, err := linker.SaveAll(projectDir, vaultDir, patterns)
	if err != nil {
		return patterns, "", fmt.Errorf("save: %w", err)
	}

	if !result.HasChanges() {
		logging.Info("Already up to date (%d files synced)", result.Total())
		return patterns, "", nil
	}

	printSyncDetails(result)

	shortHash, hashErr := gitutil.HeadShortHash(projectDir)
	if hashErr != nil {
		logging.Debug("HeadShortHash(%s) failed: %v", projectDir, hashErr)
	}
	if shortHash == "" {
		shortHash = "no-commit"
		logging.Info("Project has no commits yet; saving with reference 'no-commit'")
	}
	commitMsg := fmt.Sprintf("aic: save from %s at %s", projectID, shortHash)

	committed, err := gitutil.CommitAll(vaultRoot, commitMsg, projectID)
	if err != nil {
		logging.Error("vault commit: %v", err)
	}

	logging.Info("Saved %d entries to vault (%d new, %d modified)",
		result.ChangedCount(), len(result.New), len(result.Modified))

	var savedHash string
	if committed {
		logging.Info("Vault committed (%s)", shortHash)
		savedHash = shortHash
	}

	if committed && gitutil.HasRemote(vaultRoot) {
		if err := ui.RunWithSpinner("Pushing to remote", func() error {
			return gitutil.Push(vaultRoot)
		}); err != nil {
			logging.Error("Push failed: %v (changes saved locally)", err)
		} else {
			logging.Info("Pushed to remote")
		}
	}

	return patterns, savedHash, nil
}

func printSyncDetails(r *linker.SyncResult) {
	for _, f := range r.New {
		fmt.Fprintln(os.Stderr, ui.SyncNew(f))
	}
	for _, f := range r.Modified {
		fmt.Fprintln(os.Stderr, ui.SyncModified(f))
	}
	if len(r.Unchanged) > 0 {
		fmt.Fprintln(os.Stderr, ui.SyncUnchanged(len(r.Unchanged)))
	}
}

