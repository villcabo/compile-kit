package scanner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeConfig writes a compile-kit.yml in a temp dir and returns the path.
func writeConfig(t *testing.T, dir, content string) string {
	t.Helper()
	p := filepath.Join(dir, "compile-kit.yml")
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile compile-kit.yml: %v", err)
	}
	return p
}

func TestDiff_AllDetectedAlreadyExist(t *testing.T) {
	dir := t.TempDir()
	cfgPath := writeConfig(t, dir, `version: "1"
projects:
  - name: my-api
    type: go
    path: ./my-api
  - name: my-frontend
    type: angular
    path: ./my-frontend
`)

	// Create the project directories so config.Load doesn't fail on path join
	_ = os.MkdirAll(filepath.Join(dir, "my-api"), 0755)
	_ = os.MkdirAll(filepath.Join(dir, "my-frontend"), 0755)

	detected := []DetectedProject{
		{Name: "my-api", Type: TypeGo, Path: "my-api"},
		{Name: "my-frontend", Type: TypeAngular, Path: "my-frontend"},
	}

	result, err := Diff(detected, cfgPath)
	if err != nil {
		t.Fatalf("Diff() error: %v", err)
	}

	if len(result.NewProjects) != 0 {
		t.Errorf("expected 0 new projects, got %d: %v", len(result.NewProjects), result.NewProjects)
	}
	if len(result.ExistingProjects) != 2 {
		t.Errorf("expected 2 existing projects, got %d", len(result.ExistingProjects))
	}
}

func TestDiff_ReturnsOnlyTrulyNewProjects(t *testing.T) {
	dir := t.TempDir()
	cfgPath := writeConfig(t, dir, `version: "1"
projects:
  - name: my-api
    type: go
    path: ./my-api
`)
	_ = os.MkdirAll(filepath.Join(dir, "my-api"), 0755)

	detected := []DetectedProject{
		{Name: "my-api", Type: TypeGo, Path: "my-api"},
		{Name: "my-worker", Type: TypeGo, Path: "my-worker"},
	}

	result, err := Diff(detected, cfgPath)
	if err != nil {
		t.Fatalf("Diff() error: %v", err)
	}

	if len(result.NewProjects) != 1 {
		t.Fatalf("expected 1 new project, got %d", len(result.NewProjects))
	}
	if result.NewProjects[0].Name != "my-worker" {
		t.Errorf("expected new project 'my-worker', got %q", result.NewProjects[0].Name)
	}
}

func TestDiff_MissingConfigFile_AllDetectedAreNew(t *testing.T) {
	detected := []DetectedProject{
		{Name: "app-a", Type: TypeGo, Path: "app-a"},
		{Name: "app-b", Type: TypeNode, Path: "app-b"},
	}

	nonexistent := "/tmp/definitely/does/not/exist/compile-kit.yml"
	result, err := Diff(detected, nonexistent)
	if err != nil {
		t.Fatalf("Diff() error: %v", err)
	}

	if len(result.NewProjects) != 2 {
		t.Errorf("expected 2 new projects (all), got %d", len(result.NewProjects))
	}
	if len(result.ExistingProjects) != 0 {
		t.Errorf("expected 0 existing projects, got %d", len(result.ExistingProjects))
	}
}

func TestDiff_MatchesByPath(t *testing.T) {
	dir := t.TempDir()
	cfgPath := writeConfig(t, dir, `version: "1"
projects:
  - name: api
    type: go
    path: ./services/api
`)
	_ = os.MkdirAll(filepath.Join(dir, "services/api"), 0755)

	// Detected project has the same path but a different name
	detected := []DetectedProject{
		{Name: "different-name", Type: TypeGo, Path: "services/api"},
	}

	result, err := Diff(detected, cfgPath)
	if err != nil {
		t.Fatalf("Diff() error: %v", err)
	}

	// The path matches an existing project — should not be treated as new
	if len(result.NewProjects) != 0 {
		t.Errorf("expected 0 new projects (path matches), got %d", len(result.NewProjects))
	}
}

