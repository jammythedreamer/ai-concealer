package config

import (
	"os"

	"github.com/jammythedreamer/ai-concealer/internal/logging"
	"gopkg.in/yaml.v3"
)

// LocalConfig holds per-vault project settings stored in .aic.yml inside a vault project directory.
type LocalConfig struct {
	Patterns []string `yaml:"patterns"`
}

// LoadLocalConfig reads a local config file, returning an empty config if absent.
func LoadLocalConfig(path string) (*LocalConfig, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		logging.Debug("local config not found at %s", path)
		return &LocalConfig{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg LocalConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	logging.Debug("loaded local config: %d patterns", len(cfg.Patterns))
	return &cfg, nil
}
