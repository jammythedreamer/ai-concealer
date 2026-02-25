// Package linker handles bidirectional file synchronization between
// a project working tree and its vault backup directory.
package linker

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	ignore "github.com/sabhiram/go-gitignore"

	"github.com/jammythedreamer/ai-concealer/internal/logging"
)

// FileStatus represents the sync state of a file between project and vault.
type FileStatus int

const (
	StatusSynced      FileStatus = iota // both exist with identical content
	StatusModified                      // both exist with different content
	StatusNotBackedUp                   // project only
	StatusVaultOnly                     // vault only
)

func (s FileStatus) String() string {
	switch s {
	case StatusSynced:
		return "synced"
	case StatusModified:
		return "modified"
	case StatusNotBackedUp:
		return "not backed up"
	case StatusVaultOnly:
		return "vault only"
	default:
		return "unknown"
	}
}

// FileInfo pairs a relative path with its sync status.
type FileInfo struct {
	RelPath string
	Status  FileStatus
}

// SyncResult summarizes the outcome of a save or restore operation.
type SyncResult struct {
	New       []string
	Modified  []string
	Unchanged []string
}

// HasChanges reports whether any files were created or modified.
func (r *SyncResult) HasChanges() bool {
	return len(r.New) > 0 || len(r.Modified) > 0
}

// Total returns the number of files processed (new + modified + unchanged).
func (r *SyncResult) Total() int {
	return len(r.New) + len(r.Modified) + len(r.Unchanged)
}

// ChangedCount returns the number of files that were created or modified.
func (r *SyncResult) ChangedCount() int {
	return len(r.New) + len(r.Modified)
}

// ScanMatches finds files/dirs in dir matching any of the given patterns.
// Patterns follow .gitignore semantics (recursive matching, negation, etc.).
func ScanMatches(dir string, patterns []string) ([]string, error) {
	gi := ignore.CompileIgnoreLines(patterns...)

	var matches []string

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		if rel == "." {
			return nil
		}
		if rel == ".git" {
			return filepath.SkipDir
		}

		checkPath := rel
		if d.IsDir() {
			checkPath = rel + "/"
		}

		if gi.MatchesPath(checkPath) {
			matches = append(matches, rel)
			logging.Debug("matched: %s", rel)
			if d.IsDir() {
				return filepath.SkipDir
			}
		}
		return nil
	})

	logging.Debug("scan found %d matches", len(matches))
	return matches, err
}

// SaveAll copies changed files from project to vault, skipping identical files.
// Returns a SyncResult classifying each match as New, Modified, or Unchanged.
func SaveAll(projectDir, vaultDir string, patterns []string) (*SyncResult, error) {
	matches, err := ScanMatches(projectDir, patterns)
	if err != nil {
		return nil, fmt.Errorf("scan project: %w", err)
	}

	result := &SyncResult{}
	for _, rel := range matches {
		src := filepath.Join(projectDir, rel)
		dst := filepath.Join(vaultDir, rel)

		srcInfo, err := os.Stat(src)
		if err != nil {
			continue
		}

		_, dstErr := os.Stat(dst)
		dstExists := dstErr == nil

		cat, err := syncEntry(src, dst, srcInfo, dstExists, rel)
		if err != nil {
			return result, err
		}
		result.append(cat, rel)
	}

	return result, nil
}

// RestoreAll copies changed files from vault to project, skipping identical files.
// Returns a SyncResult classifying each match as New, Modified, or Unchanged.
func RestoreAll(projectDir, vaultDir string, patterns []string) (*SyncResult, error) {
	matches, err := ScanMatches(vaultDir, patterns)
	if err != nil {
		return nil, fmt.Errorf("scan vault: %w", err)
	}

	result := &SyncResult{}
	for _, rel := range matches {
		src := filepath.Join(vaultDir, rel)
		dst := filepath.Join(projectDir, rel)

		srcInfo, err := os.Stat(src)
		if err != nil {
			continue
		}

		_, dstErr := os.Stat(dst)
		dstExists := dstErr == nil

		cat, err := syncEntry(src, dst, srcInfo, dstExists, rel)
		if err != nil {
			return result, err
		}
		result.append(cat, rel)
	}

	return result, nil
}

