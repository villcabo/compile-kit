package registry

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/config"
)

// PushConfig holds everything needed for a push operation.
type PushConfig struct {
	ImageName   string   // e.g. "myorg/api-server"
	RegistryURL string   // e.g. "registry.example.com"
	Tags        []string // pre-computed tags from GenerateTags()
	SourceImage string   // local image name to tag from
}

// Push tags and pushes a local Docker image to the configured registry.
// Steps:
//  1. For each tag: `docker tag {sourceImage} {registryURL}/{imageName}:{tag}`
//  2. For each tag: `docker push {registryURL}/{imageName}:{tag}`
func Push(ctx context.Context, cfg PushConfig, runner compiler.CommandRunner, out io.Writer) error {
	for _, tag := range cfg.Tags {
		dest := fmt.Sprintf("%s/%s:%s", cfg.RegistryURL, cfg.ImageName, tag)

		fmt.Fprintf(out, "[push] tagging %s → %s\n", cfg.SourceImage, dest)
		if err := runner.Run(ctx, "", out, nil, "docker", "tag", cfg.SourceImage, dest); err != nil {
			return fmt.Errorf("docker tag failed for %s: %w", dest, err)
		}
	}

	for _, tag := range cfg.Tags {
		dest := fmt.Sprintf("%s/%s:%s", cfg.RegistryURL, cfg.ImageName, tag)

		fmt.Fprintf(out, "[push] pushing %s\n", dest)
		if err := runner.Run(ctx, "", out, nil, "docker", "push", dest); err != nil {
			return fmt.Errorf("docker push failed for %s: %w", dest, err)
		}
	}

	return nil
}

// BuildImage builds a Docker image locally using docker build.
func BuildImage(ctx context.Context, imageName string, dockerCfg *config.DockerConfig, projectPath string, buildArgs map[string]string, runner compiler.CommandRunner, out io.Writer) error {
	args := []string{"build"}

	// Dockerfile path
	dockerfile := "Dockerfile"
	if dockerCfg != nil && dockerCfg.Dockerfile != "" {
		dockerfile = dockerCfg.Dockerfile
	}
	args = append(args, "-f", dockerfile)

	// Build context directory
	buildCtx := "."
	if dockerCfg != nil && dockerCfg.Context != "" {
		buildCtx = dockerCfg.Context
	}

	// Target stage
	if dockerCfg != nil && dockerCfg.Target != "" {
		args = append(args, "--target", dockerCfg.Target)
	}

	// No-cache flag
	if dockerCfg != nil && dockerCfg.NoCache {
		args = append(args, "--no-cache")
	}

	// Platforms
	if dockerCfg != nil && len(dockerCfg.Platforms) > 0 {
		for _, platform := range dockerCfg.Platforms {
			args = append(args, "--platform", platform)
		}
	}

	// Primary image name tag
	if imageName != "" {
		args = append(args, "-t", imageName)
	}

	// Build args from docker config
	if dockerCfg != nil {
		for k, v := range dockerCfg.BuildArgs {
			args = append(args, "--build-arg", fmt.Sprintf("%s=%s", k, v))
		}
	}

	// Additional build args passed directly (override or supplement)
	for k, v := range buildArgs {
		args = append(args, "--build-arg", fmt.Sprintf("%s=%s", k, v))
	}

	// Build context goes last
	args = append(args, buildCtx)

	dir := projectPath
	if !filepath.IsAbs(dir) {
		dir = projectPath
	}

	fmt.Fprintf(out, "[build] docker %v\n", args)
	if err := runner.Run(ctx, dir, out, nil, "docker", args...); err != nil {
		return fmt.Errorf("docker build failed: %w", err)
	}
	return nil
}
