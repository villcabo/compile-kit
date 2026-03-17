package output

import (
	"os"

	"github.com/mattn/go-isatty"
)

// IsTerminal returns true if stdout is a real TTY.
func IsTerminal() bool {
	return isatty.IsTerminal(os.Stdout.Fd())
}

// IsCIEnvironment returns true if the CI environment variable is set to "true".
func IsCIEnvironment() bool {
	return os.Getenv("CI") == "true"
}

// ShouldUseColor returns true when we should render colored/animated output.
// Returns false if: --no-color flag is set, CI env is detected, or stdout is not a TTY.
func ShouldUseColor(noColorFlag bool) bool {
	if noColorFlag {
		return false
	}
	if IsCIEnvironment() {
		return false
	}
	return IsTerminal()
}
