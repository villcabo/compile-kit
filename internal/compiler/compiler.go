package compiler

import (
	"context"
	"io"
	"time"

	"github.com/compile-kit/compile-kit/internal/config"
)

// Compiler is the adapter interface every build tool must implement.
type Compiler interface {
	// Name returns the compiler identifier (e.g. "gradle", "angular", "go", "node")
	Name() string
	// Validate checks that the project config is valid for this compiler
	Validate(cfg *config.ProjectConfig) error
	// DetectVersion reads the project files to determine its version
	DetectVersion(projectPath string) (string, error)
	// Build executes the compilation, streaming output to out
	Build(ctx context.Context, bctx BuildContext, out io.Writer) (BuildResult, error)
}

// BuildContext carries everything needed for a single project build.
type BuildContext struct {
	Project         *config.ProjectConfig
	WorkspaceRoot   string
	Environment     string // --env value
	DetectedVersion string
	ShortCommit     string
	GitTag          string
	GitBranch       string
	DryRun          bool
}

// BuildResult is returned after a successful build.
type BuildResult struct {
	ProjectName  string
	ArtifactPath string
	ArtifactSize int64
	Duration     time.Duration
	Version      string
	Tags         []string // docker tags to push
}
