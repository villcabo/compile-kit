package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/compile-kit/compile-kit/internal/output"
)

func TestRenderSummary_EmptyResults(t *testing.T) {
	out := RenderSummary(nil)
	if !strings.Contains(out, "No results") {
		t.Errorf("expected 'No results' for empty input, got %q", out)
	}
}

func TestRenderSummary_ShowsProjects(t *testing.T) {
	results := []output.ProjectResult{
		{Name: "frontend", Status: output.StatusSuccess, Duration: 3 * time.Second},
		{Name: "backend", Status: output.StatusFailed, Duration: 1 * time.Second, Error: "timeout"},
	}

	out := RenderSummary(results)

	if !strings.Contains(out, "BUILD SUMMARY") {
		t.Errorf("expected BUILD SUMMARY header, got %q", out)
	}
	if !strings.Contains(out, "frontend") {
		t.Errorf("expected 'frontend' in summary, got %q", out)
	}
	if !strings.Contains(out, "backend") {
		t.Errorf("expected 'backend' in summary, got %q", out)
	}
}

func TestRenderSummary_TotalRow(t *testing.T) {
	results := []output.ProjectResult{
		{Name: "a", Status: output.StatusSuccess, Duration: time.Second},
		{Name: "b", Status: output.StatusSuccess, Duration: 2 * time.Second},
		{Name: "c", Status: output.StatusFailed, Duration: 500 * time.Millisecond},
		{Name: "d", Status: output.StatusSkipped},
	}

	out := RenderSummary(results)

	if !strings.Contains(out, "Total: 4") {
		t.Errorf("expected 'Total: 4' in summary, got %q", out)
	}
}

func TestRenderSummary_WithArtifact(t *testing.T) {
	results := []output.ProjectResult{
		{
			Name:         "myapp",
			Status:       output.StatusSuccess,
			Duration:     2 * time.Second,
			ArtifactPath: "dist/myapp",
		},
	}

	out := RenderSummary(results)

	if !strings.Contains(out, "dist/myapp") {
		t.Errorf("expected artifact path 'dist/myapp' in summary, got %q", out)
	}
}

func TestRenderSummary_WithTags(t *testing.T) {
	results := []output.ProjectResult{
		{
			Name:       "my-image",
			Status:     output.StatusSuccess,
			Duration:   5 * time.Second,
			TagsPushed: []string{"my-image:1.0.0"},
		},
	}

	out := RenderSummary(results)

	if !strings.Contains(out, "my-image:1.0.0") {
		t.Errorf("expected tag in summary, got %q", out)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input  string
		maxLen int
		want   string
	}{
		{"hello", 10, "hello"},
		{"hello world", 5, "hell…"},
		{"", 5, ""},
		{"ab", 1, "…"},
		{"abc", 3, "abc"},
		{"abcd", 3, "ab…"},
	}
	for _, tt := range tests {
		got := truncate(tt.input, tt.maxLen)
		if got != tt.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.want)
		}
	}
}
