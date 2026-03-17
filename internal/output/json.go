package output

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// BuildEvent represents a single structured event emitted during a build.
type BuildEvent struct {
	Type      string `json:"type"`              // "project_start", "project_done", "project_error", "summary"
	Timestamp string `json:"ts"`                // RFC3339 timestamp
	Project   string `json:"project,omitempty"` // project name

	// project_done fields
	Duration     string `json:"duration,omitempty"`
	ArtifactPath string `json:"artifact_path,omitempty"`
	ArtifactSize int64  `json:"artifact_size,omitempty"`

	// project_error fields
	Command  string `json:"command,omitempty"`
	ExitCode int    `json:"exit_code,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
	Error    string `json:"error,omitempty"`

	// summary fields
	Results []ProjectResult `json:"results,omitempty"`
}

// JSONOutput emits one JSON object per line (NDJSON format).
type JSONOutput struct {
	w io.Writer
}

// NewJSONOutput creates a new JSONOutput that writes to w.
func NewJSONOutput(w io.Writer) *JSONOutput {
	return &JSONOutput{w: w}
}

// Emit writes a single BuildEvent as a JSON line to the output.
func (j *JSONOutput) Emit(event BuildEvent) error {
	if event.Timestamp == "" {
		event.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("json marshal event: %w", err)
	}
	_, err = fmt.Fprintln(j.w, string(data))
	return err
}

// Summary emits a summary event with all project results.
func (j *JSONOutput) Summary(results []ProjectResult) error {
	return j.Emit(BuildEvent{
		Type:      "summary",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Results:   results,
	})
}
