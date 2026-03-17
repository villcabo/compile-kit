package gocompiler_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/compiler/gocompiler"
	"github.com/compile-kit/compile-kit/internal/config"
)

func makeGoProject(name, path string, goCfg *config.GoConfig) *config.ProjectConfig {
	return &config.ProjectConfig{
		Name: name,
		Type: "go",
		Path: path,
		Go:   goCfg,
	}
}

func TestAdapter_Name(t *testing.T) {
	a := gocompiler.New(&compiler.MockCommandRunner{})
	if got := a.Name(); got != "go" {
		t.Errorf("expected Name()=go, got %q", got)
	}
}

// ---- Validate ----

func TestAdapter_Validate_NilConfig(t *testing.T) {
	a := gocompiler.New(&compiler.MockCommandRunner{})
	cfg := &config.ProjectConfig{Name: "app", Type: "go", Path: "."}
	if err := a.Validate(cfg); err == nil {
		t.Error("expected error when go config is nil")
	}
}

func TestAdapter_Validate_MissingMain(t *testing.T) {
	a := gocompiler.New(&compiler.MockCommandRunner{})
	cfg := makeGoProject("app", ".", &config.GoConfig{Main: ""})
	if err := a.Validate(cfg); err == nil {
		t.Error("expected error when go.main is empty")
	}
}

func TestAdapter_Validate_Valid(t *testing.T) {
	a := gocompiler.New(&compiler.MockCommandRunner{})
	cfg := makeGoProject("app", ".", &config.GoConfig{Main: "./cmd/app"})
	if err := a.Validate(cfg); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

// ---- Build: basic ----

func TestAdapter_Build_BasicCommand(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gocompiler.New(mock)

	cfg := makeGoProject("myapp", ".", &config.GoConfig{
		Main:   "./cmd/myapp",
		Output: "bin/myapp",
	})
	bctx := compiler.BuildContext{
		Project:         cfg,
		WorkspaceRoot:   "/workspace",
		DetectedVersion: "1.2.3",
	}

	var out bytes.Buffer
	result, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ProjectName != "myapp" {
		t.Errorf("expected ProjectName=myapp, got %q", result.ProjectName)
	}

	if len(mock.Calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(mock.Calls))
	}
	call := mock.Calls[0]
	if call.Name != "go" {
		t.Errorf("expected go command, got %q", call.Name)
	}
	if !containsArg(call.Args, "build") {
		t.Errorf("expected 'build' in args, got %v", call.Args)
	}
	if !containsArg(call.Args, "./cmd/myapp") {
		t.Errorf("expected main path in args, got %v", call.Args)
	}
	if !containsArg(call.Args, "bin/myapp") {
		t.Errorf("expected output path in args, got %v", call.Args)
	}
}

// ---- Build: CGO ----

func TestAdapter_Build_CGODisabledByDefault(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gocompiler.New(mock)

	cfg := makeGoProject("app", ".", &config.GoConfig{Main: "./main.go", CGO: false})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsEnv(call.Env, "CGO_ENABLED=0") {
		t.Errorf("expected CGO_ENABLED=0 in env, got %v", call.Env)
	}
}

func TestAdapter_Build_CGOEnabled(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gocompiler.New(mock)

	cfg := makeGoProject("app", ".", &config.GoConfig{Main: "./main.go", CGO: true})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsEnv(call.Env, "CGO_ENABLED=1") {
		t.Errorf("expected CGO_ENABLED=1 in env, got %v", call.Env)
	}
}

// ---- Build: ldflags version substitution ----

func TestAdapter_Build_LDFlagsVersionSubstitution(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gocompiler.New(mock)

	cfg := makeGoProject("app", ".", &config.GoConfig{
		Main:    "./main.go",
		LDFlags: []string{"-X main.Version=${DETECTED_VERSION}", "-s", "-w"},
	})
	bctx := compiler.BuildContext{
		Project:         cfg,
		WorkspaceRoot:   "/ws",
		DetectedVersion: "2.5.1",
	}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	// Find -ldflags value
	ldIdx := -1
	for i, arg := range call.Args {
		if arg == "-ldflags" {
			ldIdx = i
			break
		}
	}
	if ldIdx == -1 || ldIdx+1 >= len(call.Args) {
		t.Fatalf("expected -ldflags in args, got %v", call.Args)
	}
	ldValue := call.Args[ldIdx+1]
	if !strings.Contains(ldValue, "2.5.1") {
		t.Errorf("expected version 2.5.1 in ldflags, got %q", ldValue)
	}
	if strings.Contains(ldValue, "${DETECTED_VERSION}") {
		t.Errorf("expected ${DETECTED_VERSION} to be substituted, got %q", ldValue)
	}
}

// ---- Build: trimpath ----

func TestAdapter_Build_TrimPath(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gocompiler.New(mock)

	cfg := makeGoProject("app", ".", &config.GoConfig{
		Main:     "./main.go",
		TrimPath: true,
	})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsArg(call.Args, "-trimpath") {
		t.Errorf("expected -trimpath in args, got %v", call.Args)
	}
}

