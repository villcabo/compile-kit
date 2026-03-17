package node_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/compiler/node"
	"github.com/compile-kit/compile-kit/internal/config"
)

func makeNodeProject(name, path string, nodeCfg *config.NodeConfig) *config.ProjectConfig {
	return &config.ProjectConfig{
		Name: name,
		Type: "node",
		Path: path,
		Node: nodeCfg,
	}
}

// setupNodeProject creates a temp dir with optional lock file.
func setupNodeProject(t *testing.T, lockFile string) string {
	t.Helper()
	dir := t.TempDir()
	if lockFile != "" {
		if err := os.WriteFile(filepath.Join(dir, lockFile), []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestAdapter_Name(t *testing.T) {
	a := node.New(&compiler.MockCommandRunner{})
	if got := a.Name(); got != "node" {
		t.Errorf("expected Name()=node, got %q", got)
	}
}

// ---- Validate ----

func TestAdapter_Validate_NilConfig(t *testing.T) {
	a := node.New(&compiler.MockCommandRunner{})
	cfg := &config.ProjectConfig{Name: "app", Type: "node", Path: "."}
	if err := a.Validate(cfg); err == nil {
		t.Error("expected error when node config is nil")
	}
}

func TestAdapter_Validate_MissingScript(t *testing.T) {
	a := node.New(&compiler.MockCommandRunner{})
	cfg := makeNodeProject("app", ".", &config.NodeConfig{Script: ""})
	if err := a.Validate(cfg); err == nil {
		t.Error("expected error when node.script is empty")
	}
}

func TestAdapter_Validate_Valid(t *testing.T) {
	a := node.New(&compiler.MockCommandRunner{})
	cfg := makeNodeProject("app", ".", &config.NodeConfig{Script: "build"})
	if err := a.Validate(cfg); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

// ---- Package Manager Detection ----

func TestAdapter_Build_UsesNpmByDefault(t *testing.T) {
	dir := setupNodeProject(t, "") // no lock file

	mock := &compiler.MockCommandRunner{}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{Script: "build"})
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
	call := mock.Calls[len(mock.Calls)-1] // last call is the script run
	if call.Name != "npm" {
		t.Errorf("expected npm when no lock file, got %q", call.Name)
	}
}

func TestAdapter_Build_UsesPnpmWhenLockExists(t *testing.T) {
	dir := setupNodeProject(t, "pnpm-lock.yaml")

	mock := &compiler.MockCommandRunner{}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{Script: "build"})
	bctx := compiler.BuildContext{
		Project:       cfg,
		WorkspaceRoot: dir,
	}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[len(mock.Calls)-1]
	if call.Name != "pnpm" {
		t.Errorf("expected pnpm when pnpm-lock.yaml exists, got %q", call.Name)
	}
}

func TestAdapter_Build_UsesYarnWhenLockExists(t *testing.T) {
	dir := setupNodeProject(t, "yarn.lock")

	mock := &compiler.MockCommandRunner{}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{Script: "build"})
	bctx := compiler.BuildContext{
		Project:       cfg,
		WorkspaceRoot: dir,
	}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[len(mock.Calls)-1]
	if call.Name != "yarn" {
		t.Errorf("expected yarn when yarn.lock exists, got %q", call.Name)
	}
}

func TestAdapter_Build_ExplicitPackageManagerOverridesAutoDetect(t *testing.T) {
	// pnpm-lock.yaml exists but explicit config says npm → npm wins
	dir := setupNodeProject(t, "pnpm-lock.yaml")

	mock := &compiler.MockCommandRunner{}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{
		Script:         "build",
		PackageManager: "npm",
	})
	bctx := compiler.BuildContext{
		Project:       cfg,
		WorkspaceRoot: dir,
	}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[len(mock.Calls)-1]
	if call.Name != "npm" {
		t.Errorf("expected npm (explicit override), got %q", call.Name)
	}
}

// ---- Script execution ----

func TestAdapter_Build_ScriptPassedAsRunArg(t *testing.T) {
	dir := setupNodeProject(t, "")

	mock := &compiler.MockCommandRunner{}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{Script: "compile"})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: dir}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[len(mock.Calls)-1]
	if !containsArg(call.Args, "run") || !containsArg(call.Args, "compile") {
		t.Errorf("expected args=[run compile], got %v", call.Args)
	}
}

// ---- Install first ----