func TestGenerateProjectYAML_Go(t *testing.T) {
	p := DetectedProject{
		Name:   "my-service",
		Type:   TypeGo,
		Path:   "services/my-service",
		Module: "github.com/example/my-service",
	}

	yaml := GenerateProjectYAML(p)

	mustContain := []string{"my-service", "go", "services/my-service"}
	for _, want := range mustContain {
		if !strings.Contains(yaml, want) {
			t.Errorf("GenerateProjectYAML() output missing %q:\n%s", want, yaml)
		}
	}
}

func TestGenerateProjectYAML_Gradle(t *testing.T) {
	p := DetectedProject{
		Name:       "backend",
		Type:       TypeGradle,
		Path:       "apps/backend",
		GradleTask: "build",
	}

	yaml := GenerateProjectYAML(p)

	mustContain := []string{"backend", "gradle", "apps/backend", "build"}
	for _, want := range mustContain {
		if !strings.Contains(yaml, want) {
			t.Errorf("GenerateProjectYAML() output missing %q:\n%s", want, yaml)
		}
	}
}

func TestGenerateProjectYAML_GradleJib(t *testing.T) {
	p := DetectedProject{
		Name:       "backend",
		Type:       TypeGradleJib,
		Path:       "apps/backend",
		HasJib:     true,
		GradleTask: "jib",
	}

	yaml := GenerateProjectYAML(p)

	// Type in YAML must be "gradle" (not "gradle+jib")
	if !strings.Contains(yaml, "type: gradle") {
		t.Errorf("expected type: gradle for GradleJib, got:\n%s", yaml)
	}
	if !strings.Contains(yaml, "jib") {
		t.Errorf("expected 'jib' in build_tool for GradleJib:\n%s", yaml)
	}
}

func TestGenerateProjectYAML_Angular(t *testing.T) {
	p := DetectedProject{
		Name: "frontend",
		Type: TypeAngular,
		Path: "apps/frontend",
	}

	yaml := GenerateProjectYAML(p)

	mustContain := []string{"frontend", "angular", "apps/frontend"}
	for _, want := range mustContain {
		if !strings.Contains(yaml, want) {
			t.Errorf("GenerateProjectYAML() output missing %q:\n%s", want, yaml)
		}
	}
}

func TestGenerateProjectYAML_Node(t *testing.T) {
	p := DetectedProject{
		Name:           "web",
		Type:           TypeNode,
		Path:           "apps/web",
		PackageManager: "pnpm",
	}

	yaml := GenerateProjectYAML(p)

	mustContain := []string{"web", "node", "apps/web", "pnpm", "build"}
	for _, want := range mustContain {
		if !strings.Contains(yaml, want) {
			t.Errorf("GenerateProjectYAML() output missing %q:\n%s", want, yaml)
		}
	}
}

func TestGenerateProjectYAML_Docker(t *testing.T) {
	p := DetectedProject{
		Name: "my-image",
		Type: TypeDocker,
		Path: "infra/my-image",
	}

	yaml := GenerateProjectYAML(p)

	mustContain := []string{"my-image", "docker", "infra/my-image"}
	for _, want := range mustContain {
		if !strings.Contains(yaml, want) {
			t.Errorf("GenerateProjectYAML() output missing %q:\n%s", want, yaml)
		}
	}
}

func TestCreateNewConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "compile-kit.yml")

	projects := []DetectedProject{
		{Name: "api", Type: TypeGo, Path: "services/api", Module: "example.com/api"},
		{Name: "frontend", Type: TypeAngular, Path: "apps/frontend"},
	}

	if err := CreateNewConfig(cfgPath, projects); err != nil {
		t.Fatalf("CreateNewConfig() error: %v", err)
	}

	b, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("reading created config: %v", err)
	}

	content := string(b)
	mustContain := []string{"version:", "projects:", "api", "frontend", "go", "angular"}
	for _, want := range mustContain {
		if !strings.Contains(content, want) {
			t.Errorf("created config missing %q:\n%s", want, content)
		}
	}
}

func TestAppendProjectsToConfig_CreatesNewFileIfMissing(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "compile-kit.yml")

	projects := []DetectedProject{
		{Name: "api", Type: TypeGo, Path: "api"},
	}

	if err := AppendProjectsToConfig(cfgPath, projects, nil); err != nil {
		t.Fatalf("AppendProjectsToConfig() error: %v", err)
	}

	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected config file to be created: %v", err)
	}
}
