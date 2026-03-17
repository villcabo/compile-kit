package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/compile-kit/compile-kit/internal/output"
)

// spinnerFrames are the spinner animation frames.
var spinnerFrames = []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}

// tickMsg is the internal tick message for spinner animation.
type tickMsg time.Time

// BuildStartedMsg signals that a project build has started.
type BuildStartedMsg struct{ ProjectName string }

// BuildStepMsg signals a step change for a project.
type BuildStepMsg struct{ ProjectName, Step string }

// BuildDoneMsg signals that a project build has completed successfully.
type BuildDoneMsg struct{ Result output.ProjectResult }

// BuildErrorMsg signals that a project build has failed.
type BuildErrorMsg struct{ Result output.ProjectResult }

// AllDoneMsg signals that all projects have finished building.
type AllDoneMsg struct{ Results []output.ProjectResult }

// projectState holds the display state for a single project.
type projectState struct {
	name       string
	status     output.ProjectStatus
	step       string // current step: "Init", "Build", "Tag", "Push"
	startedAt  time.Time
	elapsed    string
	result     *output.ProjectResult
	spinnerIdx int
}

// Model is the bubbletea model for the full build session.
type Model struct {
	projects     []projectState
	projectIdx   map[string]int
	total        int
	done         int
	failed       int
	spinnerTick  int
	startedAt    time.Time
	allDone      bool
	finalResults []output.ProjectResult
}

// NewModel creates a new Model with the given project names.
func NewModel(projectNames []string) Model {
	projects := make([]projectState, len(projectNames))
	idx := make(map[string]int, len(projectNames))
	for i, name := range projectNames {
		projects[i] = projectState{
			name:   name,
			status: output.StatusPending,
			step:   "Init",
		}
		idx[name] = i
	}
	return Model{
		projects:   projects,
		projectIdx: idx,
		total:      len(projectNames),
		startedAt:  time.Now(),
	}
}

// Init starts the spinner tick.
func (m Model) Init() tea.Cmd {
	return doTick()
}

// doTick returns a Cmd that fires a tick after 80ms.
func doTick() tea.Cmd {
	return tea.Tick(time.Millisecond*80, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Update handles incoming messages and updates the model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		// advance spinner frame for all running projects
		m.spinnerTick++
		for i := range m.projects {
			if m.projects[i].status == output.StatusRunning {
				m.projects[i].spinnerIdx = (m.projects[i].spinnerIdx + 1) % len(spinnerFrames)
				if !m.projects[i].startedAt.IsZero() {
					elapsed := time.Since(m.projects[i].startedAt).Round(time.Millisecond * 100)
					m.projects[i].elapsed = elapsed.String()
				}
			}
		}
		if m.allDone {
			return m, nil
		}
		return m, doTick()

	case BuildStartedMsg:
		if i, ok := m.projectIdx[msg.ProjectName]; ok {
			m.projects[i].status = output.StatusRunning
			m.projects[i].startedAt = time.Now()
			m.projects[i].step = "Build"
		}

	case BuildStepMsg:
		if i, ok := m.projectIdx[msg.ProjectName]; ok {
			m.projects[i].step = msg.Step
		}

	case BuildDoneMsg:
		if i, ok := m.projectIdx[msg.Result.Name]; ok {
			result := msg.Result
			m.projects[i].status = output.StatusSuccess
			m.projects[i].result = &result
			m.projects[i].elapsed = result.Duration.Round(time.Millisecond).String()
		}
		m.done++

	case BuildErrorMsg:
		if i, ok := m.projectIdx[msg.Result.Name]; ok {
			result := msg.Result
			m.projects[i].status = output.StatusFailed
			m.projects[i].result = &result
			m.projects[i].elapsed = result.Duration.Round(time.Millisecond).String()
		}
		m.done++
		m.failed++

	case AllDoneMsg:
		m.allDone = true
		m.finalResults = msg.Results
		return m, tea.Quit
	}

	return m, nil
}

// View renders the current build state.
func (m Model) View() string {
	var sb strings.Builder

	for _, p := range m.projects {
		sb.WriteString(renderProject(p))
		sb.WriteString("\n")
	}

	if m.allDone {
		sb.WriteString("\n")
		sb.WriteString(RenderSummary(m.finalResults))
	} else {
		// Show overall progress
		totalElapsed := time.Since(m.startedAt).Round(time.Second)
		sb.WriteString("\n")
		sb.WriteString(StyleDim.Render(fmt.Sprintf(
			"  %d/%d complete • %s elapsed",
			m.done, m.total, totalElapsed,
		)))
		sb.WriteString("\n")
	}

	return sb.String()
}

// renderProject renders a single project row.
func renderProject(p projectState) string {
	var prefix string

	switch p.status {
	case output.StatusPending:
		prefix = StyleDim.Render("  ·  ")
	case output.StatusRunning:
		frame := spinnerFrames[p.spinnerIdx]
		prefix = StyleInfo.Render("  " + frame + "  ")
	case output.StatusSuccess:
		prefix = StyleSuccess.Render("  ✓  ")
	case output.StatusFailed:
		prefix = StyleError.Render("  ✗  ")
	case output.StatusSkipped:
		prefix = StyleDim.Render("  ⊘  ")
	}

	name := StyleBold.Render(p.name)

	switch p.status {
	case output.StatusPending:
		return prefix + StyleDim.Render(name) + StyleDim.Render(" (pending)")

	case output.StatusRunning:
		step := StyleInfo.Render("[" + p.step + "]")
		elapsed := ""
		if p.elapsed != "" {
			elapsed = " " + StyleDim.Render(p.elapsed)
		}
		return prefix + name + " " + step + elapsed

	case output.StatusSuccess:
		elapsed := ""
		if p.elapsed != "" {
			elapsed = " " + StyleDim.Render("in "+p.elapsed)
		}
		artifact := ""
		if p.result != nil && p.result.ArtifactPath != "" {
			artifact = " " + StyleDim.Render("→ "+p.result.ArtifactPath)
		}
		return prefix + StyleSuccess.Render(name) + elapsed + artifact

	case output.StatusFailed:
		errMsg := ""
		if p.result != nil && p.result.Error != "" {
			errMsg = " " + StyleError.Render("("+p.result.Error+")")
		}
		return prefix + StyleError.Render(name) + errMsg

	case output.StatusSkipped:
		return prefix + StyleDim.Render(name) + StyleDim.Render(" (skipped)")
	}

	return prefix + name
}
