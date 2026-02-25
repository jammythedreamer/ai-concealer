package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jammythedreamer/ai-concealer/internal/config"
	"github.com/jammythedreamer/ai-concealer/internal/gitutil"
	"github.com/jammythedreamer/ai-concealer/internal/linker"
	"github.com/jammythedreamer/ai-concealer/internal/logging"
	"github.com/jammythedreamer/ai-concealer/internal/project"
	"github.com/jammythedreamer/ai-concealer/internal/ui"
	"github.com/jammythedreamer/ai-concealer/internal/vault"
	"github.com/spf13/cobra"
)

var vaultCmd = &cobra.Command{
	Use:   "vault",
	Short: "Manage vaults",
	Long: `List, add, switch, or remove vaults.

  aic vault              List registered vaults
  aic vault add <n> <u>  Register a vault
  aic vault use <name>   Switch to a different vault
  aic vault use -        Switch to previous vault
  aic vault rm <name>    Remove a vault`,
	Example: `  aic vault
  aic vault add personal git@github.com:user/ai-vault.git
  aic vault use personal
  aic vault use -
  aic vault rm old-vault`,
	RunE: runVaultList,
}

var vaultAddForce bool

var vaultAddCmd = &cobra.Command{
	Use:     "add <name> <url>",
	Short:   "Register a vault",
	Example: `  aic vault add personal git@github.com:user/ai-vault.git`,
	Args:    cobra.ExactArgs(2),
	RunE:    runVaultAdd,
}

var vaultUseCmd = &cobra.Command{
	Use:   "use <name>",
	Short: "Switch to a different vault",
	Example: `  aic vault use personal
  aic vault use -`,
	Args: cobra.ExactArgs(1),
	RunE: runVaultUse,
}

var vaultRmForce bool

var vaultRmCmd = &cobra.Command{
	Use:     "rm <name>",
	Short:   "Remove a vault from config",
	Example: `  aic vault rm old-vault`,
	Args:    cobra.ExactArgs(1),
	RunE:    runVaultRm,
}

func init() {
	vaultAddCmd.Flags().BoolVarP(&vaultAddForce, "force", "f", false, "Overwrite if vault already exists")
	vaultRmCmd.Flags().BoolVarP(&vaultRmForce, "force", "f", false, "Remove even if vault is in use by projects")
	vaultCmd.AddCommand(vaultAddCmd)
	vaultCmd.AddCommand(vaultUseCmd)
	vaultCmd.AddCommand(vaultRmCmd)
	rootCmd.AddCommand(vaultCmd)
}

func runVaultList(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return err
	}

	var currentVault string
	cwd, _ := os.Getwd()
	if projectDir, err := gitutil.TopLevel(cwd); err == nil {
		state, _ := config.LoadState()
		if state != nil {
			if _, ps := state.FindByPath(projectDir); ps != nil {
				currentVault = ps.Vault
			}
		}
	}

	if jsonOutput {
		type vaultEntry struct {
			Name    string `json:"name"`
			URL     string `json:"url"`
			Current bool   `json:"current"`
		}
		var out []vaultEntry
		for name, url := range cfg.Vaults {
			out = append(out, vaultEntry{Name: name, URL: url, Current: name == currentVault})
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}

	if len(cfg.Vaults) == 0 {
		fmt.Println(ui.Muted.Render("No vaults registered"))
		return nil
	}

	for name, url := range cfg.Vaults {
		marker := ui.VaultMarker(name == currentVault)
		display := url
		if display == "" {
			display = ui.Muted.Render("(no remote)")
		}
		fmt.Printf("  %s%-12s %s\n", marker, name, display)
	}

	return nil
}

func runVaultAdd(cmd *cobra.Command, args []string) error {
	name, url := args[0], args[1]

	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return err
	}

	if existing, exists := cfg.Vaults[name]; exists && !vaultAddForce {
		return ui.ErrorWithHint(
			fmt.Sprintf("vault %q already exists (%s)", name, existing),
			"use -f to overwrite",
		)
	}

	cfg.Vaults[name] = url
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	logging.Info("Vault %q registered (%s)", name, url)
	logging.Info("Run 'aic vault use %s' in your project to start using it", name)
	return nil
}