// ---- Build: tags ----

func TestAdapter_Build_Tags(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gocompiler.New(mock)

	cfg := makeGoProject("app", ".", &config.GoConfig{
		Main: "./main.go",
		Tags: []string{"integration", "production"},
	})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsArg(call.Args, "-tags") {
		t.Fatalf("expected -tags in args, got %v", call.Args)
	}
	tagIdx := -1
	for i, arg := range call.Args {
		if arg == "-tags" {
			tagIdx = i
			break
		}
	}
	tagValue := call.Args[tagIdx+1]
	if tagValue != "integration,production" {
		t.Errorf("expected tags=integration,production, got %q", tagValue)
	}
}

// ---- Build: cross-compilation (multiple targets) ----

func TestAdapter_Build_MultipleTargets(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gocompiler.New(mock)

	cfg := makeGoProject("app", ".", &config.GoConfig{
		Main:   "./main.go",
		Output: "bin/myapp",
		OS:     []string{"linux", "darwin"},
		Arch:   []string{"amd64"},
	})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws", DetectedVersion: "1.0.0"}

	var out bytes.Buffer
	result, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have 2 calls: linux/amd64 and darwin/amd64
	if len(mock.Calls) != 2 {
		t.Fatalf("expected 2 calls for 2 targets, got %d", len(mock.Calls))
	}

	// Check GOOS env vars
	call0 := mock.Calls[0]
	call1 := mock.Calls[1]

	if !containsEnv(call0.Env, "GOOS=linux") && !containsEnv(call1.Env, "GOOS=linux") {
		t.Errorf("expected one call with GOOS=linux, calls: %v, %v", call0.Env, call1.Env)
	}
	if !containsEnv(call0.Env, "GOOS=darwin") && !containsEnv(call1.Env, "GOOS=darwin") {
		t.Errorf("expected one call with GOOS=darwin, calls: %v, %v", call0.Env, call1.Env)
	}

	// Check GOARCH env vars
	for _, call := range mock.Calls {
		if !containsEnv(call.Env, "GOARCH=amd64") {
			t.Errorf("expected GOARCH=amd64 in call env, got %v", call.Env)
		}
	}

	// Check output suffixes
	for _, call := range mock.Calls {
		outputIdx := -1
		for i, arg := range call.Args {
			if arg == "-o" {
				outputIdx = i
				break
			}
		}
		if outputIdx == -1 || outputIdx+1 >= len(call.Args) {
			t.Errorf("expected -o flag in args, got %v", call.Args)
			continue
		}
		outputVal := call.Args[outputIdx+1]
		if !strings.HasPrefix(outputVal, "bin/myapp-") {
			t.Errorf("expected output with platform suffix like bin/myapp-linux-amd64, got %q", outputVal)
		}
	}

	// For multiple targets, artifact path should be directory
	_ = result
}

func TestAdapter_Build_GOOSEnvVar(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gocompiler.New(mock)

	cfg := makeGoProject("app", ".", &config.GoConfig{
		Main:   "./main.go",
		Output: "bin/app",
		OS:     []string{"linux"},
		Arch:   []string{"arm64"},
	})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := mock.Calls[0]
	if !containsEnv(call.Env, "GOOS=linux") {
		t.Errorf("expected GOOS=linux, got %v", call.Env)
	}
	if !containsEnv(call.Env, "GOARCH=arm64") {
		t.Errorf("expected GOARCH=arm64, got %v", call.Env)
	}
}

// ---- Build: dry-run ----

func TestAdapter_Build_DryRun(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	a := gocompiler.New(mock)

	cfg := makeGoProject("app", ".", &config.GoConfig{Main: "./main.go", Output: "bin/app"})
	bctx := compiler.BuildContext{
		Project:         cfg,
		WorkspaceRoot:   "/ws",
		DryRun:          true,
		DetectedVersion: "3.0.0",
	}

	var out bytes.Buffer
	result, err := a.Build(context.Background(), bctx, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.Calls) != 0 {
		t.Errorf("expected 0 calls in dry-run mode, got %d", len(mock.Calls))
	}
	if result.Version != "3.0.0" {
		t.Errorf("expected version 3.0.0, got %q", result.Version)
	}
	if out.Len() == 0 {
		t.Error("expected dry-run output message, got empty")
	}
}

// ---- Build: error handling ----

func TestAdapter_Build_RunnerError(t *testing.T) {
	want := errors.New("compilation failed")
	mock := &compiler.MockCommandRunner{RunError: want}
	a := gocompiler.New(mock)

	cfg := makeGoProject("app", ".", &config.GoConfig{Main: "./main.go"})
	bctx := compiler.BuildContext{Project: cfg, WorkspaceRoot: "/ws"}

	var out bytes.Buffer
	_, err := a.Build(context.Background(), bctx, &out)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, want) {
		t.Errorf("expected wrapped error, got %v", err)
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
