// Package project derives stable, filesystem-safe project identifiers
// from git remote URLs or directory names.
package project

import (
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jammythedreamer/ai-concealer/internal/gitutil"
	"github.com/jammythedreamer/ai-concealer/internal/logging"
)

var sshPattern = regexp.MustCompile(`^[\w.-]+@([\w.-]+):(.*?)(?:\.git)?$`)
var unsafeChars = regexp.MustCompile(`[^a-zA-Z0-9._-]`)

// IDFromRemoteURL converts a git remote URL to a safe directory name.
//   - git@github.com:user/my-app.git  -> github.com_user_my-app
//   - https://github.com/user/my-app.git -> github.com_user_my-app
func IDFromRemoteURL(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)

	if m := sshPattern.FindStringSubmatch(rawURL); m != nil {
		host := m[1]
		path := m[2]
		id := host + "/" + path
		return sanitize(id)
	}

	if u, err := url.Parse(rawURL); err == nil && u.Host != "" {
		path := strings.TrimSuffix(u.Path, ".git")
		path = strings.TrimPrefix(path, "/")
		id := u.Host + "/" + path
		return sanitize(id)
	}

	return sanitize(rawURL)
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, ":", "_")
	s = strings.ReplaceAll(s, "/", "_")
	s = unsafeChars.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	return s
}

// DetectID determines the project ID from the given git repo directory.
// Uses origin remote URL if available, otherwise falls back to directory name.
func DetectID(dir string) (string, error) {
	remoteURL, err := gitutil.RemoteURL(dir)
	if err == nil && remoteURL != "" {
		id := IDFromRemoteURL(remoteURL)
		logging.Verbose("project ID from remote: %s -> %s", remoteURL, id)
		return id, nil
	}

	base := filepath.Base(dir)
	id := sanitize(base)
	logging.Verbose("project ID from directory name: %s -> %s", dir, id)
	return id, nil
}
