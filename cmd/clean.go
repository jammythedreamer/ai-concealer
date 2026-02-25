package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jammythedreamer/ai-concealer/internal/config"
	"github.com/jammythedreamer/ai-concealer/internal/exclude"
	"github.com/jammythedreamer/ai-concealer/internal/gitutil"
	"github.com/jammythedreamer/ai-concealer/internal/linker"
	"github.com/jammythedreamer/ai-concealer/internal/logging"
	"github.com/jammythedreamer/ai-concealer/internal/vault"
	"github.com/spf13/cobra"
)

var cleanYes bool

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Remove aic from the current project",
	Long: `Restore any concealed files, remove .git/info/exclude entries,
and deregister the project from aic. Vault data is preserved.`,
	Example: `  aic clean
  aic clean --yes`,
	RunE: runClean,
}

func init() {
	cleanCmd.Flags().BoolVarP(&cleanYes, "yes", "y", false, "Skip confirmation prompt")
	rootCmd.AddCommand(cleanCmd)
}

func runClean(cmd *cobra.Command, args []string) error {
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
		return fmt.Errorf("project not initialized")
	}

	vaultName := ps.Vault
	vaultDir := vault.ProjectDir(vaultName, projectID)

	if !cleanYes {
		fmt.Fprintf(os.Stderr, "This will remove aic from %s (vault: %s).\n", projectID, vaultName)
		fmt.Fprintf(os.Stderr, "Concealed files will be restored. Vault data is preserved.\n")
		fmt.Fprintf(os.Stderr, "Continue? [y/N] ")
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" && answer != "yes" {
			logging.Info("Aborted")
			return nil
		}
	}

	globalCfg, err := config.LoadGlobalConfig()
	if err != nil {
		return err
	}
	localCfg, _ := config.LoadLocalConfig(filepath.Join(vaultDir, ".aic.yml"))
	patterns := config.MergePatterns(globalCfg, localCfg)

	restored, err := linker.RestoreMissing(projectDir, vaultDir, patterns)
	if err != nil {
		logging.Error("restore: %v", err)
	}
	if restored > 0 {
		logging.Verbose("restored %d concealed entries", restored)
	}

	logging.Verbose("cleaning .git/info/exclude")
	if err := exclude.Remove(projectDir); err != nil {
		logging.Error("clean exclude: %v", err)
	}

	delete(state.Projects, projectID)
	if err := state.Save(); err != nil {
		return fmt.Errorf("save state: %w", err)
	}

	logging.Info("Cleaned aic from %s", projectID)
	logging.Info("Vault data preserved at %s", vaultDir)
	return nil
}
