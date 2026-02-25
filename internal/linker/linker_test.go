package linker

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScanMatches(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("test"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Agents.md"), []byte("test"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte("test"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".cursor", "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cursor", "rules", "test.mdc"), []byte("rule"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "CLAUDE.md"), []byte("sub"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git", "info"), 0755))

	patterns := []string{"CLAUDE.md", ".cursor/", "Agents.md"}
	matches, err := ScanMatches(dir, patterns)
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{"CLAUDE.md", "Agents.md", ".cursor", "src/CLAUDE.md"}, matches)
}

func TestScanMatchesRecursive(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "Agents.md"), []byte("root"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "Agents.md"), []byte("sub"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src", "deep", "nested"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "deep", "nested", "Agents.md"), []byte("deep"), 0644))

	patterns := []string{"Agents.md"}
	matches, err := ScanMatches(dir, patterns)
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{"Agents.md", "src/Agents.md", "src/deep/nested/Agents.md"}, matches)
}

func TestScanMatchesPathPatternNotExpanded(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src", "engine"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "engine", "CLAUDE.md"), []byte("x"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "other", "engine"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "other", "engine", "CLAUDE.md"), []byte("y"), 0644))

	patterns := []string{"src/engine/CLAUDE.md"}
	matches, err := ScanMatches(dir, patterns)
	require.NoError(t, err)

	assert.Contains(t, matches, "src/engine/CLAUDE.md")
	assert.NotContains(t, matches, "other/engine/CLAUDE.md")
}

func TestSaveAll(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	content := []byte("AI rules here")
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), content, 0644))

	result, err := SaveAll(projectDir, vaultDir, []string{"CLAUDE.md"})
	require.NoError(t, err)
	assert.Equal(t, 1, result.ChangedCount())
	assert.Equal(t, []string{"CLAUDE.md"}, result.New)

	projectContent, err := os.ReadFile(filepath.Join(projectDir, "CLAUDE.md"))
	require.NoError(t, err)
	assert.Equal(t, content, projectContent)

	vaultContent, err := os.ReadFile(filepath.Join(vaultDir, "CLAUDE.md"))
	require.NoError(t, err)
	assert.Equal(t, content, vaultContent)
}

func TestSaveAllDirectory(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	cursorDir := filepath.Join(projectDir, ".cursor", "rules")
	require.NoError(t, os.MkdirAll(cursorDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(cursorDir, "test.mdc"), []byte("rule"), 0644))

	result, err := SaveAll(projectDir, vaultDir, []string{".cursor/"})
	require.NoError(t, err)
	assert.Equal(t, 1, result.ChangedCount())
	assert.Equal(t, []string{".cursor"}, result.New)

	vaultRule, err := os.ReadFile(filepath.Join(vaultDir, ".cursor", "rules", "test.mdc"))
	require.NoError(t, err)
	assert.Equal(t, []byte("rule"), vaultRule)

	_, err = os.Stat(filepath.Join(projectDir, ".cursor", "rules", "test.mdc"))
	assert.NoError(t, err)
}

func TestRestoreAll(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	content := []byte("vault content")
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), content, 0644))

	result, err := RestoreAll(projectDir, vaultDir, []string{"CLAUDE.md"})
	require.NoError(t, err)
	assert.Equal(t, 1, result.ChangedCount())
	assert.Equal(t, []string{"CLAUDE.md"}, result.New)

	projectContent, err := os.ReadFile(filepath.Join(projectDir, "CLAUDE.md"))
	require.NoError(t, err)
	assert.Equal(t, content, projectContent)
}

func TestRestoreAllOverwrites(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("old"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("new"), 0644))

	result, err := RestoreAll(projectDir, vaultDir, []string{"CLAUDE.md"})
	require.NoError(t, err)
	assert.Equal(t, 1, result.ChangedCount())
	assert.Equal(t, []string{"CLAUDE.md"}, result.Modified)

	got, err := os.ReadFile(filepath.Join(projectDir, "CLAUDE.md"))
	require.NoError(t, err)
	assert.Equal(t, []byte("new"), got)
}

