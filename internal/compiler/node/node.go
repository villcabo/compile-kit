package node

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
const Name = "node"

// Adapter implements compiler.Compiler for Node.js projects.
type Adapter struct {
	runner compiler.CommandRunner
}

// New creates a new Node adapter with the given CommandRunner.
func New(runner compiler.CommandRunner) *Adapter {
	return &Adapter{runner: runner}
}

// Name returns the adapter identifier.
func (a *Adapter) Name() string { return Name }

// Validate checks that the project config is valid for Node builds.
func (a *Adapter) Validate(cfg *config.ProjectConfig) error {
	if cfg.Node == nil {
		return fmt.Errorf("node config required for type 'node'")
	}
	if cfg.Node.Script == "" {
		return fmt.Errorf("node.script is required")
	}
	return nil
}

// DetectVersion delegates to the version package for Node version detection.
func (a *Adapter) DetectVersion(projectPath string) (string, error) {
	return version.Detect("node", projectPath)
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

// buildEnv creates the environment slice for the Node build command.
// It inherits the parent environment and overlays the node.env vars.
func buildEnv(nodeEnv map[string]string) []string {
	env := os.Environ()
	for k, v := range nodeEnv {
		env = append(env, k+"="+v)
	}
	return env
}

// Build executes the Node.js build script and streams output to out.
func (a *Adapter) Build(ctx context.Context, bctx compiler.BuildContext, out io.Writer) (compiler.BuildResult, error) {
	cfg := bctx.Project
	node := cfg.Node

	projectDir := filepath.Join(bctx.WorkspaceRoot, cfg.Path)
	pkgManager := detectPackageManager(projectDir, node.PackageManager)

	env := buildEnv(node.Env)

	if bctx.DryRun {
		if node.InstallFirst {
			fmt.Fprintf(out, "[dry-run] would execute: %s install in %s\n", pkgManager, projectDir)
		}
		fmt.Fprintf(out, "[dry-run] would execute: %s run %s in %s\n", pkgManager, node.Script, projectDir)
		return compiler.BuildResult{
			ProjectName: cfg.Name,
			Version:     bctx.DetectedVersion,
		}, nil
	}

	start := time.Now()

	// Install dependencies first if requested
	if node.InstallFirst {
		if err := a.runner.Run(ctx, projectDir, out, env, pkgManager, "install"); err != nil {
			return compiler.BuildResult{}, fmt.Errorf("node install failed: %w", err)
		}
	}

	// Run the script
	if err := a.runner.Run(ctx, projectDir, out, env, pkgManager, "run", node.Script); err != nil {
		return compiler.BuildResult{}, fmt.Errorf("node build failed: %w", err)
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
