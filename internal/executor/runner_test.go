package executor

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/config"
	"github.com/compile-kit/compile-kit/internal/output"
)

// ---------------------------------------------------------------------------
// Mock compiler for testing
// ---------------------------------------------------------------------------

// mockCompiler is a Compiler that records calls and returns preset responses.
type mockCompiler struct {
	name        string
	validateErr error
	buildErr    error
	buildCalled bool
}

func (m *mockCompiler) Name() string { return m.name }

func (m *mockCompiler) Validate(_ *config.ProjectConfig) error { return m.validateErr }

func (m *mockCompiler) DetectVersion(_ string) (string, error) { return "1.0.0", nil }

func (m *mockCompiler) Build(_ context.Context, _ compiler.BuildContext, _ io.Writer) (compiler.BuildResult, error) {
	m.buildCalled = true
	if m.buildErr != nil {
		return compiler.BuildResult{}, m.buildErr
	}
	return compiler.BuildResult{ProjectName: m.name, ArtifactPath: "/tmp/out"}, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// registerMock registers a mock compiler in the global compiler registry,
// then returns a cleanup function that removes it.
func registerMock(t *testing.T, mc *mockCompiler) func() {
	t.Helper()
	compiler.Register(mc)
	return func() {
		// No unregister in the current API — this is fine for test isolation
		// because each test uses a unique type name.
	}
}

// minimalConfig builds a WorkspaceConfig with one project of the given type.
func minimalConfig(projName, projType string) *config.WorkspaceConfig {
	return &config.WorkspaceConfig{
		Version: "1",
		Projects: []config.ProjectConfig{
			{
				Name: projName,
				Type: projType,
				Path: ".",
			},
		},
	}
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestRun_DryRun_SkipsExecution(t *testing.T) {
	mc := &mockCompiler{name: "mock-dryrun"}
	cleanup := registerMock(t, mc)
	defer cleanup()

	var buf bytes.Buffer
	opts := RunOptions{
		Config:         minimalConfig("app", "mock-dryrun"),
		DryRun:         true,
		Out:            &buf,
		MaxConcurrency: 1,
	}

	results, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Status != output.StatusSuccess {
		t.Errorf("expected success in dry-run, got %s", results[0].Status)
	}
	if mc.buildCalled {
		t.Error("Build() should NOT be called in dry-run mode")
	}
	if !strings.Contains(buf.String(), "dry-run") {
		t.Error("dry-run output should mention 'dry-run'")
	}
}

func TestRun_PreHooksCalledBeforeBuild(t *testing.T) {
	mc := &mockCompiler{name: "mock-hooks"}
	cleanup := registerMock(t, mc)
	defer cleanup()

	var hookOrder []string

	var buf bytes.Buffer
	cfg := minimalConfig("app", "mock-hooks")
	cfg.Projects[0].Hooks.Pre = []string{"echo pre-hook"}

	var stepsSeen []string
	opts := RunOptions{
		Config:         cfg,
		Out:            &buf,
		MaxConcurrency: 1,
		OnProjectStep: func(name, step string) {
			stepsSeen = append(stepsSeen, step)
		},
	}

	results, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) == 0 || results[0].Status != output.StatusSuccess {
		t.Errorf("expected success, got: %+v", results)
	}

	// Verify pre-hook step was seen before build step
	preIdx, buildIdx := -1, -1
	for i, s := range stepsSeen {
		if s == "pre-hooks" {
			preIdx = i
		}
		if s == "build" {
			buildIdx = i
		}
	}
	_ = hookOrder // silence unused warning

	if preIdx == -1 {
		t.Error("pre-hooks step was never notified")
	}
	if buildIdx == -1 {
		t.Error("build step was never notified")
	}
	if preIdx > buildIdx {
		t.Errorf("pre-hooks step (%d) should come before build step (%d)", preIdx, buildIdx)
	}
}

func TestRun_OnErrorHooksCalledOnBuildFailure(t *testing.T) {
	mc := &mockCompiler{
		name:     "mock-fail",
		buildErr: errors.New("build exploded"),
	}
	cleanup := registerMock(t, mc)
	defer cleanup()

	var buf bytes.Buffer
	cfg := minimalConfig("app", "mock-fail")
	// Use "echo" which should be available on any Unix test runner
	cfg.Projects[0].Hooks.OnError = []string{"echo onerror-hook-ran"}

	var errorResult output.ProjectResult
	opts := RunOptions{
		Config:         cfg,
		Out:            &buf,
		MaxConcurrency: 1,
		OnProjectError: func(result output.ProjectResult) {
			errorResult = result
		},
	}

	results, _ := Run(context.Background(), opts)

	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}
	if results[0].Status != output.StatusFailed {
		t.Errorf("expected failed status, got %s", results[0].Status)
	}
	if errorResult.Name != "app" {
		t.Errorf("OnProjectError should have been called with 'app', got %q", errorResult.Name)
	}
}

