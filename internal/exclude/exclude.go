// Package exclude manages the aic-controlled section of .git/info/exclude
// to hide matched patterns from git without modifying .gitignore.
package exclude

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/jammythedreamer/ai-concealer/internal/logging"
)

const (
	markerStart = "# aic-managed-start"
	markerEnd   = "# aic-managed-end"
)

func excludePath(projectDir string) string {
	return filepath.Join(projectDir, ".git", "info", "exclude")
}

// Update writes the aic-managed section into .git/info/exclude.
// Patterns are placed between marker lines; existing aic section is replaced.
func Update(projectDir string, patterns []string) error {
	path := excludePath(projectDir)

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	existing, _ := os.ReadFile(path)
	content := string(existing)

	cleaned := removeSection(content)

	section := buildSection(patterns)

	var result string
	if strings.TrimSpace(cleaned) == "" {
		result = section + "\n"
	} else {
		result = strings.TrimRight(cleaned, "\n") + "\n\n" + section + "\n"
	}

	logging.Verbose("updating .git/info/exclude with %d patterns", len(patterns))
	return os.WriteFile(path, []byte(result), 0644)
}

// Remove cleans up the aic-managed section from .git/info/exclude.
func Remove(projectDir string) error {
	path := excludePath(projectDir)

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	cleaned := removeSection(string(data))
	logging.Verbose("removing aic section from .git/info/exclude")
	return os.WriteFile(path, []byte(cleaned), 0644)
}

func buildSection(patterns []string) string {
	var b strings.Builder
	b.WriteString(markerStart + "\n")
	for _, p := range patterns {
		b.WriteString(p + "\n")
	}
	b.WriteString(markerEnd)
	return b.String()
}

func removeSection(content string) string {
	startIdx := strings.Index(content, markerStart)
	if startIdx == -1 {
		return content
	}
	endIdx := strings.Index(content, markerEnd)
	if endIdx == -1 {
		return content[:startIdx]
	}

	before := content[:startIdx]
	after := content[endIdx+len(markerEnd):]

	result := strings.TrimRight(before, "\n") + strings.TrimLeft(after, "\n")
	if result != "" && !strings.HasSuffix(result, "\n") {
		result += "\n"
	}
	return result
}
