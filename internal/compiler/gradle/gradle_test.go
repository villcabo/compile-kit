package gradle_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/compiler/gradle"
	"github.com/compile-kit/compile-kit/internal/config"
)

func makeProjectConfig(name, path string, gradleCfg *config.GradleConfig) *config.ProjectConfig {
	return &config.ProjectConfig{
		Name:   name,
		Type:   "gradle",
		Path:   path,
		Gradle: gradleCfg,
	}
}

func TestAdapter_Name(t *testing.T) {
	a := gradle.New(&compiler.MockCommandRunner{})
	if got := a.Name(); got != "gradle" {
		t.Errorf("expected Name()=gradle, got %q", got)
	}
}

// ---- Validate ----

func TestAdapter_Validate_NilConfig(t *testing.T) {
	a := gradle.New(&compiler.MockCommandRunner{})
	cfg := &config.ProjectConfig{Name: "app", Type: "gradle", Path: "."}
	if err := a.Validate(cfg); err == nil {
		t.Error("expected error when gradle config is nil")
	}
}

func TestAdapter_Validate_MissingTask(t *testing.T) {
	a := gradle.New(&compiler.MockCommandRunner{})
	cfg := makeProjectConfig("app", ".", &config.GradleConfig{Task: ""})
	if err := a.Validate(cfg); err == nil {
		t.Error("expected error when gradle.task is empty")
	}
}

func TestAdapter_Validate_Valid(t *testing.T) {
	a := gradle.New(&compiler.MockCommandRunner{})
	cfg := makeProjectConfig("app", ".", &config.GradleConfig{Task: "assemble"})
	if err := a.Validate(cfg); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

// ---- Build ----

func TestAdapter_Build_BasicTask(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gradle.New(mock)

	cfg := makeProjectConfig("app", "myapp", &config.GradleConfig{
		Task:    "assemble",
		Wrapper: false,
		Daemon:  true,
	})

	bctx := compiler.BuildContext{
		Project:         cfg,
		WorkspaceRoot:   "/workspace",
		DetectedVersion: "1.0.0",
	}

	var out bytes.Buffer
	result, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ProjectName != "app" {
		t.Errorf("expected ProjectName=app, got %q", result.ProjectName)
	}
	if result.Version != "1.0.0" {
		t.Errorf("expected Version=1.0.0, got %q", result.Version)
	}

	if len(mock.Calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(mock.Calls))
	}
	call := mock.Calls[0]
	if call.Name != "gradle" {
		t.Errorf("expected executable=gradle, got %q", call.Name)
	}
	if call.Dir != "/workspace/myapp" {
		t.Errorf("expected dir=/workspace/myapp, got %q", call.Dir)
	}
	// Daemon is true, so no --no-daemon (unless CI env is set)
}

func TestAdapter_Build_NoDaemon_WhenDaemonFalse(t *testing.T) {
	// Unset CI to isolate daemon flag logic
	os.Unsetenv("CI")

	mock := &compiler.MockCommandRunner{}
	a := gradle.New(mock)

	cfg := makeProjectConfig("app", ".", &config.GradleConfig{
		Task:    "build",
		Wrapper: false,
		Daemon:  false,
	})

	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}
	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsArg(call.Args, "--no-daemon") {
		t.Errorf("expected --no-daemon in args, got %v", call.Args)
	}
}

func TestAdapter_Build_NoDaemon_WhenCI(t *testing.T) {
	os.Setenv("CI", "true")
	defer os.Unsetenv("CI")

	mock := &compiler.MockCommandRunner{}
	a := gradle.New(mock)

	cfg := makeProjectConfig("app", ".", &config.GradleConfig{
		Task:    "build",
		Wrapper: false,
		Daemon:  true, // even though daemon=true, CI forces --no-daemon
	})

	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}
	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsArg(call.Args, "--no-daemon") {
		t.Errorf("expected --no-daemon in args when CI=true, got %v", call.Args)
	}
}

