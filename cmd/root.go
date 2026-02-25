package cmd

import (
	"fmt"
	"os"

	"github.com/jammythedreamer/ai-concealer/internal/config"
	"github.com/jammythedreamer/ai-concealer/internal/logging"
	"github.com/jammythedreamer/ai-concealer/internal/ui"
	"github.com/jammythedreamer/ai-concealer/internal/update"
	"github.com/spf13/cobra"
)

var (
	verbose    bool
	debug      bool
	jsonOutput bool
)

var rootCmd = &cobra.Command{
	Use:   "aic",
	Short: "Hide AI config files from public repos while keeping them usable",
	Long: `aic (ai-concealer) manages AI configuration files (CLAUDE.md, .cursor/, etc.)
by backing them up to a private vault repo and hiding them via .git/info/exclude.
Your public repo stays clean with no trace of AI tooling.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		logging.SetFromFlags(verbose, debug)

		update.CheckInBackground(Version, config.AicDir())

		switch cmd.Name() {
		case "version", "help", "config", "completion":
			return nil
		}

		if _, err := config.LoadGlobalConfig(); err != nil {
			return fmt.Errorf("load global config: %w", err)
		}
		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if jsonOutput {
			return
		}
		if r := update.Collect(); r.NeedsUpdate() {
			fmt.Fprintln(os.Stderr)
			fmt.Fprintln(os.Stderr, ui.Info.Render(r.Message()))
		}
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "Debug output")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
}

func Execute() {
	if err := config.InitAicDir(); err != nil {
		ui.FormatError(err)
		os.Exit(1)
	}
	if err := rootCmd.Execute(); err != nil {
		ui.FormatError(err)
		os.Exit(1)
	}
}
