package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/charmbracelet/huh"
	"github.com/jammythedreamer/ai-concealer/internal/config"
	"github.com/jammythedreamer/ai-concealer/internal/exclude"
	"github.com/jammythedreamer/ai-concealer/internal/gitutil"
	"github.com/jammythedreamer/ai-concealer/internal/logging"
	"github.com/jammythedreamer/ai-concealer/internal/project"
	"github.com/jammythedreamer/ai-concealer/internal/ui"
	"github.com/jammythedreamer/ai-concealer/internal/vault"
	"github.com/spf13/cobra"
)

var (
	initRemote   string
	initVaultArg string
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize aic for the current project",
	Long: `Set up aic for the current git repository.

Modes:
  aic init                  Select vault interactively
  aic init --remote <url>   Clone remote vault
  aic init --vault <name>   Use existing registered vault`,
	Example: `  aic init
  aic init --remote git@github.com:user/ai-vault.git
  aic init --vault personal`,
	RunE: runInit,
}

func init() {
	initCmd.Flags().StringVar(&initRemote, "remote", "", "Remote vault URL to clone")
	initCmd.Flags().StringVar(&initVaultArg, "vault", "", "Name of existing registered vault")
	initCmd.MarkFlagsMutuallyExclusive("remote", "vault")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	if !gitutil.IsGitRepo(cwd) {
		return fmt.Errorf("not a git repository: %s", cwd)
	}

	projectDir, err := gitutil.TopLevel(cwd)
	if err != nil {
		return fmt.Errorf("find git root: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(projectDir); err == nil {
		projectDir = resolved
	}

	projectID, err := project.DetectID(projectDir)
	if err != nil {
		return fmt.Errorf("detect project ID: %w", err)
	}

	state, err := config.LoadState()
	if err != nil {
		return fmt.Errorf("load state: %w", err)
	}

	_, existingPS := state.FindByPath(projectDir)
	if existingPS != nil && existingPS.Initialized {
		return ui.ErrorWithHint(
			fmt.Sprintf("project already initialized (vault: %s)", existingPS.Vault),
			"run 'aic clean' first to reinitialize",
		)
	}

	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	var vaultName string

	switch {
	case initRemote != "":
		vaultName = vault.NameFromURL(initRemote)
		cfg.Vaults[vaultName] = initRemote
		if err := cfg.Save(); err != nil {
			return fmt.Errorf("save config: %w", err)
		}
		if err := ui.RunWithSpinner("Cloning vault", func() error {
			return vault.EnsureVault(vaultName, cfg)
		}); err != nil {
			return fmt.Errorf("setup remote vault: %w", err)
		}
		logging.Info("Vault cloned: %s", vaultName)

	case initVaultArg != "":
		vaultName = initVaultArg
		if _, ok := cfg.Vaults[vaultName]; !ok {
			return ui.ErrorWithHint(
				fmt.Sprintf("vault %q not found in config", vaultName),
				"run 'aic vault add' to register it",
			)
		}
		if err := vault.EnsureVault(vaultName, cfg); err != nil {
			return fmt.Errorf("setup vault %q: %w", vaultName, err)
		}
		logging.Info("Using vault: %s", vaultName)

	case existingPS != nil:
		vaultName = existingPS.Vault
		if _, ok := cfg.Vaults[vaultName]; !ok {
			return ui.ErrorWithHint(
				fmt.Sprintf("vault %q not found in config", vaultName),
				"run 'aic vault add' to register it",
			)
		}
		if err := vault.EnsureVault(vaultName, cfg); err != nil {
			return fmt.Errorf("setup vault %q: %w", vaultName, err)
		}
		logging.Info("Using vault: %s (from 'aic vault use')", vaultName)

	default:
		if len(cfg.Vaults) == 0 {
			cfg.Vaults["local"] = ""
			if err := cfg.Save(); err != nil {
				return fmt.Errorf("save config: %w", err)
			}
		}

		selected, err := promptVaultSelect(cfg)
		if err != nil {
			return err
		}
		vaultName = selected

		if err := vault.EnsureVault(vaultName, cfg); err != nil {
			return fmt.Errorf("setup vault %q: %w", vaultName, err)
		}
	}

	if err := vault.EnsureProjectDir(vaultName, projectID); err != nil {
		return fmt.Errorf("create project dir in vault: %w", err)
	}

	vaultDir := vault.ProjectDir(vaultName, projectID)
	localCfg, _ := config.LoadLocalConfig(filepath.Join(vaultDir, ".aic.yml"))
	patterns := config.MergePatterns(cfg, localCfg)

	if err := exclude.Update(projectDir, patterns); err != nil {
		return fmt.Errorf("update exclude: %w", err)
	}

	state.Projects[projectID] = &config.ProjectState{
		Path:        projectDir,
		Vault:       vaultName,
		Initialized: true,
	}
	if err := state.Save(); err != nil {
		return fmt.Errorf("save state: %w", err)
	}

	logging.Info("Initialized aic for %s (vault: %s)", projectID, vaultName)
	return nil
}

func promptVaultSelect(cfg *config.GlobalConfig) (string, error) {
	names := make([]string, 0, len(cfg.Vaults))
	for name := range cfg.Vaults {
		names = append(names, name)
	}
	sort.Strings(names)

	options := make([]huh.Option[string], 0, len(names))
	for _, name := range names {
		label := fmt.Sprintf("%s  (local)", name)
		if url := cfg.Vaults[name]; url != "" {
			label = fmt.Sprintf("%s  %s", name, url)
		}
		options = append(options, huh.NewOption(label, name))
	}

	var selected string
	err := huh.NewSelect[string]().
		Title("Select vault").
		Options(options...).
		Value(&selected).
		Run()
	if err != nil {
		return "", fmt.Errorf("vault selection: %w", err)
	}

	return selected, nil
}