func TestRestoreMissing(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("local"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("vault"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "AGENTS.md"), []byte("agents"), 0644))

	restored, err := RestoreMissing(projectDir, vaultDir, []string{"CLAUDE.md", "AGENTS.md"})
	require.NoError(t, err)
	assert.Equal(t, 1, restored)

	got, err := os.ReadFile(filepath.Join(projectDir, "CLAUDE.md"))
	require.NoError(t, err)
	assert.Equal(t, []byte("local"), got)

	got, err = os.ReadFile(filepath.Join(projectDir, "AGENTS.md"))
	require.NoError(t, err)
	assert.Equal(t, []byte("agents"), got)
}

func TestDeleteMatches(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("x"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".cursor", "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cursor", "rules", "a.mdc"), []byte("r"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte("keep"), 0644))

	deleted, err := DeleteMatches(dir, []string{"CLAUDE.md", ".cursor/"})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, deleted, 1)

	_, err = os.Stat(filepath.Join(dir, "CLAUDE.md"))
	assert.True(t, os.IsNotExist(err))

	_, err = os.Stat(filepath.Join(dir, ".cursor"))
	assert.True(t, os.IsNotExist(err))

	_, err = os.Stat(filepath.Join(dir, "README.md"))
	assert.NoError(t, err)
}

func TestHasLocalChanges(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("v1"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("v2"), 0644))

	changed, err := HasLocalChanges(projectDir, vaultDir, []string{"CLAUDE.md"})
	require.NoError(t, err)
	assert.Contains(t, changed, "CLAUDE.md")
}

func TestHasLocalChangesNoChanges(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("same"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("same"), 0644))

	changed, err := HasLocalChanges(projectDir, vaultDir, []string{"CLAUDE.md"})
	require.NoError(t, err)
	assert.Empty(t, changed)
}

func TestHasLocalChangesVaultOnly(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("vault"), 0644))
	// file not in project

	changed, err := HasLocalChanges(projectDir, vaultDir, []string{"CLAUDE.md"})
	require.NoError(t, err)
	assert.Empty(t, changed, "vault-only file is not a local change")
}

func TestCheckStatusSynced(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("same"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("same"), 0644))

	assert.Equal(t, StatusSynced, CheckStatus(projectDir, vaultDir, "CLAUDE.md"))
}

func TestCheckStatusModified(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("local"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("vault"), 0644))

	assert.Equal(t, StatusModified, CheckStatus(projectDir, vaultDir, "CLAUDE.md"))
}

func TestCheckStatusNotBackedUp(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("local"), 0644))

	assert.Equal(t, StatusNotBackedUp, CheckStatus(projectDir, vaultDir, "CLAUDE.md"))
}

func TestCheckStatusVaultOnly(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("vault"), 0644))

	assert.Equal(t, StatusVaultOnly, CheckStatus(projectDir, vaultDir, "CLAUDE.md"))
}

func TestSaveAllNested(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "AGENTS.md"), []byte("root"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(projectDir, "src"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "src", "AGENTS.md"), []byte("nested"), 0644))

	result, err := SaveAll(projectDir, vaultDir, []string{"AGENTS.md"})
	require.NoError(t, err)
	assert.Equal(t, 2, result.ChangedCount())
	assert.ElementsMatch(t, []string{"AGENTS.md", "src/AGENTS.md"}, result.New)

	got, err := os.ReadFile(filepath.Join(vaultDir, "AGENTS.md"))
	require.NoError(t, err)
	assert.Equal(t, []byte("root"), got)

	got, err = os.ReadFile(filepath.Join(vaultDir, "src", "AGENTS.md"))
	require.NoError(t, err)
	assert.Equal(t, []byte("nested"), got)
}

