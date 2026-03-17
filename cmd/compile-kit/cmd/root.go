package cmd

import (
	"github.com/spf13/cobra"

	// Blank imports register all compiler adapters via their init() functions.
	_ "github.com/compile-kit/compile-kit/internal/compiler/angular"
	_ "github.com/compile-kit/compile-kit/internal/compiler/gocompiler"
	_ "github.com/compile-kit/compile-kit/internal/compiler/gradle"
	_ "github.com/compile-kit/compile-kit/internal/compiler/node"
)

// Global flags — persistent, available to all sub-commands.
var (
	configFile   string
	outputFormat string
	verbose      bool
	debug        bool
	quiet        bool
	noColor      bool
	jsonOutput   bool
	dryRun       bool
	ciMode       bool
	environment  string
	timeout      string
)

var rootCmd = &cobra.Command{
	Use:   "compile-kit",
	Short: "Multi-technology build orchestrator",
	Long: `compile-kit orchestrates builds for Gradle, Angular, Go, Node and Docker projects
from a single YAML configuration.`,
	SilenceUsage: true,
}

// Execute is the entry point called from main.
// It inspects the error returned by cobra and calls os.Exit with the correct code.
func Execute() {
	rootCmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return &ExitError{Code: ExitCodeConfig, Err: err}
	})

	if err := rootCmd.Execute(); err != nil {
		handleCommandError(rootCmd, err)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "compile-kit.yml", "Path to config file")
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "text", "Output format: text or json")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "Debug output (includes commands)")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "Quiet mode (errors only)")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable colors and animations")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "JSON output (alias for --output json)")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Simulate execution without running")
	rootCmd.PersistentFlags().BoolVar(&ciMode, "ci", false, "CI mode (disables TUI, plain text output)")
	rootCmd.PersistentFlags().StringVar(&environment, "env", "", "Build environment (selects registry)")
	rootCmd.PersistentFlags().StringVar(&timeout, "timeout", "1h", "Global execution timeout (e.g. 30m, 2h)")

	rootCmd.AddCommand(buildCmd, pushCmd, runCmd, validateCmd, listCmd, initCmd)
}
