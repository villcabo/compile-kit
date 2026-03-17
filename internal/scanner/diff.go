package scanner

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/compile-kit/compile-kit/internal/config"
)

// DiffResult holds the outcome of comparing detected vs existing config.
type DiffResult struct {
	ExistingProjects []string          // names already in compile-kit.yml
	NewProjects      []DetectedProject // newly detected, not in YAML yet
}

// Diff compares detected projects against an existing compile-kit.yml.
// Returns projects that are new (not already in the YAML).
func Diff(detected []DetectedProject, existingConfigPath string) (DiffResult, error) {
	result := DiffResult{}

	// Try to load existing config
	cfg, err := config.Load(existingConfigPath)
	if err != nil {
		// If the file doesn't exist, all detected projects are new
		if os.IsNotExist(err) {
			result.NewProjects = detected
			return result, nil
		}
		// Check for wrapped os.IsNotExist
		if strings.Contains(err.Error(), "no such file") {
			result.NewProjects = detected
			return result, nil
		}
		return DiffResult{}, fmt.Errorf("loading existing config: %w", err)
	}

	// config.Load resolves project paths to absolute paths.
	// The detected project paths from Walk() are relative.
	// We normalise by using filepath.Base for suffix matching, plus name matching.
	configDir := filepath.Dir(existingConfigPath)
	absConfigDir, _ := filepath.Abs(configDir)

	// Build set of existing project names and normalised paths
	existingByName := make(map[string]bool, len(cfg.Projects))
	existingByRelPath := make(map[string]bool, len(cfg.Projects))
	for _, p := range cfg.Projects {
		existingByName[p.Name] = true
		// Convert absolute path back to relative (from the config directory)
		if rel, err := filepath.Rel(absConfigDir, p.Path); err == nil {
			existingByRelPath[filepath.ToSlash(rel)] = true
		}
		// Also store the raw path as-is (handles already-relative paths)
		existingByRelPath[filepath.ToSlash(p.Path)] = true
		result.ExistingProjects = append(result.ExistingProjects, p.Name)
	}

	// A project is "new" if neither its name nor its path matches an existing one
	for _, d := range detected {
		normPath := filepath.ToSlash(d.Path)
		if existingByName[d.Name] || existingByRelPath[normPath] {
			continue
		}
		result.NewProjects = append(result.NewProjects, d)
	}

	return result, nil
}

// projectYAML is an intermediate struct for marshaling a project to YAML.
type projectYAML struct {
	Name   string      `yaml:"name"`
	Type   string      `yaml:"type"`
	Path   string      `yaml:"path"`
	Gradle *gradleYAML `yaml:"gradle,omitempty"`
	Node   *nodeYAML   `yaml:"node,omitempty"`
	Go     *goYAML     `yaml:"go,omitempty"`
}

type gradleYAML struct {
	Task      string `yaml:"task"`
	BuildTool string `yaml:"build_tool,omitempty"`
}

type nodeYAML struct {
	PackageManager string `yaml:"packageManager,omitempty"`
	Script         string `yaml:"script"`
}

type goYAML struct {
	Main   string `yaml:"main"`
	Module string `yaml:"module,omitempty"`
}

// GenerateProjectYAML generates the YAML snippet for a detected project.
// Returns a formatted YAML string ready to append to compile-kit.yml.
func GenerateProjectYAML(p DetectedProject) string {
	py := projectYAML{
		Name: p.Name,
		Path: p.Path,
	}

	switch p.Type {
	case TypeGradleJib:
		py.Type = string(TypeGradle)
		py.Gradle = &gradleYAML{
			Task:      p.GradleTask,
			BuildTool: "jib",
		}
	case TypeGradle:
		py.Type = string(TypeGradle)
		py.Gradle = &gradleYAML{
			Task: p.GradleTask,
		}
	case TypeAngular:
		py.Type = string(TypeAngular)
	case TypeGo:
		py.Type = string(TypeGo)
		py.Go = &goYAML{
			Main:   "./cmd/" + p.Name,
			Module: p.Module,
		}
	case TypeNode:
		py.Type = string(TypeNode)
		py.Node = &nodeYAML{
			PackageManager: p.PackageManager,
			Script:         "build",
		}
	case TypeDocker:
		py.Type = string(TypeDocker)
	default:
		py.Type = string(p.Type)
	}

	b, err := yaml.Marshal(py)
	if err != nil {
		return fmt.Sprintf("  # error generating YAML for %s: %v\n", p.Name, err)
	}

	// Indent each line with 2 spaces (list item format)
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	var sb strings.Builder
	for i, line := range lines {
		if i == 0 {
			sb.WriteString("  - " + line + "\n")
		} else {
			sb.WriteString("    " + line + "\n")
		}
	}
	return sb.String()
}

