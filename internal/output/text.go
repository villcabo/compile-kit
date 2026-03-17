package output

import (
	"fmt"
	"io"
	"strings"
)

// TextOutput is a plain text formatter for CI/non-TTY mode.
type TextOutput struct {
	w       io.Writer
	verbose bool
	debug   bool
	quiet   bool
}

// NewTextOutput creates a new TextOutput that writes to w.
func NewTextOutput(w io.Writer, verbose, debug, quiet bool) *TextOutput {
	return &TextOutput{
		w:       w,
		verbose: verbose,
		debug:   debug,
		quiet:   quiet,
	}
}

// ProjectStarted prints "→ Building {name}..."
func (t *TextOutput) ProjectStarted(name string) {
	fmt.Fprintf(t.w, "→ Building %s...\n", name)
}

// ProjectDone prints "✓ {name} built in {duration}"
func (t *TextOutput) ProjectDone(name, duration, artifact string) {
	if artifact != "" {
		fmt.Fprintf(t.w, "✓ %s built in %s (%s)\n", name, duration, artifact)
	} else {
		fmt.Fprintf(t.w, "✓ %s built in %s\n", name, duration)
	}
}

// ProjectFailed prints "✗ {name} FAILED" + error details
func (t *TextOutput) ProjectFailed(name, command string, exitCode int, stderr string) {
	fmt.Fprintf(t.w, "✗ %s FAILED (exit code %d)\n", name, exitCode)
	if command != "" {
		fmt.Fprintf(t.w, "  Command: %s\n", command)
	}
	if stderr != "" && (t.verbose || t.debug) {
		lines := strings.Split(strings.TrimSpace(stderr), "\n")
		for _, line := range lines {
			fmt.Fprintf(t.w, "  %s\n", line)
		}
	}
}

// Summary prints the final table in plain text.
func (t *TextOutput) Summary(results []ProjectResult) {
	fmt.Fprintf(t.w, "\n─────────────────────────────────────────────────────\n")
	fmt.Fprintf(t.w, "BUILD SUMMARY\n")
	fmt.Fprintf(t.w, "─────────────────────────────────────────────────────\n")

	var succeeded, failed, skipped int
	for _, r := range results {
		statusStr := statusSymbol(r.Status)
		durationStr := r.Duration.Round(1e6).String()

		line := fmt.Sprintf("  %s  %-30s  %8s", statusStr, r.Name, durationStr)
		if r.ArtifactPath != "" {
			line += fmt.Sprintf("  %s", r.ArtifactPath)
		}
		fmt.Fprintln(t.w, line)

		switch r.Status {
		case StatusSuccess:
			succeeded++
		case StatusFailed:
			failed++
		case StatusSkipped:
			skipped++
		}
	}

	fmt.Fprintf(t.w, "─────────────────────────────────────────────────────\n")
	fmt.Fprintf(t.w, "  Total: %d  ✓ %d  ✗ %d  ⊘ %d\n", len(results), succeeded, failed, skipped)
}

// Warn prints a warning line.
func (t *TextOutput) Warn(msg string) {
	fmt.Fprintf(t.w, "⚠  %s\n", msg)
}

// Info prints an info line (only when not quiet).
func (t *TextOutput) Info(msg string) {
	if !t.quiet {
		fmt.Fprintf(t.w, "   %s\n", msg)
	}
}

func statusSymbol(s ProjectStatus) string {
	switch s {
	case StatusSuccess:
		return "✓"
	case StatusFailed:
		return "✗"
	case StatusSkipped:
		return "⊘"
	case StatusRunning:
		return "⟳"
	default:
		return "·"
	}
}
