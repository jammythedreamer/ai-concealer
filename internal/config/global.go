// Package config manages global (~/.aic/config.yml), local (.aic.yml),
// and state (~/.aic/state.yml) configuration for the aic CLI.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jammythedreamer/ai-concealer/internal/logging"
	"gopkg.in/yaml.v3"
)

// GlobalConfig holds user-wide settings stored in ~/.aic/config.yml.
type GlobalConfig struct {
	Vaults   map[string]string `yaml:"vaults,omitempty"`
	Patterns []string          `yaml:"patterns"`
}

// DefaultPatterns lists the AI tool config files/dirs that aic manages by default.
var DefaultPatterns = []string{
	"CLAUDE.md",
	".claude/",
	".cursor/",
	".cursorrules",
	".windsurfrules",
	".windsurf/",
	".clinerules",
	".roorules",
	".roo/",
	".codex/",
	"Agents.md",
	"AGENTS.md",
	".github/copilot-instructions.md",
	".continue/",
	".aider.conf.yml",
	".aiderignore",
}

var resolvedHome string

// InitAicDir resolves the user home directory at startup.
// Must be called once before AicDir is used.
func InitAicDir() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("cannot determine home directory: %w", err)
	}
	resolvedHome = home
	return nil
}

// AicDir returns the root directory for aic data (~/.aic).
// Overridden by the AIC_DIR environment variable.
func AicDir() string {
	if d := os.Getenv("AIC_DIR"); d != "" {
		return d
	}
	return filepath.Join(resolvedHome, ".aic")
}

// GlobalConfigPath returns the path to the global config file.
func GlobalConfigPath() string {
	return filepath.Join(AicDir(), "config.yml")
}

// LoadGlobalConfig reads the global config, creating a default one if absent.
func LoadGlobalConfig() (*GlobalConfig, error) {
	path := GlobalConfigPath()

	if _, err := os.Stat(path); os.IsNotExist(err) {
		logging.Verbose("global config not found, creating default at %s", path)
		cfg := &GlobalConfig{
			Vaults: map[string]string{
				"local": "",
			},
			Patterns: DefaultPatterns,
		}
		if err := cfg.Save(); err != nil {
			return nil, err
		}
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg GlobalConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.Vaults == nil {
		cfg.Vaults = make(map[string]string)
	}

	logging.Debug("loaded global config: %d vaults, %d patterns", len(cfg.Vaults), len(cfg.Patterns))
	return &cfg, nil
}

// Save writes the global config to disk.
func (c *GlobalConfig) Save() error {
	path := GlobalConfigPath()

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	logging.Debug("saving global config to %s", path)
	return os.WriteFile(path, data, 0644)
}
