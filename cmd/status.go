package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/jammythedreamer/ai-concealer/internal/config"
	"github.com/jammythedreamer/ai-concealer/internal/gitutil"
	"github.com/jammythedreamer/ai-concealer/internal/linker"
	"github.com/jammythedreamer/ai-concealer/internal/ui"
	"github.com/jammythedreamer/ai-concealer/internal/vault"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:     "status",
	Short:   "Show aic status for the current project",
	Example: `  aic status`,
	RunE:    runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func statusOrder(s linker.FileStatus) int {
	switch s {
	case linker.StatusModified:
		return 0
	case linker.StatusNotBackedUp:
		return 1
	case linker.StatusVaultOnly:
		return 2
	case linker.StatusSynced:
		return 3
	default:
		return 4
	}
}

func runStatus(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	projectDir, err := gitutil.TopLevel(cwd)
	if err != nil {
		return fmt.Errorf("not a git repository: %w", err)
	}

	state, err := config.LoadState()
	if err != nil {
		return fmt.Errorf("load state: %w", err)
	}

	projectID, ps := state.FindByPath(projectDir)
	if ps == nil {
		return ui.ErrorWithHint("project not initialized", "run 'aic init' first")
	}

	vaultName := ps.Vault
	vaultDir := vault.ProjectDir(vaultName, projectID)

	globalCfg, err := config.LoadGlobalConfig()
	if err != nil {
		return err
	}
	localCfg, _ := config.LoadLocalConfig(filepath.Join(vaultDir, ".aic.yml"))
	patterns := config.MergePatterns(globalCfg, localCfg)

	projectMatches, _ := linker.ScanMatches(projectDir, patterns)
	vaultMatches, _ := linker.ScanMatches(vaultDir, patterns)

	allSet := make(map[string]bool)
	for _, m := range projectMatches {
		allSet[m] = true
	}
	for _, m := range vaultMatches {
		allSet[m] = true
	}

	entries := make([]statusEntry, 0, len(allSet))
	maxLen := 0
	for relPath := range allSet {
		s := linker.CheckStatus(projectDir, vaultDir, relPath)
		entries = append(entries, statusEntry{path: relPath, status: s})
		if len(relPath) > maxLen {
			maxLen = len(relPath)
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		oi, oj := statusOrder(entries[i].status), statusOrder(entries[j].status)
		if oi != oj {
			return oi < oj
		}
		return entries[i].path < entries[j].path
	})

	if jsonOutput {
		return printStatusJSON(os.Stdout, entries, projectID, vaultName)
	}

	fmt.Printf("%s %s\n", ui.Muted.Render("project:"), ui.Bold.Render(projectID))
	fmt.Printf("%s %s\n", ui.Muted.Render("vault:  "), vaultName)
	fmt.Println()

	if len(entries) == 0 {
		fmt.Println(ui.Muted.Render("  No matching files found"))
		return nil
	}

	counts := map[linker.FileStatus]int{}
	for _, e := range entries {
		counts[e.status]++
		padding := maxLen - len(e.path) + 2
		spaces := ""
		for i := 0; i < padding; i++ {
			spaces += " "
		}
		fmt.Printf("  %s %s%s%s\n", ui.StatusIcon(e.status), e.path, spaces, ui.StatusLabel(e.status))
	}

	fmt.Println()
	var parts []string
	for _, s := range []linker.FileStatus{
		linker.StatusSynced,
		linker.StatusModified,
		linker.StatusNotBackedUp,
		linker.StatusVaultOnly,
	} {
		if c := counts[s]; c > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", c, s))
		}
	}
	fmt.Println("  " + ui.SummaryLine(parts))

	return nil
}

type statusEntry struct {
	path   string
	status linker.FileStatus
}

func printStatusJSON(w *os.File, entries []statusEntry, projectID, vaultName string) error {
	type jsonEntry struct {
		Path   string `json:"path"`
		Status string `json:"status"`
	}
	out := struct {
		Project string      `json:"project"`
		Vault   string      `json:"vault"`
		Files   []jsonEntry `json:"files"`
	}{
		Project: projectID,
		Vault:   vaultName,
	}
	for _, e := range entries {
		out.Files = append(out.Files, jsonEntry{Path: e.path, Status: e.status.String()})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
