package vault

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNameFromURL(t *testing.T) {
	tests := []struct {
		url      string
		expected string
	}{
		{"https://github.com/user/my-vault.git", "my-vault"},
		{"git@github.com:user/my-vault.git", "my-vault"},
		{"https://github.com/user/vault", "vault"},
		{"/local/path/to/vault", "vault"},
		{"vault-name", "vault-name"},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			assert.Equal(t, tt.expected, NameFromURL(tt.url))
		})
	}
}

func TestMigrateProjectFiles(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("AIC_DIR", tmpDir)

	oldVault := "old"
	newVault := "new"
	projectID := "test-project"

	srcDir := ProjectDir(oldVault, projectID)
	dstDir := ProjectDir(newVault, projectID)

	require.NoError(t, os.MkdirAll(srcDir, 0755))
	require.NoError(t, os.MkdirAll(dstDir, 0755))

	require.NoError(t, os.WriteFile(filepath.Join(srcDir, "CLAUDE.md"), []byte("root file"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(srcDir, ".cursor", "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(srcDir, ".cursor", "rules", "test.mdc"), []byte("rule"), 0644))

	err := MigrateProjectFiles(oldVault, newVault, projectID)
	require.NoError(t, err)

	content, err := os.ReadFile(filepath.Join(dstDir, "CLAUDE.md"))
	require.NoError(t, err)
	assert.Equal(t, []byte("root file"), content)

	content, err = os.ReadFile(filepath.Join(dstDir, ".cursor", "rules", "test.mdc"))
	require.NoError(t, err)
	assert.Equal(t, []byte("rule"), content)
}

func TestMigrateProjectFilesOverwrite(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("AIC_DIR", tmpDir)

	oldVault := "old"
	newVault := "new"
	projectID := "test-project"

	srcDir := ProjectDir(oldVault, projectID)
	dstDir := ProjectDir(newVault, projectID)

	require.NoError(t, os.MkdirAll(srcDir, 0755))
	require.NoError(t, os.MkdirAll(dstDir, 0755))

	require.NoError(t, os.WriteFile(filepath.Join(srcDir, "CLAUDE.md"), []byte("new content"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dstDir, "CLAUDE.md"), []byte("old content"), 0644))

	err := MigrateProjectFiles(oldVault, newVault, projectID)
	require.NoError(t, err)

	content, err := os.ReadFile(filepath.Join(dstDir, "CLAUDE.md"))
	require.NoError(t, err)
	assert.Equal(t, []byte("new content"), content)
}

func TestMigrateProjectFilesSrcMissing(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("AIC_DIR", tmpDir)

	err := MigrateProjectFiles("nonexistent", "new", "test-project")
	assert.NoError(t, err)
}

func TestProjectDir(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("AIC_DIR", tmpDir)

	got := ProjectDir("personal", "github.com_user_app")
	expected := filepath.Join(tmpDir, "vaults", "personal", "github.com_user_app")
	assert.Equal(t, expected, got)
}

func TestEnsureProjectDir(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("AIC_DIR", tmpDir)

	err := EnsureProjectDir("local", "test-project")
	require.NoError(t, err)

	dir := ProjectDir("local", "test-project")
	info, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
}

