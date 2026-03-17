package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/compile-kit/compile-kit/internal/config"
	"github.com/compile-kit/compile-kit/internal/executor"
	"github.com/compile-kit/compile-kit/internal/output"
)

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push artifacts to registry",
	Long: `Push tags and pushes built images to the configured docker registry.
Requires --env to select which registry to push to.`,
	RunE: runPush,
}

func runPush(cmd *cobra.Command, args []string) error {
	return executePush()
}

// executePush runs the full pipeline with an environment set (which triggers the push path in executor).
func executePush() error {
	if environment == "" {
		return &ExitError{
			Code: ExitCodeConfig,
			Err:  fmt.Errorf("--env is required for push (selects which registry to push to)"),
		}
	}

	cfg, err := config.Load(configFile)
	if err != nil {
		return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("loading config: %w", err)}
	}

	// Apply --project filter
	if len(projectFilter) > 0 {
		cfg.Projects = filterProjects(cfg.Projects, projectFilter)
		if len(cfg.Projects) == 0 {
			return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("no projects matched --project filter: %v", projectFilter)}
		}
	}

	dur, err := time.ParseDuration(timeout)
	if err != nil {
		return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("invalid --timeout %q: %w", timeout, err)}
	}

	ctx, cancel := context.WithTimeout(context.Background(), dur)
	defer cancel()

	tout := output.NewTextOutput(os.Stdout, verbose, debug, quiet)

	opts := executor.RunOptions{
		Config:          cfg,
		Environment:     environment,
		DryRun:          dryRun,
		ContinueOnError: !cfg.Settings.FailFast,
		MaxConcurrency:  cfg.Settings.MaxConcurrency,
		Out:             os.Stdout,
		OnProjectStart: func(name string) {
			tout.ProjectStarted(name)
		},
		OnProjectDone: func(result output.ProjectResult) {
			tout.ProjectDone(result.Name, result.Duration.String(), result.ArtifactPath)
		},
		OnProjectError: func(result output.ProjectResult) {
			tout.ProjectFailed(result.Name, result.Command, result.ExitCode, result.Stderr)
		},
	}

	results, runErr := executor.Run(ctx, opts)
	tout.Summary(results)

	if runErr != nil {
		return &ExitError{Code: ExitCodeBuild, Err: runErr}
	}
	for _, r := range results {
		if r.Status == output.StatusFailed {
			return &ExitError{Code: ExitCodeBuild, Err: fmt.Errorf("one or more projects failed during push")}
		}
	}

	return nil
}