func TestAdapter_Build_InstallFirst(t *testing.T) {
	dir := setupNodeProject(t, "")

	mock := &compiler.MockCommandRunner{}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{
		Script:       "build",
		InstallFirst: true,
	})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: dir}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have 2 calls: install + run script
	if len(mock.Calls) != 2 {
		t.Fatalf("expected 2 calls (install + run), got %d", len(mock.Calls))
	}

	installCall := mock.Calls[0]
	if !containsArg(installCall.Args, "install") {
		t.Errorf("expected first call to be install, got args %v", installCall.Args)
	}

	runCall := mock.Calls[1]
	if !containsArg(runCall.Args, "run") {
		t.Errorf("expected second call to be run, got args %v", runCall.Args)
	}
}

func TestAdapter_Build_NoInstallFirst(t *testing.T) {
	dir := setupNodeProject(t, "")

	mock := &compiler.MockCommandRunner{}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{
		Script:       "build",
		InstallFirst: false,
	})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: dir}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have exactly 1 call: just run script
	if len(mock.Calls) != 1 {
		t.Fatalf("expected 1 call (only run), got %d", len(mock.Calls))
	}
}

// ---- Env vars ----

func TestAdapter_Build_EnvVarsSet(t *testing.T) {
	dir := setupNodeProject(t, "")

	mock := &compiler.MockCommandRunner{}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{
		Script: "build",
		Env:    map[string]string{"NODE_ENV": "production", "APP_VERSION": "1.0.0"},
	})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: dir}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[len(mock.Calls)-1]
	if !containsEnv(call.Env, "NODE_ENV=production") {
		t.Errorf("expected NODE_ENV=production in env, got %v", call.Env)
	}
	if !containsEnv(call.Env, "APP_VERSION=1.0.0") {
		t.Errorf("expected APP_VERSION=1.0.0 in env, got %v", call.Env)
	}
}

// ---- Dry-run ----

func TestAdapter_Build_DryRun(t *testing.T) {
	dir := setupNodeProject(t, "")

	mock := &compiler.MockCommandRunner{}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{Script: "build"})
	bctx := compiler.BuildContext{
		Project:         cfg,
		WorkspaceRoot:   dir,
		DryRun:          true,
		DetectedVersion: "5.0.0",
	}

	var out bytes.Buffer
	result, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.Calls) != 0 {
		t.Errorf("expected 0 calls in dry-run, got %d", len(mock.Calls))
	}
	if result.Version != "5.0.0" {
		t.Errorf("expected version 5.0.0, got %q", result.Version)
	}
	if out.Len() == 0 {
		t.Error("expected dry-run output message, got empty")
	}
}

func TestAdapter_Build_DryRun_WithInstallFirst(t *testing.T) {
	dir := setupNodeProject(t, "")

	mock := &compiler.MockCommandRunner{}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{
		Script:       "build",
		InstallFirst: true,
	})
	bctx := compiler.BuildContext{
		Project:       cfg,
		WorkspaceRoot: dir,
		DryRun:        true,
	}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// No actual calls in dry-run
	if len(mock.Calls) != 0 {
		t.Errorf("expected 0 calls in dry-run, got %d", len(mock.Calls))
	}
	// Output should mention both install and run
	outStr := out.String()
	if outStr == "" {
		t.Error("expected dry-run output, got empty")
	}
}

// ---- Error handling ----

func TestAdapter_Build_InstallError(t *testing.T) {
	dir := setupNodeProject(t, "")

	want := errors.New("npm install failed")
	mock := &compiler.MockCommandRunner{RunError: want}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{
		Script:       "build",
		InstallFirst: true,
	})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: dir}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, want) {
		t.Errorf("expected wrapped install error, got %v", err)
	}
}

func TestAdapter_Build_ScriptError(t *testing.T) {
	dir := setupNodeProject(t, "")

	want := errors.New("script exited with code 1")
	mock := &compiler.MockCommandRunner{RunError: want}
	a := node.New(mock)

	cfg := makeNodeProject("app", ".", &config.NodeConfig{
		Script:       "build",
		InstallFirst: false,
	})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: dir}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, want) {
		t.Errorf("expected wrapped script error, got %v", err)
	}
}

// ---- helpers ----

func containsArg(args []string, arg string) bool {
	for _, a := range args {
		if a == arg {
			return true
		}
	}
	return false
}

func containsEnv(env []string, kv string) bool {
	for _, e := range env {
		if e == kv {
			return true
		}
	}
	return false
}
