package registry

import (
	"context"
	"strings"
	"testing"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/config"
)

// ---- Push tests ----

func TestPush_GeneratesDockerTagCommands(t *testing.T) {
	runner := &compiler.MockCommandRunner{}
	var out strings.Builder

	cfg := PushConfig{
		ImageName:   "myorg/api-server",
		RegistryURL: "registry.example.com",
		Tags:        []string{"1.2.3", "1.2.3-a1b2c3d"},
		SourceImage: "api-server:local",
	}

	err := Push(context.Background(), cfg, runner, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expect 4 calls: 2 tag + 2 push
	if len(runner.Calls) != 4 {
		t.Fatalf("expected 4 calls, got %d: %+v", len(runner.Calls), runner.Calls)
	}

	// First two calls should be docker tag
	for i, tag := range cfg.Tags {
		call := runner.Calls[i]
		if call.Name != "docker" {
			t.Errorf("call[%d]: expected 'docker', got %q", i, call.Name)
		}
		if len(call.Args) < 3 || call.Args[0] != "tag" {
			t.Errorf("call[%d]: expected 'tag' subcommand, got args: %v", i, call.Args)
		}
		if call.Args[1] != cfg.SourceImage {
			t.Errorf("call[%d]: expected source %q, got %q", i, cfg.SourceImage, call.Args[1])
		}
		expectedDest := "registry.example.com/myorg/api-server:" + tag
		if call.Args[2] != expectedDest {
			t.Errorf("call[%d]: expected dest %q, got %q", i, expectedDest, call.Args[2])
		}
	}

	// Next two calls should be docker push
	for i, tag := range cfg.Tags {
		call := runner.Calls[2+i]
		if call.Name != "docker" {
			t.Errorf("call[%d]: expected 'docker', got %q", 2+i, call.Name)
		}
		if len(call.Args) < 2 || call.Args[0] != "push" {
			t.Errorf("call[%d]: expected 'push' subcommand, got args: %v", 2+i, call.Args)
		}
		expectedDest := "registry.example.com/myorg/api-server:" + tag
		if call.Args[1] != expectedDest {
			t.Errorf("call[%d]: expected %q, got %q", 2+i, expectedDest, call.Args[1])
		}
	}
}

func TestPush_SingleTag(t *testing.T) {
	runner := &compiler.MockCommandRunner{}
	var out strings.Builder

	cfg := PushConfig{
		ImageName:   "org/svc",
		RegistryURL: "ghcr.io",
		Tags:        []string{"latest"},
		SourceImage: "svc:build",
	}

	err := Push(context.Background(), cfg, runner, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(runner.Calls) != 2 {
		t.Fatalf("expected 2 calls (1 tag + 1 push), got %d", len(runner.Calls))
	}

	tagCall := runner.Calls[0]
	if tagCall.Args[0] != "tag" || tagCall.Args[1] != "svc:build" || tagCall.Args[2] != "ghcr.io/org/svc:latest" {
		t.Errorf("unexpected tag call args: %v", tagCall.Args)
	}

	pushCall := runner.Calls[1]
	if pushCall.Args[0] != "push" || pushCall.Args[1] != "ghcr.io/org/svc:latest" {
		t.Errorf("unexpected push call args: %v", pushCall.Args)
	}
}

func TestPush_PropagatesTagError(t *testing.T) {
	runner := &compiler.MockCommandRunner{
		RunError: errDockerFailed,
	}
	var out strings.Builder

	cfg := PushConfig{
		ImageName:   "myorg/app",
		RegistryURL: "registry.io",
		Tags:        []string{"v1"},
		SourceImage: "app:local",
	}

	err := Push(context.Background(), cfg, runner, &out)
	if err == nil {
		t.Fatal("expected error but got nil")
	}
	if !strings.Contains(err.Error(), "docker tag failed") {
		t.Errorf("expected 'docker tag failed' in error, got: %v", err)
	}
}

// errDockerFailed is a sentinel error for tests.
var errDockerFailed = &mockError{msg: "exit status 1"}

type mockError struct{ msg string }

func (e *mockError) Error() string { return e.msg }

// ---- BuildImage tests ----

func TestBuildImage_BasicCommand(t *testing.T) {
	runner := &compiler.MockCommandRunner{}
	var out strings.Builder

	err := BuildImage(context.Background(), "myapp:latest", nil, "/project", nil, runner, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(runner.Calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(runner.Calls))
	}

	call := runner.Calls[0]
	if call.Name != "docker" {
		t.Errorf("expected 'docker', got %q", call.Name)
	}

	// Must contain: build, -f, Dockerfile, -t, myapp:latest, .
	assertArgsContain(t, call.Args, "build")
	assertArgsContain(t, call.Args, "-f")
	assertArgsContain(t, call.Args, "Dockerfile")
	assertArgsContain(t, call.Args, "-t")
	assertArgsContain(t, call.Args, "myapp:latest")
	// Last arg should be the build context "."
	if call.Args[len(call.Args)-1] != "." {
		t.Errorf("expected last arg to be '.', got %q", call.Args[len(call.Args)-1])
	}
}

func TestBuildImage_WithDockerConfig(t *testing.T) {
	runner := &compiler.MockCommandRunner{}
	var out strings.Builder

	dockerCfg := &config.DockerConfig{
		Dockerfile: "docker/Dockerfile.prod",
		Context:    ".",
		Target:     "production",
		NoCache:    true,
		Platforms:  []string{"linux/amd64", "linux/arm64"},
		BuildArgs:  map[string]string{"BASE_IMAGE": "alpine:3.18"},
	}

	err := BuildImage(context.Background(), "myapp:prod", dockerCfg, "/project", nil, runner, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := runner.Calls[0]

	assertArgsContain(t, call.Args, "-f")
	assertArgsContain(t, call.Args, "docker/Dockerfile.prod")
	assertArgsContain(t, call.Args, "--target")
	assertArgsContain(t, call.Args, "production")
	assertArgsContain(t, call.Args, "--no-cache")
	assertArgsContain(t, call.Args, "--platform")
	assertArgsContain(t, call.Args, "linux/amd64")
	assertArgsContain(t, call.Args, "linux/arm64")
	assertArgsContainPair(t, call.Args, "--build-arg", "BASE_IMAGE=alpine:3.18")
}

func TestBuildImage_BuildArgsArePassedAsFlags(t *testing.T) {
	runner := &compiler.MockCommandRunner{}
	var out strings.Builder

	buildArgs := map[string]string{
		"VERSION": "1.2.3",
		"ENV":     "production",
	}

	err := BuildImage(context.Background(), "app:v1", nil, "/project", buildArgs, runner, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := runner.Calls[0]

	// Each build arg should appear as --build-arg KEY=VALUE
	assertArgsContainPair(t, call.Args, "--build-arg", "VERSION=1.2.3")
	assertArgsContainPair(t, call.Args, "--build-arg", "ENV=production")
}

func TestBuildImage_PropagatesRunnerError(t *testing.T) {
	runner := &compiler.MockCommandRunner{
		RunError: errDockerFailed,
	}
	var out strings.Builder

	err := BuildImage(context.Background(), "app:v1", nil, "/project", nil, runner, &out)
	if err == nil {
		t.Fatal("expected error but got nil")
	}
	if !strings.Contains(err.Error(), "docker build failed") {
		t.Errorf("expected 'docker build failed' in error, got: %v", err)
	}
}

// ---- helpers ----

func assertArgsContain(t *testing.T, args []string, want string) {
	t.Helper()
	for _, a := range args {
		if a == want {
			return
		}
	}
	t.Errorf("expected args to contain %q, got: %v", want, args)
}

func assertArgsContainPair(t *testing.T, args []string, flag, value string) {
	t.Helper()
	for i, a := range args {
		if a == flag && i+1 < len(args) && args[i+1] == value {
			return
		}
	}
	t.Errorf("expected args to contain pair (%q, %q), got: %v", flag, value, args)
}
