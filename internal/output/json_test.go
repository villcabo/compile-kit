package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestJSONOutput_Emit(t *testing.T) {
	t.Run("emits NDJSON line", func(t *testing.T) {
		var buf bytes.Buffer
		out := NewJSONOutput(&buf)

		event := BuildEvent{
			Type:    "project_start",
			Project: "my-service",
		}
		if err := out.Emit(event); err != nil {
			t.Fatalf("Emit() returned error: %v", err)
		}

		line := strings.TrimSpace(buf.String())
		if !strings.HasPrefix(line, "{") || !strings.HasSuffix(line, "}") {
			t.Errorf("expected JSON object, got %q", line)
		}

		var got BuildEvent
		if err := json.Unmarshal([]byte(line), &got); err != nil {
			t.Fatalf("failed to parse emitted JSON: %v", err)
		}
		if got.Type != "project_start" {
			t.Errorf("expected type=project_start, got %q", got.Type)
		}
		if got.Project != "my-service" {
			t.Errorf("expected project=my-service, got %q", got.Project)
		}
		if got.Timestamp == "" {
			t.Error("expected non-empty timestamp")
		}
	})

	t.Run("each Emit is a separate line", func(t *testing.T) {
		var buf bytes.Buffer
		out := NewJSONOutput(&buf)

		_ = out.Emit(BuildEvent{Type: "project_start", Project: "a"})
		_ = out.Emit(BuildEvent{Type: "project_done", Project: "a"})

		lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
		if len(lines) != 2 {
			t.Errorf("expected 2 NDJSON lines, got %d: %q", len(lines), buf.String())
		}
	})
}

func TestJSONOutput_Summary(t *testing.T) {
	var buf bytes.Buffer
	out := NewJSONOutput(&buf)

	results := []ProjectResult{
		{Name: "frontend", Status: StatusSuccess, Duration: 2 * time.Second},
		{Name: "backend", Status: StatusFailed, Duration: 500 * time.Millisecond, Error: "build failed"},
	}

	if err := out.Summary(results); err != nil {
		t.Fatalf("Summary() returned error: %v", err)
	}

	line := strings.TrimSpace(buf.String())
	var event BuildEvent
	if err := json.Unmarshal([]byte(line), &event); err != nil {
		t.Fatalf("failed to parse summary JSON: %v", err)
	}

	if event.Type != "summary" {
		t.Errorf("expected type=summary, got %q", event.Type)
	}
	if len(event.Results) != 2 {
		t.Errorf("expected 2 results, got %d", len(event.Results))
	}
}

func TestBuildEvent_OmitEmpty(t *testing.T) {
	var buf bytes.Buffer
	out := NewJSONOutput(&buf)

	event := BuildEvent{
		Type:    "project_start",
		Project: "svc",
	}
	_ = out.Emit(event)

	line := strings.TrimSpace(buf.String())
	// Fields with omitempty should not appear when empty
	if strings.Contains(line, `"artifact_path"`) {
		t.Error("expected artifact_path to be omitted when empty")
	}
	if strings.Contains(line, `"error"`) {
		t.Error("expected error to be omitted when empty")
	}
}