func TestRestoreAllDirectory(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(vaultDir, ".cursor", "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, ".cursor", "rules", "test.mdc"), []byte("rule"), 0644))

	result, err := RestoreAll(projectDir, vaultDir, []string{".cursor/"})
	require.NoError(t, err)
	assert.Equal(t, 1, result.ChangedCount())
	assert.Equal(t, []string{".cursor"}, result.New)

	got, err := os.ReadFile(filepath.Join(projectDir, ".cursor", "rules", "test.mdc"))
	require.NoError(t, err)
	assert.Equal(t, []byte("rule"), got)
}

func TestScanMatchesDirectoryPattern(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".cursor", "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cursor", "rules", "test.mdc"), []byte("rule"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte("readme"), 0644))

	matches, err := ScanMatches(dir, []string{".cursor/"})
	require.NoError(t, err)

	assert.Contains(t, matches, ".cursor")
	assert.NotContains(t, matches, "README.md")
}

func TestSaveAllUnchangedSkipped(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("same"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("same"), 0644))

	result, err := SaveAll(projectDir, vaultDir, []string{"CLAUDE.md"})
	require.NoError(t, err)
	assert.False(t, result.HasChanges())
	assert.Equal(t, 0, result.ChangedCount())
	assert.Equal(t, 1, result.Total())
	assert.Equal(t, []string{"CLAUDE.md"}, result.Unchanged)
}

func TestSaveAllModified(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("v2"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("v1"), 0644))

	result, err := SaveAll(projectDir, vaultDir, []string{"CLAUDE.md"})
	require.NoError(t, err)
	assert.True(t, result.HasChanges())
	assert.Equal(t, []string{"CLAUDE.md"}, result.Modified)
	assert.Empty(t, result.New)

	got, err := os.ReadFile(filepath.Join(vaultDir, "CLAUDE.md"))
	require.NoError(t, err)
	assert.Equal(t, []byte("v2"), got)
}

func TestSaveAllMixedCategories(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("same"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("same"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "AGENTS.md"), []byte("changed"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "AGENTS.md"), []byte("old"), 0644))

	result, err := SaveAll(projectDir, vaultDir, []string{"CLAUDE.md", "AGENTS.md"})
	require.NoError(t, err)
	assert.True(t, result.HasChanges())
	assert.Equal(t, 1, result.ChangedCount())
	assert.Equal(t, 2, result.Total())
	assert.Contains(t, result.Unchanged, "CLAUDE.md")
	assert.Contains(t, result.Modified, "AGENTS.md")
}

func TestSaveAllDirUnchanged(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(projectDir, ".cursor", "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, ".cursor", "rules", "a.mdc"), []byte("rule"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(vaultDir, ".cursor", "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, ".cursor", "rules", "a.mdc"), []byte("rule"), 0644))

	result, err := SaveAll(projectDir, vaultDir, []string{".cursor/"})
	require.NoError(t, err)
	assert.False(t, result.HasChanges())
	assert.Equal(t, []string{".cursor"}, result.Unchanged)
}

func TestSaveAllDirModified(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(projectDir, ".cursor", "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, ".cursor", "rules", "a.mdc"), []byte("new rule"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(vaultDir, ".cursor", "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, ".cursor", "rules", "a.mdc"), []byte("old rule"), 0644))

	result, err := SaveAll(projectDir, vaultDir, []string{".cursor/"})
	require.NoError(t, err)
	assert.True(t, result.HasChanges())
	assert.Equal(t, []string{".cursor"}, result.Modified)

	got, err := os.ReadFile(filepath.Join(vaultDir, ".cursor", "rules", "a.mdc"))
	require.NoError(t, err)
	assert.Equal(t, []byte("new rule"), got)
}

func TestRestoreAllUnchangedSkipped(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("same"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "CLAUDE.md"), []byte("same"), 0644))

	result, err := RestoreAll(projectDir, vaultDir, []string{"CLAUDE.md"})
	require.NoError(t, err)
	assert.False(t, result.HasChanges())
	assert.Equal(t, []string{"CLAUDE.md"}, result.Unchanged)
}

