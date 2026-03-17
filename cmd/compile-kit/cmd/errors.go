package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Exit codes returned by compile-kit commands.
const (
	ExitCodeSuccess    = 0
	ExitCodeBuild      = 1
	ExitCodeConfig     = 2
	ExitCodeDependency = 3
	ExitCodeRegistry   = 4
)

// ExitError wraps an error with an explicit exit code.
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	return e.Err.Error()
}

func (e *ExitError) Unwrap() error {
	return e.Err
}

// handleError examines the error returned by a cobra command and calls os.Exit
// with the correct exit code. This is set as cobra's RunE error handler by
// wrapping Execute().
func handleCommandError(cmd *cobra.Command, err error) {
	if err == nil {
		return
	}
	if ee, ok := err.(*ExitError); ok {
		fmt.Fprintf(os.Stderr, "Error: %s\n", ee.Err)
		os.Exit(ee.Code)
	}
	// Generic error → exit 1
	fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	os.Exit(1)
}
