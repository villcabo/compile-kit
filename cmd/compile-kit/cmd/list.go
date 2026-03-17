package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/compile-kit/compile-kit/internal/config"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured projects",
	Long:  `List prints a summary table of all projects defined in compile-kit.yml.`,
	RunE:  runList,
}

func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(configFile)
	if err != nil {
		return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("loading config: %w", err)}
	}

	if len(cfg.Projects) == 0 {
		fmt.Fprintln(os.Stdout, "No projects configured.")
		return nil
	}

	// Print header
	fmt.Fprintf(os.Stdout, "%-24s  %-10s  %-32s  %s\n", "NAME", "TYPE", "PATH", "PARALLEL")
	fmt.Fprintf(os.Stdout, "%-24s  %-10s  %-32s  %s\n",
		"────────────────────────",
		"──────────",
		"────────────────────────────────",
		"────────",
	)

	for _, p := range cfg.Projects {
		parallel := "false"
		if p.Parallel {
			parallel = "true"
		}

		// Shorten path for display
		displayPath := p.Path
		if len(displayPath) > 32 {
			displayPath = "…" + displayPath[len(displayPath)-31:]
		}

		fmt.Fprintf(os.Stdout, "%-24s  %-10s  %-32s  %s\n",
			truncateStr(p.Name, 24),
			truncateStr(p.Type, 10),
			truncateStr(displayPath, 32),
			parallel,
		)
	}

	return nil
}

// truncateStr truncates s to at most maxLen characters.
func truncateStr(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return "…"
	}
	return s[:maxLen-1] + "…"
}
