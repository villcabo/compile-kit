package output

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestTextOutput_ProjectStarted(t *testing.T) {
	var buf bytes.Buffer
	out := NewTextOutput(&buf, false, false, false)
	out.ProjectStarted("my-service")

	if !strings.Contains(buf.String(), "→ Building my-service...") {
		t.Errorf("expected '→ Building my-service...', got %q", buf.String())
	}
}

func TestTextOutput_ProjectDone(t *testing.T) {
	t.Run("with artifact", func(t *testing.T) {
		var buf bytes.Buffer
		out := NewTextOutput(&buf, false, false, false)
		out.ProjectDone("my-service", "2.5s", "dist/my-service")

		got := buf.String()
		if !strings.Contains(got, "✓ my-service built in 2.5s") {
			t.Errorf("expected success line, got %q", got)
		}
		if !strings.Contains(got, "dist/my-service") {
			t.Errorf("expected artifact in output, got %q", got)
		}
	})

	t.Run("without artifact", func(t *testing.T) {
		var buf bytes.Buffer
		out := NewTextOutput(&buf, false, false, false)
		out.ProjectDone("my-service", "1.2s", "")

		got := buf.String()
		if !strings.Contains(got, "✓ my-service built in 1.2s") {
			t.Errorf("expected success line, got %q", got)
		}
	})
}

func TestTextOutput_ProjectFailed(t *testing.T) {
	t.Run("without verbose, no stderr shown", func(t *testing.T) {
		var buf bytes.Buffer
		out := NewTextOutput(&buf, false, false, false)
		out.ProjectFailed("my-service", "make build", 1, "error: compilation failed")

		got := buf.String()
		if !strings.Contains(got, "✗ my-service FAILED") {
			t.Errorf("expected failure line, got %q", got)
		}
		if !strings.Contains(got, "exit code 1") {
			t.Errorf("expected exit code in output, got %q", got)
		}
		// stderr should not appear without verbose
		if strings.Contains(got, "compilation failed") {
			t.Errorf("stderr should not appear without verbose flag")
		}
	})

	t.Run("with verbose, stderr shown", func(t *testing.T) {
		var buf bytes.Buffer
		out := NewTextOutput(&buf, true, false, false)
		out.ProjectFailed("my-service", "make build", 2, "error: compilation failed")

		got := buf.String()
		if !strings.Contains(got, "compilation failed") {
			t.Errorf("expected stderr in verbose output, got %q", got)
		}
	})
}

func TestTextOutput_Summary(t *testing.T) {
	results := []ProjectResult{
		{Name: "frontend", Status: StatusSuccess, Duration: 3 * time.Second},
		{Name: "backend", Status: StatusFailed, Duration: 1 * time.Second, Error: "timeout"},
		{Name: "worker", Status: StatusSkipped, Duration: 0},
	}

	var buf bytes.Buffer
	out := NewTextOutput(&buf, false, false, false)
	out.Summary(results)

	got := buf.String()
	if !strings.Contains(got, "BUILD SUMMARY") {
		t.Errorf("expected BUILD SUMMARY header, got %q", got)
	}
	if !strings.Contains(got, "frontend") {
		t.Errorf("expected 'frontend' in summary, got %q", got)
	}
	if !strings.Contains(got, "backend") {
		t.Errorf("expected 'backend' in summary, got %q", got)
	}
	if !strings.Contains(got, "Total: 3") {
		t.Errorf("expected 'Total: 3' in summary, got %q", got)
	}
}

func TestTextOutput_Warn(t *testing.T) {
	var buf bytes.Buffer
	out := NewTextOutput(&buf, false, false, false)
	out.Warn("something looks off")

	if !strings.Contains(buf.String(), "⚠") {
		t.Errorf("expected warning symbol, got %q", buf.String())
	}
	if !strings.Contains(buf.String(), "something looks off") {
		t.Errorf("expected warn message, got %q", buf.String())
	}
}

func TestTextOutput_Info(t *testing.T) {
	t.Run("not quiet — info printed", func(t *testing.T) {
		var buf bytes.Buffer
		out := NewTextOutput(&buf, false, false, false)
		out.Info("loading config...")

		if !strings.Contains(buf.String(), "loading config...") {
			t.Errorf("expected info message, got %q", buf.String())
		}
	})

	t.Run("quiet — info suppressed", func(t *testing.T) {
		var buf bytes.Buffer
		out := NewTextOutput(&buf, false, false, true) // quiet=true
		out.Info("loading config...")

		if buf.Len() > 0 {
			t.Errorf("expected no output in quiet mode, got %q", buf.String())
		}
	})
}
