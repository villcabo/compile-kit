package executor

import (
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"runtime"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/config"
	"github.com/compile-kit/compile-kit/internal/gitinfo"
	"github.com/compile-kit/compile-kit/internal/output"
	"github.com/compile-kit/compile-kit/internal/registry"
	"github.com/compile-kit/compile-kit/internal/version"
)

// RunOptions controls execution behaviour for a Run call.
type RunOptions struct {
	Config          *config.WorkspaceConfig
	Environment     string // --env flag value (selects registry config)
	DryRun          bool
	ContinueOnError bool
	MaxConcurrency  int
	Out             io.Writer // plain text output stream (CI mode); if nil, ioutil.Discard

	// TUI callbacks — nil means plain-text mode.
	OnProjectStart func(name string)
	OnProjectStep  func(name, step string)
	OnProjectDone  func(result output.ProjectResult)
	OnProjectError func(result output.ProjectResult)
}

// Run executes all projects in the config according to topological order.
// Projects within the same dependency level run concurrently, bounded by MaxConcurrency.
func Run(ctx context.Context, opts RunOptions) ([]output.ProjectResult, error) {
	if opts.Out == nil {
		opts.Out = ioutil.Discard
	}
	if opts.MaxConcurrency <= 0 {
		opts.MaxConcurrency = runtime.NumCPU()
	}

	// 1. Topological sort
	levels, err := TopoSort(opts.Config.Projects)
	if err != nil {
		return nil, fmt.Errorf("dependency resolution: %w", err)
	}

	// 2. Resolve git info once for all projects
	shortCommit, _ := gitinfo.GetShortCommit()
	gitTag, _ := gitinfo.GetTag()
	gitBranch, _ := gitinfo.GetBranch()

	// Build project lookup map for O(1) access
	projectByName := make(map[string]config.ProjectConfig, len(opts.Config.Projects))
	for _, p := range opts.Config.Projects {
		projectByName[p.Name] = p
	}

	var allResults []output.ProjectResult
	var resultsMu sync.Mutex

	// 3. Execute level by level — within each level, run projects in parallel
	for _, level := range levels {
		if len(level) == 0 {
			continue
		}

		levelResults, levelErr := runLevel(ctx, level, projectByName, opts, shortCommit, gitTag, gitBranch)

		resultsMu.Lock()
		allResults = append(allResults, levelResults...)
		resultsMu.Unlock()

		if levelErr != nil && !opts.ContinueOnError {
			return allResults, levelErr
		}
	}

	return allResults, nil
}

// runLevel executes all named projects in parallel, bounded by MaxConcurrency semaphore.
// Returns combined results and the first error encountered (if any).
func runLevel(
	ctx context.Context,
	names []string,
	projectByName map[string]config.ProjectConfig,
	opts RunOptions,
	shortCommit, gitTag, gitBranch string,
) ([]output.ProjectResult, error) {
	g, gctx := errgroup.WithContext(ctx)
	sem := semaphore.NewWeighted(int64(opts.MaxConcurrency))

	var mu sync.Mutex
	results := make([]output.ProjectResult, 0, len(names))

	for _, name := range names {
		name := name // capture loop var
		proj := projectByName[name]

		g.Go(func() error {
			if err := sem.Acquire(gctx, 1); err != nil {
				// Context cancelled — return without recording a result
				return err
			}
			defer sem.Release(1)

			result := runProject(gctx, proj, opts, shortCommit, gitTag, gitBranch)

			mu.Lock()
			results = append(results, result)
			mu.Unlock()

			if result.Status == output.StatusFailed && !opts.ContinueOnError {
				return fmt.Errorf("project %q failed: %s", result.Name, result.Error)
			}
			return nil
		})
	}

	err := g.Wait()
	return results, err
}