// RestoreMissing copies only files from vault that don't exist in project.
func RestoreMissing(projectDir, vaultDir string, patterns []string) (int, error) {
	matches, err := ScanMatches(vaultDir, patterns)
	if err != nil {
		return 0, fmt.Errorf("scan vault: %w", err)
	}

	restored := 0
	for _, rel := range matches {
		dst := filepath.Join(projectDir, rel)
		if _, err := os.Stat(dst); err == nil {
			continue
		}

		src := filepath.Join(vaultDir, rel)
		info, err := os.Stat(src)
		if err != nil {
			continue
		}

		if info.IsDir() {
			if err := copyDir(src, dst); err != nil {
				return restored, fmt.Errorf("restore dir %s: %w", rel, err)
			}
		} else {
			if err := copyFile(src, dst); err != nil {
				return restored, fmt.Errorf("restore %s: %w", rel, err)
			}
		}
		logging.Verbose("restored missing: %s", rel)
		restored++
	}

	return restored, nil
}

// DeleteMatches deletes matching files/dirs from dir.
func DeleteMatches(dir string, patterns []string) (int, error) {
	matches, err := ScanMatches(dir, patterns)
	if err != nil {
		return 0, fmt.Errorf("scan: %w", err)
	}

	deleted := 0
	for _, rel := range matches {
		target := filepath.Join(dir, rel)
		if _, err := os.Stat(target); os.IsNotExist(err) {
			continue
		}
		if err := os.RemoveAll(target); err != nil {
			return deleted, fmt.Errorf("delete %s: %w", rel, err)
		}
		logging.Verbose("deleted: %s", rel)
		deleted++
	}

	return deleted, nil
}

// HasLocalChanges returns files that exist in both project and vault but differ.
// Used by restore to detect unsaved local changes before overwriting.
func HasLocalChanges(projectDir, vaultDir string, patterns []string) ([]string, error) {
	vaultMatches, err := ScanMatches(vaultDir, patterns)
	if err != nil {
		return nil, fmt.Errorf("scan vault: %w", err)
	}

	var changed []string
	for _, rel := range vaultMatches {
		vaultPath := filepath.Join(vaultDir, rel)
		projectPath := filepath.Join(projectDir, rel)

		if _, err := os.Stat(projectPath); os.IsNotExist(err) {
			continue
		}

		vInfo, err := os.Stat(vaultPath)
		if err != nil {
			continue
		}
		pInfo, err := os.Stat(projectPath)
		if err != nil {
			continue
		}

		if vInfo.IsDir() && pInfo.IsDir() {
			for _, d := range diffDirConflicts(projectPath, vaultPath) {
				changed = append(changed, filepath.Join(rel, d))
			}
			continue
		}

		if vInfo.IsDir() != pInfo.IsDir() || !FilesEqual(projectPath, vaultPath) {
			changed = append(changed, rel)
		}
	}

	return changed, nil
}

// CheckStatus returns the sync status of a single file/dir.
func CheckStatus(projectDir, vaultDir, relPath string) FileStatus {
	projectPath := filepath.Join(projectDir, relPath)
	vaultPath := filepath.Join(vaultDir, relPath)

	_, pErr := os.Stat(projectPath)
	_, vErr := os.Stat(vaultPath)
	pExists := pErr == nil
	vExists := vErr == nil

	switch {
	case pExists && vExists:
		pInfo, _ := os.Stat(projectPath)
		vInfo, _ := os.Stat(vaultPath)
		if pInfo.IsDir() && vInfo.IsDir() {
			if len(diffDirFull(projectPath, vaultPath)) > 0 {
				return StatusModified
			}
			return StatusSynced
		}
		if !pInfo.IsDir() && !vInfo.IsDir() {
			if FilesEqual(projectPath, vaultPath) {
				return StatusSynced
			}
			return StatusModified
		}
		return StatusModified
	case pExists:
		return StatusNotBackedUp
	case vExists:
		return StatusVaultOnly
	default:
		return StatusNotBackedUp
	}
}

// FilesEqual compares two files byte-by-byte.
func FilesEqual(a, b string) bool {
	fa, err := os.Open(a)
	if err != nil {
		return false
	}
	defer fa.Close()

	fb, err := os.Open(b)
	if err != nil {
		return false
	}
	defer fb.Close()

	const bufSize = 4096
	bufA := make([]byte, bufSize)
	bufB := make([]byte, bufSize)

	for {
		nA, errA := fa.Read(bufA)
		nB, errB := fb.Read(bufB)

		if nA != nB || !bytes.Equal(bufA[:nA], bufB[:nB]) {
			return false
		}
		if errA == io.EOF && errB == io.EOF {
			return true
		}
		if errA != nil || errB != nil {
			return false
		}
	}
}