func TestSyncResultMethods(t *testing.T) {
	r := &SyncResult{
		New:       []string{"a.md", "b.md"},
		Modified:  []string{"c.md"},
		Unchanged: []string{"d.md", "e.md"},
	}
	assert.True(t, r.HasChanges())
	assert.Equal(t, 3, r.ChangedCount())
	assert.Equal(t, 5, r.Total())

	empty := &SyncResult{}
	assert.False(t, empty.HasChanges())
	assert.Equal(t, 0, empty.ChangedCount())
	assert.Equal(t, 0, empty.Total())

	unchangedOnly := &SyncResult{Unchanged: []string{"x.md"}}
	assert.False(t, unchangedOnly.HasChanges())
	assert.Equal(t, 0, unchangedOnly.ChangedCount())
	assert.Equal(t, 1, unchangedOnly.Total())
}

func TestScanMatchesNegation(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("root"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "docs"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "docs", "CLAUDE.md"), []byte("docs"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "CLAUDE.md"), []byte("src"), 0644))

	patterns := []string{"CLAUDE.md", "!docs/CLAUDE.md"}
	matches, err := ScanMatches(dir, patterns)
	require.NoError(t, err)

	assert.Contains(t, matches, "CLAUDE.md")
	assert.Contains(t, matches, "src/CLAUDE.md")
	assert.NotContains(t, matches, "docs/CLAUDE.md", "negated pattern should exclude docs/CLAUDE.md")
}

func TestScanMatchesWildcard(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "test.mdc"), []byte("root"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "rules", "lint.mdc"), []byte("nested"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte("keep"), 0644))

	matches, err := ScanMatches(dir, []string{"*.mdc"})
	require.NoError(t, err)

	assert.Contains(t, matches, "test.mdc")
	assert.Contains(t, matches, "rules/lint.mdc")
	assert.NotContains(t, matches, "README.md")
}

func TestScanMatchesGlobPrefix(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, ".aider.conf.yml"), []byte("x"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".aiderignore"), []byte("y"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("z"), 0644))

	matches, err := ScanMatches(dir, []string{".aider*"})
	require.NoError(t, err)

	assert.Contains(t, matches, ".aider.conf.yml")
	assert.Contains(t, matches, ".aiderignore")
	assert.NotContains(t, matches, ".gitignore")
}

func TestScanMatchesDirPatternSkipsFile(t *testing.T) {
	dir := t.TempDir()

	// Create a FILE named .cursor (not a directory)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cursor"), []byte("file"), 0644))

	matches, err := ScanMatches(dir, []string{".cursor/"})
	require.NoError(t, err)

	assert.NotContains(t, matches, ".cursor", "trailing / pattern should not match a file")
}

func TestScanMatchesWithoutTrailingSlashMatchesBoth(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cursorrules"), []byte("file"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".roo"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".roo", "config"), []byte("cfg"), 0644))

	matches, err := ScanMatches(dir, []string{".cursorrules", ".roo"})
	require.NoError(t, err)

	assert.Contains(t, matches, ".cursorrules", "pattern without / should match file")
	assert.Contains(t, matches, ".roo", "pattern without / should match directory")
}

func TestScanMatchesEmptyPatterns(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("x"), 0644))

	matches, err := ScanMatches(dir, []string{})
	require.NoError(t, err)
	assert.Empty(t, matches)
}

func TestScanMatchesCommentIgnored(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("x"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte("y"), 0644))

	patterns := []string{"# this is a comment", "CLAUDE.md"}
	matches, err := ScanMatches(dir, patterns)
	require.NoError(t, err)

	assert.Contains(t, matches, "CLAUDE.md")
	assert.NotContains(t, matches, "README.md")
}

