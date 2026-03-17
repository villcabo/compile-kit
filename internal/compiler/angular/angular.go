package angular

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
const Name = "angular"

// Adapter implements compiler.Compiler for Angular projects.
type Adapter struct {
	runner compiler.CommandRunner
}

// New creates a new Angular adapter with the given CommandRunner.
func New(runner compiler.CommandRunner) *Adapter {
	return &Adapter{runner: runner}
}

// Name returns the adapter identifier.
func (a *Adapter) Name() string { return Name }

// Validate checks that the project config is valid for Angular builds.
func (a *Adapter) Validate(cfg *config.ProjectConfig) error {
	if cfg.Angular == nil {
		return fmt.Errorf("angular config required for type 'angular'")
	}
	// Check that angular.json exists in the project path
	angularJSON := filepath.Join(cfg.Path, "angular.json")
	if _, err := os.Stat(angularJSON); err != nil {
		return fmt.Errorf("angular.json not found at %s: %w", angularJSON, err)
	}
	return nil
}

// DetectVersion delegates to the version package for Angular version detection.
func (a *Adapter) DetectVersion(projectPath string) (string, error) {
	return version.Detect("angular", projectPath)
}

// detectPackageManager returns the appropriate package manager for the project.
// Resolution order: explicit config → pnpm-lock.yaml → yarn.lock → npm
func detectPackageManager(projectDir, configuredPM string) string {
	if configuredPM != "" {
		return configuredPM
	}
	if _, err := os.Stat(filepath.Join(projectDir, "pnpm-lock.yaml")); err == nil {
		return "pnpm"
	}
	if _, err := os.Stat(filepath.Join(projectDir, "yarn.lock")); err == nil {
		return "yarn"
	}
	return "npm"
}

// Build executes the Angular build and streams output to out.
func (a *Adapter) Build(ctx context.Context, bctx compiler.BuildContext, out io.Writer) (compiler.BuildResult, error) {
	cfg := bctx.Project
	angular := cfg.Angular

	projectDir := filepath.Join(bctx.WorkspaceRoot, cfg.Path)
	pkgManager := detectPackageManager(projectDir, "")

	// Build the ng build args
	ngArgs := []string{"ng", "build"}
	if angular.Configuration != "" {
		ngArgs = append(ngArgs, "--configuration", angular.Configuration)
	}
	if angular.OutputPath != "" {
		ngArgs = append(ngArgs, "--output-path", angular.OutputPath)
	}

	// Build the full command: {pkgManager} run build -- --configuration {configuration}
	// or: {pkgManager} exec ng build -- ...
	// We use: npx ng build ... (via pkgManager run approach)
	var (
		name string
		args []string
	)

	switch pkgManager {
	case "pnpm":
		name = "pnpm"
		args = append([]string{"exec"}, ngArgs...)
	case "yarn":
		name = "yarn"
		args = append([]string{"exec"}, ngArgs...)
	default: // npm
		name = "npx"
		args = ngArgs
	}

	if bctx.DryRun {
		fmt.Fprintf(out, "[dry-run] would execute: %s %v in %s\n", name, args, projectDir)
		return compiler.BuildResult{
			ProjectName:  cfg.Name,
			Version:      bctx.DetectedVersion,
			ArtifactPath: angular.OutputPath,
		}, nil
	}

	start := time.Now()
	if err := a.runner.Run(ctx, projectDir, out, nil, name, args...); err != nil {
		return compiler.BuildResult{}, fmt.Errorf("angular build failed: %w", err)
	}

	return compiler.BuildResult{
		ProjectName:  cfg.Name,
		Duration:     time.Since(start),
		Version:      bctx.DetectedVersion,
		ArtifactPath: angular.OutputPath,
	}, nil
}

func init() {
	compiler.Register(New(compiler.NewOSCommandRunner()))
}
