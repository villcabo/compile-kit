package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/compile-kit/compile-kit/internal/output"
)

func TestNewModel(t *testing.T) {
	names := []string{"frontend", "backend", "worker"}
	m := NewModel(names)

	if m.total != 3 {
		t.Errorf("expected total=3, got %d", m.total)
	}
	if len(m.projects) != 3 {
		t.Errorf("expected 3 project states, got %d", len(m.projects))
	}
	for _, p := range m.projects {
		if p.status != output.StatusPending {
			t.Errorf("expected initial status=pending, got %q", p.status)
		}
	}
}

func TestModel_BuildStarted(t *testing.T) {
	m := NewModel([]string{"frontend"})

	updated, _ := m.Update(BuildStartedMsg{ProjectName: "frontend"})
	m2 := updated.(Model)

	if m2.projects[0].status != output.StatusRunning {
		t.Errorf("expected status=running after BuildStartedMsg, got %q", m2.projects[0].status)
	}
	if m2.projects[0].startedAt.IsZero() {
		t.Error("expected startedAt to be set after BuildStartedMsg")
	}
}

func TestModel_BuildStepMsg(t *testing.T) {
	m := NewModel([]string{"backend"})

	updated, _ := m.Update(BuildStartedMsg{ProjectName: "backend"})
	updated, _ = updated.(Model).Update(BuildStepMsg{ProjectName: "backend", Step: "Tag"})
	m2 := updated.(Model)

	if m2.projects[0].step != "Tag" {
		t.Errorf("expected step=Tag, got %q", m2.projects[0].step)
	}
}

func TestModel_BuildDone(t *testing.T) {
	m := NewModel([]string{"backend"})
	updated, _ := m.Update(BuildStartedMsg{ProjectName: "backend"})

	result := output.ProjectResult{
		Name:     "backend",
		Status:   output.StatusSuccess,
		Duration: 2 * time.Second,
	}
	updated, _ = updated.(Model).Update(BuildDoneMsg{Result: result})
	m2 := updated.(Model)

	if m2.projects[0].status != output.StatusSuccess {
		t.Errorf("expected status=success, got %q", m2.projects[0].status)
	}
	if m2.done != 1 {
		t.Errorf("expected done=1, got %d", m2.done)
	}
	if m2.failed != 0 {
		t.Errorf("expected failed=0, got %d", m2.failed)
	}
}

func TestModel_BuildError(t *testing.T) {
	m := NewModel([]string{"worker"})
	updated, _ := m.Update(BuildStartedMsg{ProjectName: "worker"})

	result := output.ProjectResult{
		Name:     "worker",
		Status:   output.StatusFailed,
		Duration: 500 * time.Millisecond,
		Error:    "build failed",
	}
	updated, _ = updated.(Model).Update(BuildErrorMsg{Result: result})
	m2 := updated.(Model)

	if m2.projects[0].status != output.StatusFailed {
		t.Errorf("expected status=failed, got %q", m2.projects[0].status)
	}
	if m2.done != 1 {
		t.Errorf("expected done=1, got %d", m2.done)
	}
	if m2.failed != 1 {
		t.Errorf("expected failed=1, got %d", m2.failed)
	}
}

func TestModel_View_ShowsProjectNames(t *testing.T) {
	m := NewModel([]string{"frontend", "backend"})
	view := m.View()

	if !strings.Contains(view, "frontend") {
		t.Errorf("expected 'frontend' in view, got: %q", view)
	}
	if !strings.Contains(view, "backend") {
		t.Errorf("expected 'backend' in view, got: %q", view)
	}
}

func TestModel_AllDone(t *testing.T) {
	m := NewModel([]string{"app"})

	results := []output.ProjectResult{
		{Name: "app", Status: output.StatusSuccess, Duration: time.Second},
	}
	updated, cmd := m.Update(AllDoneMsg{Results: results})
	m2 := updated.(Model)

	if !m2.allDone {
		t.Error("expected allDone=true after AllDoneMsg")
	}
	if cmd == nil {
		t.Error("expected tea.Quit command after AllDoneMsg")
	}
}

func TestModel_TickAdvancesSpinner(t *testing.T) {
	m := NewModel([]string{"svc"})
	// Set running so tick advances the spinner
	updated, _ := m.Update(BuildStartedMsg{ProjectName: "svc"})
	m2 := updated.(Model)
	initial := m2.projects[0].spinnerIdx

	updated, _ = m2.Update(tickMsg(time.Now()))
	m3 := updated.(Model)

	// spinnerIdx should have advanced
	expected := (initial + 1) % len(spinnerFrames)
	if m3.projects[0].spinnerIdx != expected {
		t.Errorf("expected spinnerIdx=%d after tick, got %d", expected, m3.projects[0].spinnerIdx)
	}
}
