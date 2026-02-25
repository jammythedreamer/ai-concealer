// Package vault manages vault repositories where AI config files are stored.
package vault

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/jammythedreamer/ai-concealer/internal/config"
	"github.com/jammythedreamer/ai-concealer/internal/gitutil"
	"github.com/jammythedreamer/ai-concealer/internal/logging"
)

// VaultsDir returns the parent directory for all vaults (~/.aic/vaults).
func VaultsDir() string {
	return filepath.Join(config.AicDir(), "vaults")
}

// VaultDir returns the local directory for a named vault.
func VaultDir(name string) string {
	return filepath.Join(VaultsDir(), name)
}

// ProjectDir returns the directory inside a vault for the given project.
func ProjectDir(vaultName, projectID string) string {
	return filepath.Join(VaultDir(vaultName), projectID)
}

// EnsureVault ensures the vault repo exists locally.
// If the URL in config is empty, initializes a local git repo.
// If the URL is set and the repo doesn't exist locally, clones it.
func EnsureVault(name string, cfg *config.GlobalConfig) error {
	url := cfg.Vaults[name]
	vaultPath := VaultDir(name)

	if gitutil.IsGitRepo(vaultPath) {
		return nil
	}

	if url == "" {
		logging.Verbose("initializing local vault at %s", vaultPath)
		if err := os.MkdirAll(vaultPath, 0755); err != nil {
			return fmt.Errorf("create vault dir: %w", err)
		}
		return gitutil.InitRepo(vaultPath)
	}

	logging.Verbose("cloning vault %s from %s", name, url)
	if err := os.MkdirAll(filepath.Dir(vaultPath), 0755); err != nil {
		return err
	}
	return gitutil.Clone(url, vaultPath)
}

// EnsureProjectDir creates the project subdirectory inside a vault.
func EnsureProjectDir(vaultName, projectID string) error {
	dir := ProjectDir(vaultName, projectID)
	return os.MkdirAll(dir, 0755)
}

// MigrateProjectFiles copies all files from the old vault's project directory
// to the new vault's project directory.
func MigrateProjectFiles(oldVaultName, newVaultName, projectID string) error {
	srcDir := ProjectDir(oldVaultName, projectID)
	dstDir := ProjectDir(newVaultName, projectID)

	if _, err := os.Stat(srcDir); os.IsNotExist(err) {
		logging.Verbose("no files to migrate from %s", srcDir)
		return nil
	}

	return filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(srcDir, path)
		if rel == "." {
			return nil
		}
		target := filepath.Join(dstDir, rel)

		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}

		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		srcInfo, err := d.Info()
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()

		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, srcInfo.Mode().Perm())
		if err != nil {
			return err
		}

		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		if err := out.Close(); err != nil {
			return err
		}

		logging.Verbose("migrated: %s", rel)
		return nil
	})
}

// NameFromURL derives a vault name from a remote URL.
func NameFromURL(rawURL string) string {
	base := filepath.Base(rawURL)
	name := base
	if ext := filepath.Ext(name); ext != "" {
		name = name[:len(name)-len(ext)]
	}
	return name
}
