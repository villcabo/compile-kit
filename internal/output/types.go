package output

import "time"

// ProjectStatus represents the state of a single project build.
type ProjectStatus string

const (
	StatusPending ProjectStatus = "pending"
	StatusRunning ProjectStatus = "running"
	StatusSuccess ProjectStatus = "success"
	StatusFailed  ProjectStatus = "failed"
	StatusSkipped ProjectStatus = "skipped"
)

// ProjectResult holds the final outcome of a single project build.
type ProjectResult struct {
	Name         string
	Status       ProjectStatus
	Duration     time.Duration
	ArtifactSize int64
	ArtifactPath string
	TagsPushed   []string
	Error        string
	Command      string // the command that failed
	Stderr       string
	ExitCode     int
}
