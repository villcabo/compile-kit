package cmd

import (
	"bufio"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/compile-kit/compile-kit/internal/scanner"
)

var (
	autoInit    bool
	scanDepth   int
	excludeDirs []string
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize or update compile-kit.yml by scanning the workspace",
	Long: `Init scans the workspace for recognizable projects (Gradle, Angular, Go, Node, Docker)
and generates or updates compile-kit.yml.

If compile-kit.yml already exists, only newly detected projects (not already listed) are shown.
Use --auto to skip confirmation prompts and add all detected projects automatically.`,
	RunE: runInit,
}

func init() {
	initCmd.Flags().BoolVar(&autoInit, "auto", false, "Add all detected projects without prompting")
	initCmd.Flags().IntVar(&scanDepth, "depth", 5, "Maximum directory scan depth")
	initCmd.Flags().StringArrayVar(&excludeDirs, "exclude", nil, "Additional directory names to exclude from scan")
}

func runInit(cmd *cobra.Command, args []string) error {
	// 1. Determine workspace root (directory of the config file)
	workspaceRoot := "."
	if configFile != "" {
		// Use the directory containing the config file as root
		fi, err := os.Stat(configFile)
		if err == nil && !fi.IsDir() {
			dir := configFile
			for i := len(dir) - 1; i >= 0; i-- {
				if dir[i] == '/' || dir[i] == '\\' {
					dir = dir[:i]
					break
				}
			}
			if dir != configFile {
				workspaceRoot = dir
			}
		}
	}

	// 2. Scan workspace
	if !quiet {
		fmt.Fprintf(os.Stdout, "Scanning %s (depth: %d)...\n", workspaceRoot, scanDepth)
	}

	detected, err := scanner.Walk(scanner.WalkOptions{
		Root:     workspaceRoot,
		MaxDepth: scanDepth,
		Exclude:  excludeDirs,
	})
	if err != nil {
		return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("scanning workspace: %w", err)}
	}

	if len(detected) == 0 {
		fmt.Fprintln(os.Stdout, "No projects detected.")
		return nil
	}

	if !quiet {
		fmt.Fprintf(os.Stdout, "Detected %d project(s).\n\n", len(detected))
	}

	// 3. Check if compile-kit.yml exists — if so, compute diff
	var newProjects []scanner.DetectedProject
	var existingNames []string

	_, statErr := os.Stat(configFile)
	configExists := statErr == nil

	if configExists {
		diffResult, err := scanner.Diff(detected, configFile)
		if err != nil {
			return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("computing diff: %w", err)}
		}
		newProjects = diffResult.NewProjects
		existingNames = diffResult.ExistingProjects

		if len(existingNames) > 0 && !quiet {
			fmt.Fprintf(os.Stdout, "Already configured (%d):\n", len(existingNames))
			for _, name := range existingNames {
				fmt.Fprintf(os.Stdout, "  · %s\n", name)
			}
			fmt.Fprintln(os.Stdout)
		}
	} else {
		newProjects = detected
	}

	if len(newProjects) == 0 {
		fmt.Fprintln(os.Stdout, "All detected projects are already configured. Nothing to add.")
		return nil
	}

	// 4. For each new project: auto-add or prompt
	var toAdd []scanner.DetectedProject
	var skipped int

	in := bufio.NewReader(os.Stdin)

	for _, p := range newProjects {
		previewYAML := scanner.GenerateProjectYAML(p)

		if autoInit {
			toAdd = append(toAdd, p)
			if !quiet {
				fmt.Fprintf(os.Stdout, "  + %s (%s) → %s\n", p.Name, p.Type, p.Path)
			}
			continue
		}

		// Interactive prompt
		add, err := scanner.PromptAddProject(p, previewYAML, in)
		if err != nil {
			return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("reading input: %w", err)}
		}
		if add {
			toAdd = append(toAdd, p)
		} else {
			skipped++
		}
	}

	if len(toAdd) == 0 {
		fmt.Fprintf(os.Stdout, "\nNothing added (%d skipped).\n", skipped)
		return nil
	}

	// 5. Write config
	if configExists {
		if err := scanner.AppendProjectsToConfig(configFile, toAdd, nil); err != nil {
			return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("appending to config: %w", err)}
		}
	} else {
		if err := scanner.CreateNewConfig(configFile, toAdd); err != nil {
			return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("creating config: %w", err)}
		}
	}

	// 6. Summary
	fmt.Fprintf(os.Stdout, "\n✓  %d added, %d skipped, %d already configured\n",
		len(toAdd), skipped, len(existingNames))
	if !configExists {
		fmt.Fprintf(os.Stdout, "✓  Created %s\n", configFile)
	} else {
		fmt.Fprintf(os.Stdout, "✓  Updated %s\n", configFile)
	}

	return nil
}