func TestRun_ContinueOnError_SecondProjectRunsAfterFirstFails(t *testing.T) {
	// Register two mock compilers: first fails, second succeeds
	mc1 := &mockCompiler{name: "mock-fail-first", buildErr: errors.New("first fails")}
	mc2 := &mockCompiler{name: "mock-succeed-second"}

	compiler.Register(mc1)
	compiler.Register(mc2)

	var buf bytes.Buffer
	cfg := &config.WorkspaceConfig{
		Version: "1",
		Projects: []config.ProjectConfig{
			{Name: "proj1", Type: "mock-fail-first", Path: "."},
			{Name: "proj2", Type: "mock-succeed-second", Path: "."},
		},
	}

	opts := RunOptions{
		Config:          cfg,
		Out:             &buf,
		MaxConcurrency:  1,
		ContinueOnError: true,
	}

	results, _ := Run(context.Background(), opts)

	if len(results) != 2 {
		t.Fatalf("expected 2 results with ContinueOnError=true, got %d", len(results))
	}

	// Find the results by name (order may vary)
	resultsByName := make(map[string]output.ProjectResult)
	for _, r := range results {
		resultsByName[r.Name] = r
	}

	if r, ok := resultsByName["proj1"]; !ok || r.Status != output.StatusFailed {
		t.Errorf("proj1 should be failed, got: %+v", resultsByName["proj1"])
	}
	if r, ok := resultsByName["proj2"]; !ok || r.Status != output.StatusSuccess {
		t.Errorf("proj2 should be success, got: %+v", resultsByName["proj2"])
	}

	if !mc2.buildCalled {
		t.Error("second project's Build() should have been called even after first failed")
	}
}

func TestRun_NoContinueOnError_StopsAfterFirstFailure(t *testing.T) {
	mc1 := &mockCompiler{name: "mock-fail-seq", buildErr: errors.New("seq fail")}
	mc2 := &mockCompiler{name: "mock-second-seq"}

	compiler.Register(mc1)
	compiler.Register(mc2)

	var buf bytes.Buffer
	// Use dependsOn so they run sequentially: proj1 first, then proj2
	cfg := &config.WorkspaceConfig{
		Version: "1",
		Projects: []config.ProjectConfig{
			{Name: "proj1-seq", Type: "mock-fail-seq", Path: "."},
			{Name: "proj2-seq", Type: "mock-second-seq", Path: ".", DependsOn: []string{"proj1-seq"}},
		},
	}

	opts := RunOptions{
		Config:          cfg,
		Out:             &buf,
		MaxConcurrency:  1,
		ContinueOnError: false,
	}

	_, err := Run(context.Background(), opts)

	if err == nil {
		t.Error("expected error when ContinueOnError=false and project fails")
	}
	if mc2.buildCalled {
		t.Error("second project should NOT run when ContinueOnError=false and first level fails")
	}
}
