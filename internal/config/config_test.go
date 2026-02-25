package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMergePatterns(t *testing.T) {
	global := &GlobalConfig{
		Patterns: []string{"CLAUDE.md", ".cursor/", "Agents.md"},
	}
	local := &LocalConfig{
		Patterns: []string{".cursor/", "src/CLAUDE.md"},
	}

	result := MergePatterns(global, local)

	assert.Equal(t, []string{"CLAUDE.md", ".cursor/", "Agents.md", "src/CLAUDE.md"}, result)
}

func TestMergePatternsNoDuplicates(t *testing.T) {
	global := &GlobalConfig{Patterns: []string{"a", "b"}}
	local := &LocalConfig{Patterns: []string{"b", "c"}}

	result := MergePatterns(global, local)

	assert.Equal(t, []string{"a", "b", "c"}, result)
}

func TestLoadLocalConfigMissing(t *testing.T) {
	cfg, err := LoadLocalConfig("/nonexistent/path/.aic.yml")
	require.NoError(t, err)
	assert.Empty(t, cfg.Patterns)
}

func TestLoadLocalConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".aic.yml")
	err := os.WriteFile(path, []byte("patterns:\n  - src/CLAUDE.md\n  - docs/.claude/\n"), 0644)
	require.NoError(t, err)

	cfg, err := LoadLocalConfig(path)
	require.NoError(t, err)
	assert.Equal(t, []string{"src/CLAUDE.md", "docs/.claude/"}, cfg.Patterns)
}

func TestLoadGlobalConfigDefault(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AIC_DIR", dir)

	cfg, err := LoadGlobalConfig()
	require.NoError(t, err)

	assert.Equal(t, DefaultPatterns, cfg.Patterns)
	assert.Equal(t, "", cfg.Vaults["local"])
	assert.Len(t, cfg.Vaults, 1)

	_, err = os.Stat(filepath.Join(dir, "config.yml"))
	assert.NoError(t, err, "default config file should be created on disk")
}

func TestLoadGlobalConfigFromDisk(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AIC_DIR", dir)

	content := []byte("vaults:\n  personal: \"git@github.com:user/vault.git\"\npatterns:\n  - CLAUDE.md\n  - .cursor/\n")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.yml"), content, 0644))

	cfg, err := LoadGlobalConfig()
	require.NoError(t, err)

	assert.Equal(t, "git@github.com:user/vault.git", cfg.Vaults["personal"])
	assert.Equal(t, []string{"CLAUDE.md", ".cursor/"}, cfg.Patterns)
}

func TestStateSaveLoad(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AIC_DIR", dir)

	state := &State{
		Projects: map[string]*ProjectState{
			"github.com_user_app": {
				Path:  "/home/user/app",
				Vault: "personal-1",
			},
		},
	}

	err := state.Save()
	require.NoError(t, err)

	loaded, err := LoadState()
	require.NoError(t, err)
	assert.Equal(t, "personal-1", loaded.Projects["github.com_user_app"].Vault)
	assert.Equal(t, "/home/user/app", loaded.Projects["github.com_user_app"].Path)
}

func TestStateFindByPath(t *testing.T) {
	state := &State{
		Projects: map[string]*ProjectState{
			"github.com_user_app": {
				Path:  "/home/user/app",
				Vault: "personal-1",
			},
		},
	}

	id, ps := state.FindByPath("/home/user/app")
	assert.Equal(t, "github.com_user_app", id)
	assert.Equal(t, "personal-1", ps.Vault)

	id, ps = state.FindByPath("/nonexistent")
	assert.Empty(t, id)
	assert.Nil(t, ps)
}
