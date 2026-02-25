package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("aic %s (commit: %s, built: %s)\n", Version, Commit, Date)
	},
}

func VersionString() string {
	return fmt.Sprintf("aic %s (commit: %s, built: %s)", Version, Commit, Date)
}

func init() {
	rootCmd.AddCommand(versionCmd)
	rootCmd.Version = Version
	rootCmd.SetVersionTemplate(VersionString() + "\n")
}
