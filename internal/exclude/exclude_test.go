package exclude

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupGitDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	infoDir := filepath.Join(dir, ".git", "info")
	require.NoError(t, os.MkdirAll(infoDir, 0755))
	return dir
}

func readExclude(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	require.NoError(t, err)
	return string(data)
}

func TestUpdateCreatesSection(t *testing.T) {
	dir := setupGitDir(t)

	err := Update(dir, []string{"CLAUDE.md", ".cursor/"})
	require.NoError(t, err)

	content := readExclude(t, dir)
	assert.Contains(t, content, markerStart)
	assert.Contains(t, content, markerEnd)
	assert.Contains(t, content, "CLAUDE.md")
	assert.Contains(t, content, ".cursor/")
}

func TestUpdatePreservesExistingContent(t *testing.T) {
	dir := setupGitDir(t)

	existing := "# my custom excludes\n*.log\n"
	err := os.WriteFile(filepath.Join(dir, ".git", "info", "exclude"), []byte(existing), 0644)
	require.NoError(t, err)

	err = Update(dir, []string{"CLAUDE.md"})
	require.NoError(t, err)

	content := readExclude(t, dir)
	assert.Contains(t, content, "*.log")
	assert.Contains(t, content, "CLAUDE.md")
}

func TestUpdateReplacesExistingSection(t *testing.T) {
	dir := setupGitDir(t)

	err := Update(dir, []string{"CLAUDE.md"})
	require.NoError(t, err)

	err = Update(dir, []string{".cursor/", "Agents.md"})
	require.NoError(t, err)

	content := readExclude(t, dir)
	assert.NotContains(t, content, "CLAUDE.md")
	assert.Contains(t, content, ".cursor/")
	assert.Contains(t, content, "Agents.md")

	startCount := countOccurrences(content, markerStart)
	assert.Equal(t, 1, startCount, "should have exactly one start marker")
}

func TestRemoveCleansSection(t *testing.T) {
	dir := setupGitDir(t)

	existing := "*.log\n" + markerStart + "\nCLAUDE.md\n" + markerEnd + "\n"
	err := os.WriteFile(filepath.Join(dir, ".git", "info", "exclude"), []byte(existing), 0644)
	require.NoError(t, err)

	err = Remove(dir)
	require.NoError(t, err)

	content := readExclude(t, dir)
	assert.NotContains(t, content, markerStart)
	assert.NotContains(t, content, "CLAUDE.md")
	assert.Contains(t, content, "*.log")
}

func TestPatternsPreservedAsIs(t *testing.T) {
	dir := setupGitDir(t)

	err := Update(dir, []string{".cursor/", ".claude/", "CLAUDE.md", "**/CLAUDE.md"})
	require.NoError(t, err)

	content := readExclude(t, dir)
	assert.Contains(t, content, ".cursor/")
	assert.Contains(t, content, ".claude/")
	assert.Contains(t, content, "CLAUDE.md")
	assert.Contains(t, content, "**/CLAUDE.md")
}

func TestRemoveMissingEndMarker(t *testing.T) {
	dir := setupGitDir(t)

	// Simulate a corrupted exclude file: start marker exists but end marker is missing.
	// Content after the start marker that belongs to aic should be removed,
	// but we also document that user content after the broken section is lost.
	corrupted := "*.log\n" + markerStart + "\nCLAUDE.md\nAgents.md\n"
	err := os.WriteFile(filepath.Join(dir, ".git", "info", "exclude"), []byte(corrupted), 0644)
	require.NoError(t, err)

	err = Remove(dir)
	require.NoError(t, err)

	content := readExclude(t, dir)
	assert.NotContains(t, content, markerStart)
	assert.NotContains(t, content, "CLAUDE.md")
	assert.Contains(t, content, "*.log")
}

func TestRemoveMissingEndMarkerWithTrailingContent(t *testing.T) {
	dir := setupGitDir(t)

	// When end marker is missing, everything from start marker onward is removed.
	// This includes any user content that may follow the broken aic section.
	corrupted := "*.log\n" + markerStart + "\nCLAUDE.md\n# user added\n*.tmp\n"
	err := os.WriteFile(filepath.Join(dir, ".git", "info", "exclude"), []byte(corrupted), 0644)
	require.NoError(t, err)

	err = Remove(dir)
	require.NoError(t, err)

	content := readExclude(t, dir)
	assert.Contains(t, content, "*.log")
	assert.NotContains(t, content, "CLAUDE.md")
	// User content after broken aic section is also lost
	assert.NotContains(t, content, "*.tmp")
}

func TestRemoveNoExcludeFile(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git", "info"), 0755))

	err := Remove(dir)
	assert.NoError(t, err)
}

func TestUpdateEmptyPatterns(t *testing.T) {
	dir := setupGitDir(t)

	err := Update(dir, []string{})
	require.NoError(t, err)

	content := readExclude(t, dir)
	assert.Contains(t, content, markerStart)
	assert.Contains(t, content, markerEnd)
}

func countOccurrences(s, substr string) int {
	count := 0
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			count++
		}
	}
	return count
}