func TestAdapter_Build_FlavorProperty(t *testing.T) {
	os.Unsetenv("CI")

	mock := &compiler.MockCommandRunner{}
	a := gradle.New(mock)

	cfg := makeProjectConfig("app", ".", &config.GradleConfig{
		Task:    "assemble",
		Wrapper: false,
		Daemon:  true,
		Flavor:  "prod",
	})

	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}
	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsArg(call.Args, "-Pflavor=prod") {
		t.Errorf("expected -Pflavor=prod in args, got %v", call.Args)
	}
}

func TestAdapter_Build_ExtraProperties(t *testing.T) {
	os.Unsetenv("CI")

	mock := &compiler.MockCommandRunner{}
	a := gradle.New(mock)

	cfg := makeProjectConfig("app", ".", &config.GradleConfig{
		Task:       "build",
		Wrapper:    false,
		Daemon:     true,
		Properties: map[string]string{"env": "staging"},
	})

	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}
	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsArg(call.Args, "-Penv=staging") {
		t.Errorf("expected -Penv=staging in args, got %v", call.Args)
	}
}

func TestAdapter_Build_WrapperDetection(t *testing.T) {
	os.Unsetenv("CI")

	// Create a temp dir with a gradlew file
	tmpDir := t.TempDir()
	projectSubdir := filepath.Join(tmpDir, "app")
	if err := os.MkdirAll(projectSubdir, 0o755); err != nil {
		t.Fatal(err)
	}
	wrapperPath := filepath.Join(projectSubdir, "gradlew")
	if err := os.WriteFile(wrapperPath, []byte("#!/bin/sh"), 0o755); err != nil {
		t.Fatal(err)
	}

	mock := &compiler.MockCommandRunner{}
	a := gradle.New(mock)

	cfg := makeProjectConfig("app", "app", &config.GradleConfig{
		Task:    "build",
		Wrapper: true,
		Daemon:  true,
	})

	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: tmpDir}
	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if call.Name != "./gradlew" {
		t.Errorf("expected executable=./gradlew when wrapper exists, got %q", call.Name)
	}
}

func TestAdapter_Build_WrapperMissing_FallsBackToGradle(t *testing.T) {
	os.Unsetenv("CI")

	mock := &compiler.MockCommandRunner{}
	a := gradle.New(mock)

	// Wrapper=true but no gradlew file exists → fallback to gradle
	cfg := makeProjectConfig("app", "nonexistent-subdir", &config.GradleConfig{
		Task:    "build",
		Wrapper: true,
		Daemon:  true,
	})

	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/workspace"}
	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if call.Name != "gradle" {
		t.Errorf("expected fallback to gradle when wrapper file missing, got %q", call.Name)
	}
}

func TestAdapter_Build_DryRun(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gradle.New(mock)

	cfg := makeProjectConfig("app", ".", &config.GradleConfig{Task: "build"})
	bctx := compiler.BuildContext{
		Project:         cfg,
		WorkspaceRoot:   "/ws",
		DryRun:          true,
		DetectedVersion: "2.0.0",
	}

	var out bytes.Buffer
	result, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// No actual command should be run
	if len(mock.Calls) != 0 {
		t.Errorf("expected 0 calls in dry-run mode, got %d", len(mock.Calls))
	}
	if result.Version != "2.0.0" {
		t.Errorf("expected version 2.0.0, got %q", result.Version)
	}
	if out.Len() == 0 {
		t.Error("expected dry-run output message, got empty")
	}
}

func TestAdapter_Build_RunnerError(t *testing.T) {
	want := errors.New("gradle exited with code 1")
	mock := &compiler.MockCommandRunner{RunError: want}
	a := gradle.New(mock)

	cfg := makeProjectConfig("app", ".", &config.GradleConfig{Task: "build"})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, want) {
		t.Errorf("expected wrapped error containing %v, got %v", want, err)
	}
}

// containsArg checks if a specific argument appears in the args slice.
func containsArg(args []string, arg string) bool {
	for _, a := range args {
		if a == arg {
			return true
		}
	}
	return false
}
