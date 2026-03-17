package scanner

import (
	"os"
	"path/filepath"
	"strings"
)

// ProjectType represents the detected type of a project
type ProjectType string

const (
	TypeGradle    ProjectType = "gradle"
	TypeGradleJib ProjectType = "gradle+jib" // internal marker, stored as "gradle" in YAML with build_tool: jib
	TypeAngular   ProjectType = "angular"
	TypeGo        ProjectType = "go"
	TypeNode      ProjectType = "node"
	TypeDocker    ProjectType = "docker"
	TypeUnknown   ProjectType = ""
)

// DetectedProject holds the scanner's findings for one directory
type DetectedProject struct {
	Name           string
	Type           ProjectType // canonical type for YAML (gradle, angular, go, node, docker)
	Path           string      // relative path from workspace root
	HasJib         bool        // gradle only: true if Jib plugin found
	Version        string      // detected version if available
	PackageManager string      // node only: npm/pnpm/yarn
	GradleTask     string      // gradle only: detected task
	Module         string      // go only: module name from go.mod
}

// Detect analyzes a directory and returns the project type and metadata.
// Priority: gradle+jib > gradle > angular > go > node > docker
func Detect(dir string) (DetectedProject, bool) {
	detectors := []func(string) (DetectedProject, bool){
		detectGradle, // handles both gradle and gradle+jib
		detectAngular,
		detectGo,
		detectNode,
		detectDocker,
	}
	for _, d := range detectors {
		if p, ok := d(dir); ok {
			return p, true
		}
	}
	return DetectedProject{}, false
}

// detectGradle checks for build.gradle or build.gradle.kts and then checks for Jib.
func detectGradle(dir string) (DetectedProject, bool) {
	groovy := filepath.Join(dir, "build.gradle")
	kotlin := filepath.Join(dir, "build.gradle.kts")

	var found bool
	if fileExists(groovy) || fileExists(kotlin) {
		found = true
	}
	if !found {
		return DetectedProject{}, false
	}

	p := DetectedProject{
		Name:       filepath.Base(dir),
		Type:       TypeGradle,
		Path:       dir,
		GradleTask: "build",
	}

	if isJibConfigured(dir) {
		p.Type = TypeGradleJib
		p.HasJib = true
		p.GradleTask = "jib"
	}

	return p, true
}

// detectAngular checks for angular.json presence.
func detectAngular(dir string) (DetectedProject, bool) {
	if !fileExists(filepath.Join(dir, "angular.json")) {
		return DetectedProject{}, false
	}
	return DetectedProject{
		Name: filepath.Base(dir),
		Type: TypeAngular,
		Path: dir,
	}, true
}

// detectGo checks for go.mod presence and reads the module name.
func detectGo(dir string) (DetectedProject, bool) {
	gomod := filepath.Join(dir, "go.mod")
	if !fileExists(gomod) {
		return DetectedProject{}, false
	}

	module := readGoModule(gomod)
	return DetectedProject{
		Name:   filepath.Base(dir),
		Type:   TypeGo,
		Path:   dir,
		Module: module,
	}, true
}

// detectNode checks for package.json but NOT angular.json (angular takes priority).
func detectNode(dir string) (DetectedProject, bool) {
	if !fileExists(filepath.Join(dir, "package.json")) {
		return DetectedProject{}, false
	}
	// Angular takes priority — if angular.json is present, angular detector handles it
	if fileExists(filepath.Join(dir, "angular.json")) {
		return DetectedProject{}, false
	}

	pm := detectPackageManager(dir)
	return DetectedProject{
		Name:           filepath.Base(dir),
		Type:           TypeNode,
		Path:           dir,
		PackageManager: pm,
	}, true
}

// detectDocker checks for a Dockerfile (and no other type matched before it).
func detectDocker(dir string) (DetectedProject, bool) {
	if !fileExists(filepath.Join(dir, "Dockerfile")) {
		return DetectedProject{}, false
	}
	return DetectedProject{
		Name: filepath.Base(dir),
		Type: TypeDocker,
		Path: dir,
	}, true
}

// isJibConfigured returns true if build.gradle or build.gradle.kts contains Jib plugin declaration.
func isJibConfigured(dir string) bool {
	jibMarker := "com.google.cloud.tools.jib"
	for _, name := range []string{"build.gradle", "build.gradle.kts"} {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		if strings.Contains(string(content), jibMarker) {
			return true
		}
	}
	return false
}

// fileExists returns true if the path exists and is a regular file.
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// readGoModule reads the module name from go.mod (first line: "module <name>").
func readGoModule(gomod string) string {
	content, err := os.ReadFile(gomod)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}

// detectPackageManager detects npm/pnpm/yarn from lock files present in the directory.
func detectPackageManager(dir string) string {
	switch {
	case fileExists(filepath.Join(dir, "pnpm-lock.yaml")):
		return "pnpm"
	case fileExists(filepath.Join(dir, "yarn.lock")):
		return "yarn"
	default:
		return "npm"
	}
}