func runVaultUse(cmd *cobra.Command, args []string) error {
	targetVault := args[0]

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	projectDir, err := gitutil.TopLevel(cwd)
	if err != nil {
		return fmt.Errorf("not a git repository: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(projectDir); err == nil {
		projectDir = resolved
	}

	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return err
	}

	state, err := config.LoadState()
	if err != nil {
		return err
	}

	projectID, ps := state.FindByPath(projectDir)

	if ps == nil {
		if targetVault == "-" {
			return fmt.Errorf("no previous vault recorded (project not initialized)")
		}

		pid, err := project.DetectID(projectDir)
		if err != nil {
			return fmt.Errorf("detect project ID: %w", err)
		}

		if _, ok := cfg.Vaults[targetVault]; !ok {
			return ui.ErrorWithHint(
				fmt.Sprintf("vault %q not found in config", targetVault),
				"run 'aic vault add' to register it",
			)
		}

		state.Projects[pid] = &config.ProjectState{
			Path:  projectDir,
			Vault: targetVault,
		}
		if err := state.Save(); err != nil {
			return fmt.Errorf("save state: %w", err)
		}

		logging.Info("Vault %q selected for %s", targetVault, pid)
		return nil
	}

	if targetVault == "-" {
		if ps.PreviousVault == "" {
			return fmt.Errorf("no previous vault recorded")
		}
		targetVault = ps.PreviousVault
		logging.Info("Switching back to vault: %s", targetVault)
	}

	if targetVault == ps.Vault {
		logging.Info("Already using vault %q", targetVault)
		return nil
	}

	if _, ok := cfg.Vaults[targetVault]; !ok {
		return ui.ErrorWithHint(
			fmt.Sprintf("vault %q not found in config", targetVault),
			"run 'aic vault add' to register it",
		)
	}

	if err := vault.EnsureVault(targetVault, cfg); err != nil {
		return fmt.Errorf("ensure vault: %w", err)
	}

	newVaultRoot := vault.VaultDir(targetVault)
	if gitutil.HasRemote(newVaultRoot) {
		if err := ui.RunWithSpinner("Pulling vault", func() error {
			return gitutil.SafePull(newVaultRoot)
		}); err != nil {
			return fmt.Errorf("pull vault %q: %w", targetVault, err)
		}
	}

	if err := vault.EnsureProjectDir(targetVault, projectID); err != nil {
		return err
	}

	oldVaultDir := vault.ProjectDir(ps.Vault, projectID)
	newVaultDir := vault.ProjectDir(targetVault, projectID)

	localCfg, _ := config.LoadLocalConfig(filepath.Join(oldVaultDir, ".aic.yml"))
	patterns := config.MergePatterns(cfg, localCfg)

	if _, err := linker.SaveAll(projectDir, oldVaultDir, patterns); err != nil {
		logging.Error("save to old vault: %v", err)
	}

	oldVaultRoot := vault.VaultDir(ps.Vault)
	shortHash, _ := gitutil.HeadShortHash(projectDir)
	if shortHash == "" {
		shortHash = "no-commit"
	}
	oldCommitMsg := fmt.Sprintf("aic: save from %s at %s (before vault switch)", projectID, shortHash)
	if _, err := gitutil.CommitAll(oldVaultRoot, oldCommitMsg, projectID); err != nil {
		logging.Error("old vault commit: %v", err)
	}

	if err := vault.MigrateProjectFiles(ps.Vault, targetVault, projectID); err != nil {
		return fmt.Errorf("migrate files: %w", err)
	}

	restoreResult, err := linker.RestoreAll(projectDir, newVaultDir, patterns)
	if err != nil {
		logging.Error("restore from new vault: %v", err)
	}

	ps.PreviousVault = ps.Vault
	ps.Vault = targetVault
	if err := state.Save(); err != nil {
		return fmt.Errorf("save state: %w", err)
	}

	newCommitMsg := fmt.Sprintf("aic: save from %s at %s", projectID, shortHash)

	committed, err := gitutil.CommitAll(vault.VaultDir(targetVault), newCommitMsg, projectID)
	if err != nil {
		logging.Error("vault commit: %v", err)
	}

	logging.Info("Switched to vault: %s (%d files restored)", targetVault, restoreResult.ChangedCount())
	if committed {
		logging.Info("Vault changes committed")
	}

	return nil
}

func runVaultRm(cmd *cobra.Command, args []string) error {
	name := args[0]

	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return err
	}

	if _, exists := cfg.Vaults[name]; !exists {
		return fmt.Errorf("vault %q not found", name)
	}

	if !vaultRmForce {
		state, err := config.LoadState()
		if err != nil {
			return err
		}
		var users []string
		for id, ps := range state.Projects {
			if ps.Vault == name {
				users = append(users, id)
			}
		}
		if len(users) > 0 {
			return ui.ErrorWithHint(
				fmt.Sprintf("vault %q is in use by: %s", name, strings.Join(users, ", ")),
				"run 'aic clean' in those projects first, or use --force",
			)
		}
	}

	delete(cfg.Vaults, name)
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	logging.Info("Vault %q removed from config", name)
	return nil
}
