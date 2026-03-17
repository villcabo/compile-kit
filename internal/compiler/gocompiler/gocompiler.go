package gocompiler

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/config"
	"github.com/compile-kit/compile-kit/internal/version"
)

// Name is the identifier for this adapter in the registry.
const Name = "go"

// Adapter implements compiler.Compiler for Go projects.
type Adapter struct {
	runner compiler.CommandRunner
}

// New creates a new Go adapter with the given CommandRunner.
func New(runner compiler.CommandRunner) *Adapter {
	return &Adapter{runner: runner}
}

// Name returns the adapter identifier.
func (a *Adapter) Name() string { return Name }

// Validate checks that the project config is valid for Go builds.
func (a *Adapter) Validate(cfg *config.ProjectConfig) error {
	if cfg.Go == nil {
		return fmt.Errorf("go config required for type 'go'")
	}
	if cfg.Go.Main == "" {
		return fmt.Errorf("go.main is required")
	}
	return nil
}

// DetectVersion delegates to the version package for Go version detection.
func (a *Adapter) DetectVersion(projectPath string) (string, error) {
	return version.Detect("go", projectPath)
}

// buildTarget represents a single GOOS/GOARCH combination.
type buildTarget struct {
	goos   string
	goarch string
}

// targets computes the cartesian product of OS and Arch arrays.
// Falls back to the current platform if both are empty.
func targets(goCfg *config.GoConfig) []buildTarget {
	if len(goCfg.OS) == 0 && len(goCfg.Arch) == 0 {
		return []buildTarget{{goos: "", goarch: ""}}
	}

	osList := goCfg.OS
	if len(osList) == 0 {
		osList = []string{""}
	}
	archList := goCfg.Arch
	if len(archList) == 0 {
		archList = []string{""}
	}

	result := make([]buildTarget, 0, len(osList)*len(archList))
	for _, goos := range osList {
		for _, goarch := range archList {
			result = append(result, buildTarget{goos: goos, goarch: goarch})
		}
	}
	return result
}

// outputPath returns the output binary path for a given target.
// If multiple targets, appends -{GOOS}-{GOARCH} suffix.
// If single target (no OS/Arch specified), uses go.output directly.
func outputPath(base string, t buildTarget, multi bool) string {
	if !multi || (t.goos == "" && t.goarch == "") {
		return base
	}
	suffix := ""
	if t.goos != "" {
		suffix += "-" + t.goos
	}
	if t.goarch != "" {
		suffix += "-" + t.goarch
	}
	return base + suffix
}

// substituteVersion replaces ${DETECTED_VERSION} in a flag string.
func substituteVersion(flag, detectedVersion string) string {
	return strings.ReplaceAll(flag, "${DETECTED_VERSION}", detectedVersion)
}

// Build executes the Go build (potentially cross-compiling) and streams output to out.
func (a *Adapter) Build(ctx context.Context, bctx compiler.BuildContext, out io.Writer) (compiler.BuildResult, error) {
	cfg := bctx.Project
	goCfg := cfg.Go

	projectDir := filepath.Join(bctx.WorkspaceRoot, cfg.Path)
	buildTargets := targets(goCfg)
	multi := len(buildTargets) > 1

	if bctx.DryRun {
		for _, t := range buildTargets {
			outPath := outputPath(goCfg.Output, t, multi)
			fmt.Fprintf(out, "[dry-run] would execute: go build for GOOS=%s GOARCH=%s output=%s in %s\n",
				t.goos, t.goarch, outPath, projectDir)
		}
		artifactPath := goCfg.Output
		if multi {
			artifactPath = filepath.Dir(goCfg.Output)
		}
		return compiler.BuildResult{
			ProjectName:  cfg.Name,
			Version:      bctx.DetectedVersion,
			ArtifactPath: artifactPath,
		}, nil
	}

	start := time.Now()
	for _, t := range buildTargets {
		if err := a.buildOne(ctx, bctx, projectDir, t, multi, out); err != nil {
			return compiler.BuildResult{}, err
		}
	}

	artifactPath := goCfg.Output
	if multi {
		artifactPath = filepath.Dir(goCfg.Output)
		if artifactPath == "." {
			artifactPath = projectDir
		}
	}

	return compiler.BuildResult{
		ProjectName:  cfg.Name,
		Duration:     time.Since(start),
		Version:      bctx.DetectedVersion,
		ArtifactPath: artifactPath,
	}, nil
}

// buildOne executes a single `go build` for the given target.
func (a *Adapter) buildOne(ctx context.Context, bctx compiler.BuildContext, projectDir string, t buildTarget, multi bool, out io.Writer) error {
	cfg := bctx.Project
	goCfg := cfg.Go

	args := []string{"build"}

	// Output path
	outPath := outputPath(goCfg.Output, t, multi)
	if outPath != "" {
		args = append(args, "-o", outPath)
	}

	// Trimpath
	if goCfg.TrimPath {
		args = append(args, "-trimpath")
	}

	// Build tags
	if len(goCfg.Tags) > 0 {
		args = append(args, "-tags", strings.Join(goCfg.Tags, ","))
	}

	// ldflags with version substitution
	if len(goCfg.LDFlags) > 0 {
		substituted := make([]string, len(goCfg.LDFlags))
		for i, f := range goCfg.LDFlags {
			substituted[i] = substituteVersion(f, bctx.DetectedVersion)
		}
		args = append(args, "-ldflags", strings.Join(substituted, " "))
	}

	// Main package
	args = append(args, goCfg.Main)

	// Build environment
	env := append(os.Environ())
	if t.goos != "" {
		env = append(env, "GOOS="+t.goos)
	}
	if t.goarch != "" {
		env = append(env, "GOARCH="+t.goarch)
	}
	// CGO: disabled by default unless explicitly enabled
	cgoEnabled := "0"
	if goCfg.CGO {
		cgoEnabled = "1"
	}
	env = append(env, "CGO_ENABLED="+cgoEnabled)

	if err := a.runner.Run(ctx, projectDir, out, env, "go", args...); err != nil {
		return fmt.Errorf("go build failed (GOOS=%s GOARCH=%s): %w", t.goos, t.goarch, err)
	}
	return nil
}

func init() {
	compiler.Register(New(compiler.NewOSCommandRunner()))
}
