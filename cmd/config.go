package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jammythedreamer/ai-concealer/internal/config"
	"github.com/jammythedreamer/ai-concealer/internal/gitutil"
	"github.com/jammythedreamer/ai-concealer/internal/vault"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:     "config",
	Short:   "Show config file paths",
	Example: `  aic config`,
	RunE: func(cmd *cobra.Command, args []string) error {
		paths := struct {
			GlobalConfig string `json:"global_config"`
			StateFile    string `json:"state_file"`
			LocalConfig  string `json:"local_config,omitempty"`
		}{
			GlobalConfig: config.GlobalConfigPath(),
			StateFile:    config.StatePath(),
			LocalConfig:  localConfigPath(),
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(paths)
		}

		fmt.Printf("Global config: %s\n", paths.GlobalConfig)
		fmt.Printf("State file:    %s\n", paths.StateFile)
		if paths.LocalConfig != "" {
			fmt.Printf("Local config:  %s\n", paths.LocalConfig)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
}

func localConfigPath() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	projectDir, err := gitutil.TopLevel(cwd)
	if err != nil {
		return ""
	}
	state, err := config.LoadState()
	if err != nil {
		return ""
	}
	projectID, ps := state.FindByPath(projectDir)
	if ps == nil {
		return ""
	}
	return filepath.Join(vault.ProjectDir(ps.Vault, projectID), ".aic.yml")
}
