package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/compile-kit/compile-kit/internal/config"
	"github.com/compile-kit/compile-kit/internal/executor"
	"github.com/compile-kit/compile-kit/internal/output"
	"github.com/compile-kit/compile-kit/internal/tui"
)

// projectFilter holds the --project flag values.
var projectFilter []string

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build one or more projects",
	Long:  `Build compiles all configured projects (or a subset via --project flags) in dependency order.`,
	RunE:  runBuild,
}

func init() {
	buildCmd.Flags().StringArrayVarP(&projectFilter, "project", "p", nil, "Project name to build (repeatable, e.g. -p api -p frontend)")
}

// runBuild implements the build sub-command.
func runBuild(cmd *cobra.Command, args []string) error {
	return executeBuild(false)
}

// executeBuild contains the shared logic used by build and run.
// pushOnly=false means build only; pushOnly is handled by push.go separately.
func executeBuild(withPush bool) error {
	// 1. Load config
	cfg, err := config.Load(configFile)
	if err != nil {
		return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("loading config: %w", err)}
	}

	// 2. Apply --project filter
	if len(projectFilter) > 0 {
		cfg.Projects = filterProjects(cfg.Projects, projectFilter)
		if len(cfg.Projects) == 0 {
			return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("no projects matched --project filter: %v", projectFilter)}
		}
	}

	// 3. Parse timeout
	dur, err := time.ParseDuration(timeout)
	if err != nil {
		return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("invalid --timeout value %q: %w", timeout, err)}
	}

	// 4. Set up context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), dur)
	defer cancel()

	// 5. Decide output mode
	useColor := output.ShouldUseColor(noColor || ciMode)
	useJSON := jsonOutput || outputFormat == "json"

	// 6. Collect project names for TUI model
	projectNames := make([]string, len(cfg.Projects))
	for i, p := range cfg.Projects {
		projectNames[i] = p.Name
	}

	opts := executor.RunOptions{
		Config:          cfg,
		Environment:     environment,
		DryRun:          dryRun,
		ContinueOnError: !cfg.Settings.FailFast,
		MaxConcurrency:  cfg.Settings.MaxConcurrency,
		Out:             os.Stdout,
	}

	var results []output.ProjectResult

	if useColor && !useJSON {
		// TUI mode — bubbletea takes over stdout
		m := tui.NewModel(projectNames)

		opts.OnProjectStart = func(name string) {
			// handled by bubbletea program.Send
		}
		opts.OnProjectStep = func(name, step string) {
			// handled by bubbletea program.Send
		}

		// Run executor concurrently while bubbletea is running
		var runErr error
		var runResults []output.ProjectResult

		// Use a channel to pass results from the executor goroutine
		doneCh := make(chan struct{})

		p := tea.NewProgram(m, tea.WithAltScreen())

		// Wire TUI callbacks after creating the program
		opts.OnProjectStart = func(name string) {
			p.Send(tui.BuildStartedMsg{ProjectName: name})
		}
		opts.OnProjectStep = func(name, step string) {
			p.Send(tui.BuildStepMsg{ProjectName: name, Step: step})
		}
		opts.OnProjectDone = func(result output.ProjectResult) {
			p.Send(tui.BuildDoneMsg{Result: result})
		}
		opts.OnProjectError = func(result output.ProjectResult) {
			p.Send(tui.BuildErrorMsg{Result: result})
		}

		// Run executor in background
		go func() {
			defer close(doneCh)
			runResults, runErr = executor.Run(ctx, opts)
			p.Send(tui.AllDoneMsg{Results: runResults})
		}()

		if _, err := p.Run(); err != nil {
			return fmt.Errorf("TUI error: %w", err)
		}

		<-doneCh
		results = runResults
		err = runErr
	} else if useJSON {
		// JSON output mode
		jout := output.NewJSONOutput(os.Stdout)
		opts.OnProjectStart = func(name string) {
			_ = jout.Emit(output.BuildEvent{Type: "project_start", Project: name})
		}
		opts.OnProjectDone = func(result output.ProjectResult) {
			_ = jout.Emit(output.BuildEvent{
				Type:         "project_done",
				Project:      result.Name,
				Duration:     result.Duration.String(),
				ArtifactPath: result.ArtifactPath,
			})
		}
		opts.OnProjectError = func(result output.ProjectResult) {
			_ = jout.Emit(output.BuildEvent{
				Type:    "project_error",
				Project: result.Name,
				Error:   result.Error,
				Command: result.Command,
			})
		}

		results, err = executor.Run(ctx, opts)
		_ = jout.Summary(results)
	} else {
		// Plain text mode (CI / --no-color / --ci)
		tout := output.NewTextOutput(os.Stdout, verbose, debug, quiet)
		opts.OnProjectStart = func(name string) {
			tout.ProjectStarted(name)
		}
		opts.OnProjectDone = func(result output.ProjectResult) {
			tout.ProjectDone(result.Name, result.Duration.String(), result.ArtifactPath)
		}
		opts.OnProjectError = func(result output.ProjectResult) {
			tout.ProjectFailed(result.Name, result.Command, result.ExitCode, result.Stderr)
		}

		results, err = executor.Run(ctx, opts)
		tout.Summary(results)
	}

	// 7. Check for failures → exit 1
	if err != nil {
		return &ExitError{Code: ExitCodeBuild, Err: err}
	}
	for _, r := range results {
		if r.Status == output.StatusFailed {
			return &ExitError{Code: ExitCodeBuild, Err: fmt.Errorf("one or more projects failed")}
		}
	}

	// Verbose config dump
	if verbose && !useJSON {
		printVerboseConfig(cfg)
	}

	return nil
}

// filterProjects returns only projects whose names are in the filter list.
func filterProjects(projects []config.ProjectConfig, names []string) []config.ProjectConfig {
	filterSet := make(map[string]bool, len(names))
	for _, n := range names {
		filterSet[n] = true
	}
	var filtered []config.ProjectConfig
	for _, p := range projects {
		if filterSet[p.Name] {
			filtered = append(filtered, p)
		}
	}
	return filtered
}

// printVerboseConfig prints the resolved config as JSON to stdout.
func printVerboseConfig(cfg *config.WorkspaceConfig) {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not marshal config: %v\n", err)
		return
	}
	fmt.Printf("\n--- Resolved Config ---\n%s\n", string(b))
}
