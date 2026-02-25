package config

import (
	"os"
	"path/filepath"

	"github.com/jammythedreamer/ai-concealer/internal/logging"
	"gopkg.in/yaml.v3"
)

// ProjectState tracks the aic state for a single project (vault, path, etc.).
type ProjectState struct {
	Path          string `yaml:"path"`
	Vault         string `yaml:"vault"`
	PreviousVault string `yaml:"previous_vault,omitempty"`
	Initialized   bool   `yaml:"initialized,omitempty"`
	LastSaveHash  string `yaml:"last_save_hash,omitempty"`
	LastSaveAt    string `yaml:"last_save_at,omitempty"`
}

// State holds the mapping from project IDs to their aic state.
type State struct {
	Projects map[string]*ProjectState `yaml:"projects"`
}

// StatePath returns the path to the state file (~/.aic/state.yml).
func StatePath() string {
	return filepath.Join(AicDir(), "state.yml")
}

// LoadState reads the state file, returning an empty state if absent.
func LoadState() (*State, error) {
	path := StatePath()

	if _, err := os.Stat(path); os.IsNotExist(err) {
		logging.Debug("state file not found, returning empty state")
		return &State{Projects: make(map[string]*ProjectState)}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var s State
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.Projects == nil {
		s.Projects = make(map[string]*ProjectState)
	}

	logging.Debug("loaded state: %d projects", len(s.Projects))
	return &s, nil
}

// Save writes the state atomically to disk (write-then-rename).
func (s *State) Save() error {
	path := StatePath()

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(s)
	if err != nil {
		return err
	}

	logging.Debug("saving state to %s", path)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// FindByPath looks up a project by its absolute filesystem path.
// Returns the project ID and state, or ("", nil) if not found.
func (s *State) FindByPath(absPath string) (string, *ProjectState) {
	for id, ps := range s.Projects {
		if ps.Path == absPath {
			return id, ps
		}
	}
	return "", nil
}