// diffDirConflicts returns files in both dirs with different content.
// Only considers files that exist on both sides (used for conflict detection).
func diffDirConflicts(projectPath, vaultPath string) []string {
	var changed []string

	if err := filepath.WalkDir(vaultPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(vaultPath, path)
		pFile := filepath.Join(projectPath, rel)

		if _, err := os.Stat(pFile); os.IsNotExist(err) {
			return nil
		}
		if !FilesEqual(pFile, path) {
			changed = append(changed, rel)
		}
		return nil
	}); err != nil {
		logging.Debug("walk vault conflicts failed: %v", err)
	}

	return changed
}

// diffDirFull returns all differences between two directories
// (modified, added, or deleted files). Used for CheckStatus.
func diffDirFull(projectPath, vaultPath string) []string {
	var diffs []string
	seen := make(map[string]bool)

	if err := filepath.WalkDir(vaultPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(vaultPath, path)
		seen[rel] = true
		pFile := filepath.Join(projectPath, rel)

		if _, err := os.Stat(pFile); os.IsNotExist(err) {
			diffs = append(diffs, rel)
			return nil
		}
		if !FilesEqual(pFile, path) {
			diffs = append(diffs, rel)
		}
		return nil
	}); err != nil {
		logging.Debug("walk vault diff failed: %v", err)
	}

	if err := filepath.WalkDir(projectPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(projectPath, path)
		if !seen[rel] {
			diffs = append(diffs, rel)
		}
		return nil
	}); err != nil {
		logging.Debug("walk project diff failed: %v", err)
	}

	return diffs
}

type syncCategory int

const (
	catNew syncCategory = iota
	catModified
	catUnchanged
)

func (r *SyncResult) append(cat syncCategory, rel string) {
	switch cat {
	case catNew:
		r.New = append(r.New, rel)
	case catModified:
		r.Modified = append(r.Modified, rel)
	case catUnchanged:
		r.Unchanged = append(r.Unchanged, rel)
	}
}

// syncEntry compares src and dst, copies if needed, and returns the category.
func syncEntry(src, dst string, srcInfo os.FileInfo, dstExists bool, rel string) (syncCategory, error) {
	if srcInfo.IsDir() {
		return syncDir(src, dst, dstExists, rel)
	}
	return syncFile(src, dst, dstExists, rel)
}

func syncFile(src, dst string, dstExists bool, rel string) (syncCategory, error) {
	if !dstExists {
		if err := copyFile(src, dst); err != nil {
			return catNew, fmt.Errorf("sync %s: %w", rel, err)
		}
		logging.Verbose("+ %s (new)", rel)
		return catNew, nil
	}

	dstInfo, err := os.Stat(dst)
	if err != nil {
		return catModified, fmt.Errorf("stat dst %s: %w", rel, err)
	}
	if dstInfo.IsDir() {
		os.RemoveAll(dst)
	} else if FilesEqual(src, dst) {
		logging.Verbose("= %s (unchanged)", rel)
		return catUnchanged, nil
	}

	if err := copyFile(src, dst); err != nil {
		return catModified, fmt.Errorf("sync %s: %w", rel, err)
	}
	logging.Verbose("△ %s (modified)", rel)
	return catModified, nil
}

func syncDir(src, dst string, dstExists bool, rel string) (syncCategory, error) {
	if !dstExists {
		if err := copyDir(src, dst); err != nil {
			return catNew, fmt.Errorf("sync dir %s: %w", rel, err)
		}
		logging.Verbose("+ %s (new dir)", rel)
		return catNew, nil
	}

	if !dirNeedsCopy(src, dst) {
		logging.Verbose("= %s (unchanged dir)", rel)
		return catUnchanged, nil
	}

	if err := copyDir(src, dst); err != nil {
		return catModified, fmt.Errorf("sync dir %s: %w", rel, err)
	}
	logging.Verbose("△ %s (modified dir)", rel)
	return catModified, nil
}

// dirNeedsCopy checks if copying srcDir to dstDir would change any files.
func dirNeedsCopy(srcDir, dstDir string) bool {
	changed := false
	if err := filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if changed {
			return filepath.SkipAll
		}
		rel, _ := filepath.Rel(srcDir, path)
		dstFile := filepath.Join(dstDir, rel)
		if _, err := os.Stat(dstFile); os.IsNotExist(err) {
			changed = true
			return filepath.SkipAll
		}
		if !FilesEqual(path, dstFile) {
			changed = true
			return filepath.SkipAll
		}
		return nil
	}); err != nil {
		logging.Debug("walk src dir failed: %v", err)
	}
	return changed
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, srcInfo.Mode().Perm())
	if err != nil {
		return err
	}

	if _, err = io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)

		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		return copyFile(path, target)
	})
}
