package compiler

import (
	"bytes"
	"context"
	"io"
	"os/exec"
)

// CommandRunner abstracts os/exec for testability.
type CommandRunner interface {
	// Run executes command with args in the given directory, streaming stdout+stderr to out
	Run(ctx context.Context, dir string, out io.Writer, env []string, name string, args ...string) error
	// Output executes command and returns combined stdout+stderr as string
	Output(ctx context.Context, dir string, env []string, name string, args ...string) (string, error)
}

// OSCommandRunner is the real implementation using os/exec.
type OSCommandRunner struct{}

// NewOSCommandRunner creates a new OSCommandRunner.
func NewOSCommandRunner() *OSCommandRunner {
	return &OSCommandRunner{}
}

// Run executes the command, streaming stdout+stderr to out.
// If env is non-nil it replaces the process environment entirely;
// callers that want to inherit the parent environment should append to os.Environ() before passing.
func (r *OSCommandRunner) Run(ctx context.Context, dir string, out io.Writer, env []string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdout = out
	cmd.Stderr = out
	if env != nil {
		cmd.Env = env
	}
	return cmd.Run()
}

// Output executes the command and returns the combined stdout+stderr as a string.
func (r *OSCommandRunner) Output(ctx context.Context, dir string, env []string, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}
