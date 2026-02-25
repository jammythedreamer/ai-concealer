// Package update provides background version checking against GitHub Releases.
package update

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/term"
)

const (
	repoAPI      = "https://api.github.com/repos/jammythedreamer/ai-concealer/releases/latest"
	cooldownFile = "last_update_check"
	cooldown     = 24 * time.Hour
)

// Result holds the outcome of a version check.
type Result struct {
	Latest  string
	Current string
}

// NeedsUpdate reports whether a newer version is available.
func (r *Result) NeedsUpdate() bool {
	return r != nil && r.Latest != "" && r.Latest != r.Current
}

// Message returns a user-facing update notification string.
func (r *Result) Message() string {
	if !r.NeedsUpdate() {
		return ""
	}
	return fmt.Sprintf(
		"A new version of aic is available: %s → %s\n  Update: brew upgrade aic",
		r.Current, r.Latest,
	)
}

var (
	resultOnce sync.Once
	result     *Result
	resultCh   = make(chan struct{})
)

// CheckInBackground starts a non-blocking version check. Call Collect() later
// to retrieve the result. The check is skipped when:
//   - AIC_NO_UPDATE_CHECK=1 is set
//   - stderr is not a terminal (CI/piped)
//   - the cooldown has not elapsed
//   - currentVersion is "dev" (local build)
func CheckInBackground(currentVersion, aicDir string) {
	resultOnce.Do(func() {
		go func() {
			defer close(resultCh)
			result = check(currentVersion, aicDir)
		}()
	})
}

// Collect waits up to 2 seconds for the background check to finish and returns
// the result (nil if timed out or no update).
func Collect() *Result {
	select {
	case <-resultCh:
		return result
	case <-time.After(2 * time.Second):
		return nil
	}
}

func check(currentVersion, aicDir string) *Result {
	if os.Getenv("AIC_NO_UPDATE_CHECK") == "1" {
		return nil
	}
	if !term.IsTerminal(int(os.Stderr.Fd())) {
		return nil
	}
	if currentVersion == "dev" || currentVersion == "" {
		return nil
	}
	if !cooldownElapsed(aicDir) {
		return nil
	}

	latest, err := fetchLatest()
	if err != nil {
		return nil
	}

	writeCooldown(aicDir)

	norm := func(v string) string { return strings.TrimPrefix(v, "v") }
	if norm(latest) == norm(currentVersion) {
		return nil
	}

	return &Result{Latest: latest, Current: currentVersion}
}

func cooldownElapsed(aicDir string) bool {
	p := filepath.Join(aicDir, cooldownFile)
	info, err := os.Stat(p)
	if err != nil {
		return true
	}
	return time.Since(info.ModTime()) >= cooldown
}

func writeCooldown(aicDir string) {
	p := filepath.Join(aicDir, cooldownFile)
	_ = os.WriteFile(p, []byte(time.Now().UTC().Format(time.RFC3339)), 0644)
}

func fetchLatest() (string, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(repoAPI)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}

	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", err
	}
	return release.TagName, nil
}
