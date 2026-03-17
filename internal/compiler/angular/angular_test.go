package angular_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/compiler/angular"
	"github.com/compile-kit/compile-kit/internal/config"
)

// makeAngularProject creates a ProjectConfig for angular tests.
func makeAngularProject(name, path string, angularCfg *config.AngularConfig) *config.ProjectConfig {
	return &config.ProjectConfig{
		Name:    name,
		Type:    "angular",
		Path:    path,
		Angular: angularCfg,
	}
}

// setupAngularProject creates a temp dir with angular.json and optional lock files.
func setupAngularProject(t *testing.T, lockFile string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "angular.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if lockFile != "" {
		if err := os.WriteFile(filepath.Join(dir, lockFile), []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestAdapter_Name(t *testing.T) {
	a := angular.New(&compiler.MockCommandRunner{})
	if got := a.Name(); got != "angular" {
		t.Errorf("expected Name()=angular, got %q", got)
	}
}

// ---- Validate ----

func TestAdapter_Validate_NilConfig(t *testing.T) {
	a := angular.New(&compiler.MockCommandRunner{})
	cfg := &config.ProjectConfig{Name: "app", Type: "angular", Path: "."}
	if err := a.Validate(cfg); err == nil {
		t.Error("expected error when angular config is nil")
	}
}

func TestAdapter_Validate_NoAngularJSON(t *testing.T) {
	a := angular.New(&compiler.MockCommandRunner{})
	cfg := makeAngularProject("app", "/nonexistent/path", &config.AngularConfig{})
	if err := a.Validate(cfg); err == nil {
		t.Error("expected error when angular.json is missing")
	}
}

func TestAdapter_Validate_Valid(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "angular.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a := angular.New(&compiler.MockCommandRunner{})
	cfg := makeAngularProject("app", dir, &config.AngularConfig{})
	if err := a.Validate(cfg); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

// ---- Package Manager Detection ----

func TestAdapter_Build_UsesNpmByDefault(t *testing.T) {
	dir := setupAngularProject(t, "") // no lock file → npm

	mock := &compiler.MockCommandRunner{}
	a := angular.New(mock)

	cfg := makeAngularProject("ng-app", ".", &config.AngularConfig{Configuration: "production"})
	bctx := compiler.BuildContext{
		Project:       cfg,
		WorkspaceRoot: dir,
	}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.Calls) == 0 {
		t.Fatal("expected at least one call")
	}
	call := mock.Calls[0]
	if call.Name != "npx" {
		t.Errorf("expected npx when no lock file, got %q", call.Name)
	}
}

func TestAdapter_Build_UsesPnpmWhenLockExists(t *testing.T) {
	dir := setupAngularProject(t, "pnpm-lock.yaml")

	mock := &compiler.MockCommandRunner{}
	a := angular.New(mock)

	cfg := makeAngularProject("ng-app", ".", &config.AngularConfig{Configuration: "production"})
	bctx := compiler.BuildContext{
		Project:       cfg,
		WorkspaceRoot: dir,
	}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if call.Name != "pnpm" {
		t.Errorf("expected pnpm when pnpm-lock.yaml exists, got %q", call.Name)
	}
	if !containsArg(call.Args, "exec") {
		t.Errorf("expected 'exec' in pnpm args, got %v", call.Args)
	}
}

func TestAdapter_Build_UsesYarnWhenLockExists(t *testing.T) {
	dir := setupAngularProject(t, "yarn.lock")

	mock := &compiler.MockCommandRunner{}
	a := angular.New(mock)

	cfg := makeAngularProject("ng-app", ".", &config.AngularConfig{Configuration: "staging"})
	bctx := compiler.BuildContext{
		Project:       cfg,
		WorkspaceRoot: dir,
	}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if call.Name != "yarn" {
		t.Errorf("expected yarn when yarn.lock exists, got %q", call.Name)
	}
}

func TestAdapter_Build_PassesConfiguration(t *testing.T) {
	dir := setupAngularProject(t, "")

	mock := &compiler.MockCommandRunner{}
	a := angular.New(mock)

	cfg := makeAngularProject("ng-app", ".", &config.AngularConfig{Configuration: "production"})
	bctx := compiler.BuildContext{
		Project:       cfg,
		WorkspaceRoot: dir,
	}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsArg(call.Args, "--configuration") || !containsArg(call.Args, "production") {
		t.Errorf("expected --configuration production in args, got %v", call.Args)
	}
}

func TestAdapter_Build_OutputPathFlag(t *testing.T) {
	dir := setupAngularProject(t, "")

	mock := &compiler.MockCommandRunner{}
	a := angular.New(mock)

	cfg := makeAngularProject("ng-app", ".", &config.AngularConfig{
		Configuration: "production",
		OutputPath:    "dist/my-app",
	})
	bctx := compiler.BuildContext{
		Project:       cfg,
		WorkspaceRoot: dir,
	}

	var out bytes.Buffer
	result, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsArg(call.Args, "--output-path") || !containsArg(call.Args, "dist/my-app") {
		t.Errorf("expected --output-path dist/my-app in args, got %v", call.Args)
	}
	if result.ArtifactPath != "dist/my-app" {
		t.Errorf("expected ArtifactPath=dist/my-app, got %q", result.ArtifactPath)
	}
}

func TestAdapter_Build_DryRun(t *testing.T) {
	dir := setupAngularProject(t, "")

	mock := &compiler.MockCommandRunner{}
	a := angular.New(mock)

	cfg := makeAngularProject("ng-app", ".", &config.AngularConfig{Configuration: "production"})
	bctx := compiler.BuildContext{
		Project:         cfg,
		WorkspaceRoot:   dir,
		DryRun:          true,
		DetectedVersion: "1.5.0",
	}

	var out bytes.Buffer
	result, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.Calls) != 0 {
		t.Errorf("expected 0 calls in dry-run mode, got %d", len(mock.Calls))
	}
	if result.Version != "1.5.0" {
		t.Errorf("expected version 1.5.0, got %q", result.Version)
	}
	if out.Len() == 0 {
		t.Error("expected dry-run output message, got empty")
	}
}

func TestAdapter_Build_RunnerError(t *testing.T) {
	dir := setupAngularProject(t, "")
	want := errors.New("ng build failed")
	mock := &compiler.MockCommandRunner{RunError: want}
	a := angular.New(mock)

	cfg := makeAngularProject("ng-app", ".", &config.AngularConfig{Configuration: "production"})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: dir}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, want) {
		t.Errorf("expected wrapped error, got %v", err)
	}
}

func containsArg(args []string, arg string) bool {
	for _, a := range args {
		if a == arg {
			return true
		}
	}
	return false
}
