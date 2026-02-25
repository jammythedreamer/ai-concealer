// Package gitutil wraps git CLI commands used by aic.
package gitutil

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jammythedreamer/ai-concealer/internal/logging"
)

func run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	logging.Verbose("git %s (in %s)", strings.Join(args, " "), dir)

	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))
	if err != nil {
		return output, fmt.Errorf("git %s: %s: %w", strings.Join(args, " "), output, err)
	}
	logging.Debug("git output: %s", output)
	return output, nil
}

// IsGitRepo reports whether dir is inside a git repository.
func IsGitRepo(dir string) bool {
	_, err := run(dir, "rev-parse", "--git-dir")
	return err == nil
}

// TopLevel returns the root directory of the git repository containing dir.
func TopLevel(dir string) (string, error) {
	out, err := run(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return filepath.Clean(out), nil
}

// RemoteURL returns the URL of the "origin" remote for the repo at dir.
func RemoteURL(dir string) (string, error) {
	out, err := run(dir, "remote", "get-url", "origin")
	if err != nil {
		return "", err
	}
	return out, nil
}

// HeadShortHash returns the abbreviated (7-char) commit hash of HEAD.
func HeadShortHash(dir string) (string, error) {
	out, err := run(dir, "rev-parse", "--short=7", "HEAD")
	if err != nil {
		return "", err
	}
	return out, nil
}

// Clone clones a remote repository into dest.
func Clone(url, dest string) error {
	_, err := run("", "clone", url, dest)
	return err
}

// InitRepo initializes a new git repository in dir.
func InitRepo(dir string) error {
	_, err := run(dir, "init")
	return err
}

// Pull runs git pull --ff-only in dir.
func Pull(dir string) error {
	_, err := run(dir, "pull", "--ff-only")
	return err
}

// Push pushes commits to the remote, setting upstream if needed.
func Push(dir string) error {
	if !HasUpstreamBranch(dir) {
		_, err := run(dir, "push", "-u", "origin", "HEAD")
		return err
	}
	_, err := run(dir, "push")
	return err
}

// CommitAll stages and commits changes in the given directory.
// If paths are provided, only those paths are staged (relative to dir).
// If no paths are provided, all changes are staged (git add -A).
func CommitAll(dir, message string, paths ...string) (bool, error) {
	if len(paths) > 0 {
		args := append([]string{"add", "--"}, paths...)
		if _, err := run(dir, args...); err != nil {
			return false, err
		}
	} else {
		if _, err := run(dir, "add", "-A"); err != nil {
			return false, err
		}
	}

	status, err := run(dir, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	if status == "" {
		logging.Debug("no changes to commit in %s", dir)
		return false, nil
	}

	if _, err := run(dir, "commit", "-m", message); err != nil {
		return false, err
	}
	return true, nil
}

// HasRemote reports whether the repo at dir has any configured remotes.
func HasRemote(dir string) bool {
	out, err := run(dir, "remote")
	return err == nil && strings.TrimSpace(out) != ""
}

// Fetch fetches updates from all remotes.
func Fetch(dir string) error {
	_, err := run(dir, "fetch")
	return err
}

// AheadBehind returns (ahead, behind) commit counts relative to origin.
func AheadBehind(dir string) (int, int, error) {
	out, err := run(dir, "rev-list", "--left-right", "--count", "HEAD...@{upstream}")
	if err != nil {
		return 0, 0, err
	}

	var ahead, behind int
	n, serr := fmt.Sscanf(out, "%d\t%d", &ahead, &behind)
	if serr != nil || n != 2 {
		return 0, 0, fmt.Errorf("parse rev-list output %q: %v", out, serr)
	}
	return ahead, behind, nil
}

// HasUpstreamBranch checks whether the current branch has a remote tracking branch.
// Returns false for empty repos or detached HEAD states.
func HasUpstreamBranch(dir string) bool {
	_, err := run(dir, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}")
	return err == nil
}

// SafePull fetches and pulls only when the vault repo has an upstream branch.
// Empty repos or repos without a tracking branch are silently skipped.
func SafePull(dir string) error {
	if !HasUpstreamBranch(dir) {
		logging.Verbose("no upstream branch, skipping pull for %s", dir)
		return nil
	}
	if err := Pull(dir); err != nil {
		return fmt.Errorf("pull failed (resolve conflicts manually in %s): %w", dir, err)
	}
	return nil
}

// HasUncommittedChanges reports whether the working tree has uncommitted changes.
func HasUncommittedChanges(dir string) (bool, error) {
	out, err := run(dir, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}
