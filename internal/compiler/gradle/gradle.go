package gradle

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/config"
	"github.com/compile-kit/compile-kit/internal/version"
)

// Name is the identifier for this adapter in the registry.
const Name = "gradle"

// Adapter implements compiler.Compiler for Gradle projects.
type Adapter struct {
	runner compiler.CommandRunner
}

// New creates a new Gradle adapter with the given CommandRunner.
func New(runner compiler.CommandRunner) *Adapter {
	return &Adapter{runner: runner}
}

// Name returns the adapter identifier.
func (a *Adapter) Name() string { return Name }

// Validate checks that the project config is valid for Gradle builds.
func (a *Adapter) Validate(cfg *config.ProjectConfig) error {
	if cfg.Gradle == nil {
		return fmt.Errorf("gradle config required for type 'gradle'")
	}
	if cfg.Gradle.Task == "" {
		return fmt.Errorf("gradle.task is required")
	}
	return nil
}

// DetectVersion delegates to the version package for Gradle version detection.
func (a *Adapter) DetectVersion(projectPath string) (string, error) {
	return version.Detect("gradle", projectPath)
}

// Build executes the Gradle build and streams output to out.
func (a *Adapter) Build(ctx context.Context, bctx compiler.BuildContext, out io.Writer) (compiler.BuildResult, error) {
	cfg := bctx.Project
	gradle := cfg.Gradle

	// Determine executable: use ./gradlew if wrapper=true and the file exists
	executable := "gradle"
	if gradle.Wrapper {
		wrapper := filepath.Join(bctx.WorkspaceRoot, cfg.Path, "gradlew")
		if _, err := os.Stat(wrapper); err == nil {
			executable = "./gradlew"
		}
	}

	// Build args: task first
	args := []string{gradle.Task}

	// Flavor as -P property
	if gradle.Flavor != "" {
		args = append(args, "-Pflavor="+gradle.Flavor)
	}

	// Additional properties
	for k, v := range gradle.Properties {
		args = append(args, fmt.Sprintf("-P%s=%s", k, v))
	}

	// Daemon control: --no-daemon if daemon=false OR running in CI
	noDaemon := !gradle.Daemon || os.Getenv("CI") == "true"
	if noDaemon {
		args = append(args, "--no-daemon")
	}

	projectDir := filepath.Join(bctx.WorkspaceRoot, cfg.Path)

	if bctx.DryRun {
		fmt.Fprintf(out, "[dry-run] would execute: %s %v in %s\n", executable, args, projectDir)
		return compiler.BuildResult{
			ProjectName: cfg.Name,
			Version:     bctx.DetectedVersion,
		}, nil
	}

	start := time.Now()
	if err := a.runner.Run(ctx, projectDir, out, nil, executable, args...); err != nil {
		return compiler.BuildResult{}, fmt.Errorf("gradle build failed: %w", err)
	}

	return compiler.BuildResult{
		ProjectName: cfg.Name,
		Duration:    time.Since(start),
		Version:     bctx.DetectedVersion,
	}, nil
}

func init() {
	compiler.Register(New(compiler.NewOSCommandRunner()))
}
