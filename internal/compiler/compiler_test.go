package compiler_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/config"
)

// ---- MockCommandRunner tests ----

func TestMockCommandRunner_RunRecordsCall(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	ctx := context.Background()
	var out bytes.Buffer

	err := mock.Run(ctx, "/some/dir", &out, []string{"KEY=val"}, "go", "build", "./...")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(mock.Calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(mock.Calls))
	}

	call := mock.Calls[0]
	if call.Dir != "/some/dir" {
		t.Errorf("expected Dir=/some/dir, got %q", call.Dir)
	}
	if call.Name != "go" {
		t.Errorf("expected Name=go, got %q", call.Name)
	}
	if len(call.Args) != 2 || call.Args[0] != "build" || call.Args[1] != "./..." {
		t.Errorf("unexpected Args: %v", call.Args)
	}
	if len(call.Env) != 1 || call.Env[0] != "KEY=val" {
		t.Errorf("unexpected Env: %v", call.Env)
	}
}

func TestMockCommandRunner_RunReturnsPresetError(t *testing.T) {
	want := errors.New("build failed")
	mock := &compiler.MockCommandRunner{RunError: want}
	var out bytes.Buffer

	err := mock.Run(context.Background(), ".", &out, nil, "make")
	if !errors.Is(err, want) {
		t.Errorf("expected preset error %v, got %v", want, err)
	}
}

func TestMockCommandRunner_OutputRecordsCall(t *testing.T) {
	mock := &compiler.MockCommandRunner{OutputValue: "v1.2.3", OutputError: nil}

	val, err := mock.Output(context.Background(), "/proj", nil, "git", "describe", "--tags")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "v1.2.3" {
		t.Errorf("expected v1.2.3, got %q", val)
	}
	if len(mock.Calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(mock.Calls))
	}

	call := mock.Calls[0]
	if call.Name != "git" {
		t.Errorf("expected Name=git, got %q", call.Name)
	}
	if len(call.Args) != 2 || call.Args[0] != "describe" || call.Args[1] != "--tags" {
		t.Errorf("unexpected Args: %v", call.Args)
	}
}

func TestMockCommandRunner_OutputReturnsPresetError(t *testing.T) {
	want := errors.New("git not found")
	mock := &compiler.MockCommandRunner{OutputError: want}

	_, err := mock.Output(context.Background(), ".", nil, "git", "rev-parse", "HEAD")
	if !errors.Is(err, want) {
		t.Errorf("expected preset error %v, got %v", want, err)
	}
}

func TestMockCommandRunner_MultipleCalls(t *testing.T) {
	mock := &compiler.MockCommandRunner{}
	var out bytes.Buffer

	_ = mock.Run(context.Background(), "/a", &out, nil, "cmd1")
	_, _ = mock.Output(context.Background(), "/b", nil, "cmd2")
	_ = mock.Run(context.Background(), "/c", &out, nil, "cmd3")

	if len(mock.Calls) != 3 {
		t.Fatalf("expected 3 calls, got %d", len(mock.Calls))
	}
	if mock.Calls[0].Name != "cmd1" || mock.Calls[1].Name != "cmd2" || mock.Calls[2].Name != "cmd3" {
		t.Errorf("unexpected call order: %v", mock.Calls)
	}
}

// ---- Registry tests ----

// stubCompiler is a minimal Compiler implementation for registry tests.
type stubCompiler struct{ name string }

func (s *stubCompiler) Name() string { return s.name }
func (s *stubCompiler) Validate(_ *config.ProjectConfig) error {
	return nil
}
func (s *stubCompiler) DetectVersion(_ string) (string, error) { return "0.0.0", nil }
func (s *stubCompiler) Build(_ context.Context, _ compiler.BuildContext, _ io.Writer) (compiler.BuildResult, error) {
	return compiler.BuildResult{}, nil
}

func TestRegistry_RegisterAndGet(t *testing.T) {
	// Use a unique name to avoid collision with other tests using the global registry.
	const name = "test-stub-compiler"
	stub := &stubCompiler{name: name}
	compiler.Register(stub)

	got, ok := compiler.Get(name)
	if !ok {
		t.Fatalf("expected compiler %q to be found in registry", name)
	}
	if got.Name() != name {
		t.Errorf("expected Name()=%q, got %q", name, got.Name())
	}
}

func TestRegistry_GetUnknownReturnsFalse(t *testing.T) {
	_, ok := compiler.Get("does-not-exist-xyz")
	if ok {
		t.Error("expected Get to return false for unregistered compiler")
	}
}

func TestRegistry_AllIncludesRegistered(t *testing.T) {
	const name = "test-stub-all"
	compiler.Register(&stubCompiler{name: name})

	names := compiler.All()
	found := false
	for _, n := range names {
		if n == name {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected %q in All() result: %v", name, names)
	}
}

func TestRegistry_AllIsSorted(t *testing.T) {
	// Register a few names and verify All() returns them in sorted order.
	compiler.Register(&stubCompiler{name: "zzz-compiler"})
	compiler.Register(&stubCompiler{name: "aaa-compiler"})

	names := compiler.All()
	for i := 1; i < len(names); i++ {
		if names[i] < names[i-1] {
			t.Errorf("All() is not sorted at index %d: %v", i, names)
			break
		}
	}
}
