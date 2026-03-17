package compiler

import (
	"context"
	"io"
)

// MockCommandRunner records calls and returns preset responses. Used in tests.
type MockCommandRunner struct {
	Calls       []MockCall
	RunError    error
	OutputValue string
	OutputError error
}

// MockCall captures a single invocation of Run or Output.
type MockCall struct {
	Dir  string
	Name string
	Args []string
	Env  []string
}

// Run records the call and returns the preset RunError.
func (m *MockCommandRunner) Run(_ context.Context, dir string, _ io.Writer, env []string, name string, args ...string) error {
	m.Calls = append(m.Calls, MockCall{Dir: dir, Name: name, Args: args, Env: env})
	return m.RunError
}

// Output records the call and returns the preset OutputValue and OutputError.
func (m *MockCommandRunner) Output(_ context.Context, dir string, env []string, name string, args ...string) (string, error) {
	m.Calls = append(m.Calls, MockCall{Dir: dir, Name: name, Args: args, Env: env})
	return m.OutputValue, m.OutputError
}