func TestScanMatchesGitDirAlwaysExcluded(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git", "info"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".git", "info", "exclude"), []byte("x"), 0644))

	// A broad pattern that would match .git if not excluded
	matches, err := ScanMatches(dir, []string{".*"})
	require.NoError(t, err)

	for _, m := range matches {
		assert.NotEqual(t, ".git", m, ".git must never appear in matches")
	}
}

func TestScanMatchesNestedDirPattern(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".cursor", "rules"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cursor", "rules", "a.mdc"), []byte("root"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "packages", "app", ".cursor"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "packages", "app", ".cursor", "b.mdc"), []byte("nested"), 0644))

	matches, err := ScanMatches(dir, []string{".cursor/"})
	require.NoError(t, err)

	assert.Contains(t, matches, ".cursor")
	assert.Contains(t, matches, "packages/app/.cursor", "directory pattern should match nested occurrences")
}

func TestScanMatchesDoubleStarPattern(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".github"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".github", "copilot-instructions.md"), []byte("x"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub", ".github"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sub", ".github", "copilot-instructions.md"), []byte("y"), 0644))

	// Pattern with / is NOT recursive by default in gitignore
	matches, err := ScanMatches(dir, []string{".github/copilot-instructions.md"})
	require.NoError(t, err)
	assert.Contains(t, matches, ".github/copilot-instructions.md")

	// Explicit ** prefix makes it recursive
	matches2, err := ScanMatches(dir, []string{"**/.github/copilot-instructions.md"})
	require.NoError(t, err)
	assert.Contains(t, matches2, ".github/copilot-instructions.md")
	assert.Contains(t, matches2, "sub/.github/copilot-instructions.md")
}

func TestSaveAllWithNegation(t *testing.T) {
	projectDir := t.TempDir()
	vaultDir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), []byte("root"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(projectDir, "vendor"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "vendor", "CLAUDE.md"), []byte("vendor"), 0644))

	patterns := []string{"CLAUDE.md", "!vendor/CLAUDE.md"}
	result, err := SaveAll(projectDir, vaultDir, patterns)
	require.NoError(t, err)

	assert.Equal(t, []string{"CLAUDE.md"}, result.New)

	_, err = os.Stat(filepath.Join(vaultDir, "CLAUDE.md"))
	assert.NoError(t, err, "root CLAUDE.md should be saved")

	_, err = os.Stat(filepath.Join(vaultDir, "vendor", "CLAUDE.md"))
	assert.True(t, os.IsNotExist(err), "negated vendor/CLAUDE.md should not be saved")
}

func TestDeleteMatchesWithNegation(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("root"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "keep"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "keep", "CLAUDE.md"), []byte("keep"), 0644))

	patterns := []string{"CLAUDE.md", "!keep/CLAUDE.md"}
	deleted, err := DeleteMatches(dir, patterns)
	require.NoError(t, err)
	assert.Equal(t, 1, deleted)

	_, err = os.Stat(filepath.Join(dir, "CLAUDE.md"))
	assert.True(t, os.IsNotExist(err), "root CLAUDE.md should be deleted")

	got, err := os.ReadFile(filepath.Join(dir, "keep", "CLAUDE.md"))
	require.NoError(t, err)
	assert.Equal(t, []byte("keep"), got, "negated file should be preserved")
}

func TestFilesEqual(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.txt"), []byte("hello"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "c.txt"), []byte("world"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "empty1.txt"), []byte(""), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "empty2.txt"), []byte(""), 0644))

	assert.True(t, FilesEqual(filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")), "identical content")
	assert.False(t, FilesEqual(filepath.Join(dir, "a.txt"), filepath.Join(dir, "c.txt")), "different content")
	assert.True(t, FilesEqual(filepath.Join(dir, "empty1.txt"), filepath.Join(dir, "empty2.txt")), "both empty")
	assert.False(t, FilesEqual(filepath.Join(dir, "a.txt"), filepath.Join(dir, "nonexistent.txt")), "missing file")
}