// PromptAddProject interactively asks the user to confirm adding a project.
// Returns true if user confirmed (typed 'y', 'Y', or just Enter).
// Returns false if user typed 'n' or 'N'.
func PromptAddProject(p DetectedProject, previewYAML string, in *bufio.Reader) (bool, error) {
	fmt.Printf("Detected %s project: %q (path: %q)\n", p.Type, p.Name, p.Path)
	fmt.Printf("YAML preview:\n%s\n", previewYAML)
	fmt.Printf("Add this project? [Y/n] ")

	line, err := in.ReadString('\n')
	if err != nil {
		return false, fmt.Errorf("reading user input: %w", err)
	}

	answer := strings.TrimSpace(strings.ToLower(line))
	switch answer {
	case "", "y":
		return true, nil
	case "n":
		return false, nil
	default:
		// Default to yes for unrecognised input
		return true, nil
	}
}

// AppendProjectsToConfig appends the given projects to an existing compile-kit.yml.
// If the file doesn't exist, creates a new one with workspace skeleton.
func AppendProjectsToConfig(configPath string, projects []DetectedProject, existingCfg *config.WorkspaceConfig) error {
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return CreateNewConfig(configPath, projects)
	}

	f, err := os.OpenFile(configPath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("opening config for append: %w", err)
	}
	defer f.Close()

	for _, p := range projects {
		snippet := GenerateProjectYAML(p)
		if _, err := fmt.Fprint(f, snippet); err != nil {
			return fmt.Errorf("writing project %q: %w", p.Name, err)
		}
	}

	return nil
}

// workspaceYAML is the top-level structure for creating a new config.
type workspaceYAML struct {
	Version  string        `yaml:"version"`
	Settings settingsYAML  `yaml:"settings"`
	Projects []projectYAML `yaml:"projects"`
}

type settingsYAML struct {
	Parallel       bool `yaml:"parallel"`
	MaxConcurrency int  `yaml:"maxConcurrency"`
	FailFast       bool `yaml:"failFast"`
}

// CreateNewConfig creates a fresh compile-kit.yml with the detected projects.
func CreateNewConfig(configPath string, projects []DetectedProject) error {
	ws := workspaceYAML{
		Version: "1",
		Settings: settingsYAML{
			Parallel:       true,
			MaxConcurrency: 4,
			FailFast:       true,
		},
	}

	for _, p := range projects {
		py := projectYAML{
			Name: p.Name,
			Path: p.Path,
		}
		switch p.Type {
		case TypeGradleJib:
			py.Type = string(TypeGradle)
			py.Gradle = &gradleYAML{Task: p.GradleTask, BuildTool: "jib"}
		case TypeGradle:
			py.Type = string(TypeGradle)
			py.Gradle = &gradleYAML{Task: p.GradleTask}
		case TypeAngular:
			py.Type = string(TypeAngular)
		case TypeGo:
			py.Type = string(TypeGo)
			py.Go = &goYAML{Main: "./cmd/" + p.Name, Module: p.Module}
		case TypeNode:
			py.Type = string(TypeNode)
			py.Node = &nodeYAML{PackageManager: p.PackageManager, Script: "build"}
		case TypeDocker:
			py.Type = string(TypeDocker)
		default:
			py.Type = string(p.Type)
		}
		ws.Projects = append(ws.Projects, py)
	}

	b, err := yaml.Marshal(ws)
	if err != nil {
		return fmt.Errorf("marshaling new config: %w", err)
	}

	return os.WriteFile(configPath, b, 0644)
}