// runProject executes the full pipeline for a single project:
//  1. Resolve version (override or detect)
//  2. Resolve compiler adapter from registry
//  3. Validate project config with adapter
//  4. Run pre-hooks
//  5. Build (via adapter.Build)
//  6. If docker config present AND registry configured for env: auth + build image + push
//  7. Run post-hooks
//  8. On any error: run onError hooks, return failed result
func runProject(
	ctx context.Context,
	proj config.ProjectConfig,
	opts RunOptions,
	shortCommit, gitTag, gitBranch string,
) output.ProjectResult {
	start := time.Now()

	result := output.ProjectResult{
		Name:   proj.Name,
		Status: output.StatusRunning,
	}

	notifyStep := func(step string) {
		if opts.OnProjectStep != nil {
			opts.OnProjectStep(proj.Name, step)
		}
	}

	failResult := func(err error) output.ProjectResult {
		result.Status = output.StatusFailed
		result.Duration = time.Since(start)
		result.Error = err.Error()

		// Run onError hooks — best effort (ignore hook errors)
		hookVars := buildHookVars(proj.Name, proj.Path, result)
		_ = RunHooks(ctx, proj.Hooks.OnError, proj.Path, hookVars, opts.Out)

		if opts.OnProjectError != nil {
			opts.OnProjectError(result)
		}
		return result
	}

	if opts.OnProjectStart != nil {
		opts.OnProjectStart(proj.Name)
	}

	// Short-circuit: dry-run mode — skip actual execution
	if opts.DryRun {
		fmt.Fprintf(opts.Out, "[dry-run] would build project %q (type: %s)\n", proj.Name, proj.Type)
		result.Status = output.StatusSuccess
		result.Duration = time.Since(start)
		if opts.OnProjectDone != nil {
			opts.OnProjectDone(result)
		}
		return result
	}

	// Step 1: Resolve version
	notifyStep("version")
	detectedVersion := proj.VersionOverride
	if detectedVersion == "" {
		v, err := version.Detect(proj.Type, proj.Path)
		if err != nil {
			return failResult(fmt.Errorf("version detection: %w", err))
		}
		detectedVersion = v
	}

	// Step 2: Resolve compiler adapter
	notifyStep("init")
	adapter, ok := compiler.Get(proj.Type)
	if !ok {
		return failResult(fmt.Errorf("no compiler registered for type %q", proj.Type))
	}

	// Step 3: Validate project config
	if err := adapter.Validate(&proj); err != nil {
		return failResult(fmt.Errorf("validation: %w", err))
	}

	// Step 4: Run pre-hooks
	notifyStep("pre-hooks")
	hookVars := buildHookVars(proj.Name, proj.Path, result)
	if err := RunHooks(ctx, proj.Hooks.Pre, proj.Path, hookVars, opts.Out); err != nil {
		return failResult(fmt.Errorf("pre-hooks: %w", err))
	}

	// Step 5: Build
	notifyStep("build")
	bctx := compiler.BuildContext{
		Project:         &proj,
		WorkspaceRoot:   "", // populated from config root if available
		Environment:     opts.Environment,
		DetectedVersion: detectedVersion,
		ShortCommit:     shortCommit,
		GitTag:          gitTag,
		GitBranch:       gitBranch,
		DryRun:          opts.DryRun,
	}

	buildResult, err := adapter.Build(ctx, bctx, opts.Out)
	if err != nil {
		return failResult(fmt.Errorf("build: %w", err))
	}

	result.ArtifactPath = buildResult.ArtifactPath
	result.ArtifactSize = buildResult.ArtifactSize

	// Step 6: Docker push (if registry configured for this environment)
	if proj.Docker != nil && opts.Environment != "" {
		registryCfg, hasRegistry := opts.Config.Registries[opts.Environment]
		if hasRegistry {
			notifyStep("auth")
			if err := registry.EnsureAuthenticated(ctx, registryCfg.URL, registryCfg.Credentials, compiler.NewOSCommandRunner(), opts.Out); err != nil {
				return failResult(fmt.Errorf("docker auth: %w", err))
			}

			// Build the docker image only if the compiler doesn't already produce one (non-jib)
			isJib := proj.Gradle != nil && proj.Gradle.BuildTool == "jib"
			if !isJib {
				notifyStep("docker-build")
				imageName := proj.Docker.Image
				if imageName == "" {
					imageName = proj.Name
				}
				if err := registry.BuildImage(ctx, imageName, proj.Docker, proj.Path, nil, compiler.NewOSCommandRunner(), opts.Out); err != nil {
					return failResult(fmt.Errorf("docker build: %w", err))
				}
			}

			// Compute tags and push
			notifyStep("push")
			tags := version.GenerateTags(
				opts.Environment,
				registryCfg.Tag,
				detectedVersion,
				shortCommit,
			)

			imageName := proj.Docker.Image
			if imageName == "" {
				imageName = proj.Name
			}

			pushCfg := registry.PushConfig{
				ImageName:   imageName,
				RegistryURL: registryCfg.URL,
				Tags:        tags,
				SourceImage: imageName,
			}

			if err := registry.Push(ctx, pushCfg, compiler.NewOSCommandRunner(), opts.Out); err != nil {
				return failResult(fmt.Errorf("docker push: %w", err))
			}

			result.TagsPushed = tags
		}
	}

	// Step 7: Run post-hooks
	notifyStep("post-hooks")
	result.Duration = time.Since(start)
	hookVars = buildHookVars(proj.Name, proj.Path, result)
	if err := RunHooks(ctx, proj.Hooks.Post, proj.Path, hookVars, opts.Out); err != nil {
		return failResult(fmt.Errorf("post-hooks: %w", err))
	}

	result.Status = output.StatusSuccess
	result.Duration = time.Since(start)

	if opts.OnProjectDone != nil {
		opts.OnProjectDone(result)
	}

	return result
}

// buildHookVars assembles the environment variables injected into hook commands.
func buildHookVars(name, path string, result output.ProjectResult) map[string]string {
	return map[string]string{
		"PROJECT_NAME":   name,
		"PROJECT_PATH":   path,
		"BUILD_OUTPUT":   result.ArtifactPath,
		"BUILD_DURATION": result.Duration.String(),
	}
}
