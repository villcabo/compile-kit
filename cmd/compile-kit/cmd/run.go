package cmd

import (
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Build and push (build + push in sequence)",
	Long: `Run executes a full build followed by a push to the configured registry.
Equivalent to running 'compile-kit build' then 'compile-kit push'.
Requires --env to select which registry to push to.`,
	RunE: runRun,
}

func runRun(cmd *cobra.Command, args []string) error {
	// Build phase
	if err := executeBuild(false); err != nil {
		return err
	}

	// Push phase (requires --env)
	if environment != "" {
		if err := executePush(); err != nil {
			return err
		}
	}

	return nil
}
