package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFile is a helper for creating files in tests.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
}

func TestWalk_DetectsAllProjectTypes(t *testing.T) {
	root := t.TempDir()

	// Create one project of each supported type
	writeFile(t, filepath.Join(root, "go-app/go.mod"), "module example.com/go-app\n\ngo 1.22\n")
	writeFile(t, filepath.Join(root, "angular-app/angular.json"), `{"version":1}`)
	writeFile(t, filepath.Join(root, "gradle-app/build.gradle"), "apply plugin: 'java'")
	writeFile(t, filepath.Join(root, "node-app/package.json"), `{"name":"node-app"}`)
	writeFile(t, filepath.Join(root, "docker-app/Dockerfile"), "FROM alpine\n")

	projects, err := Walk(WalkOptions{Root: root, MaxDepth: 5})
	if err != nil {
		t.Fatalf("Walk() error: %v", err)
	}

	byName := make(map[string]DetectedProject)
	for _, p := range projects {
		byName[p.Name] = p
	}

	tests := []struct {
		name     string
		wantType ProjectType
	}{
		{"go-app", TypeGo},
		{"angular-app", TypeAngular},
		{"gradle-app", TypeGradle},
		{"node-app", TypeNode},
		{"docker-app", TypeDocker},
	}
	for _, tc := range tests {
		p, ok := byName[tc.name]
		if !ok {
			t.Errorf("project %q not detected", tc.name)
			continue
		}
		if p.Type != tc.wantType {
			t.Errorf("project %q: type = %q, want %q", tc.name, p.Type, tc.wantType)
		}
	}
}

func TestWalk_RespectsMaxDepth(t *testing.T) {
	root := t.TempDir()

	// Depth-1 project — should be found at MaxDepth=1
	writeFile(t, filepath.Join(root, "shallow/go.mod"), "module example.com/shallow\n\ngo 1.22\n")
	// Depth-2 project — should NOT be found at MaxDepth=1
	writeFile(t, filepath.Join(root, "a/deep/go.mod"), "module example.com/deep\n\ngo 1.22\n")

	projects, err := Walk(WalkOptions{Root: root, MaxDepth: 1})
	if err != nil {
		t.Fatalf("Walk() error: %v", err)
	}

	for _, p := range projects {
		if p.Name == "deep" {
			t.Errorf("deep project should not have been found at MaxDepth=1")
		}
	}

	found := false
	for _, p := range projects {
		if p.Name == "shallow" {
			found = true
		}
	}
	if !found {
		t.Errorf("shallow project (depth 1) should have been found")
	}
}

func TestWalk_SkipsNodeModulesAndGit(t *testing.T) {
	root := t.TempDir()

	// This project should be found
	writeFile(t, filepath.Join(root, "real-app/go.mod"), "module example.com/real\n\ngo 1.22\n")

	// These should be skipped
	writeFile(t, filepath.Join(root, "node_modules/secret-app/go.mod"), "module example.com/secret\n\ngo 1.22\n")
	writeFile(t, filepath.Join(root, ".git/hooks/go.mod"), "module example.com/git\n\ngo 1.22\n")
	writeFile(t, filepath.Join(root, "vendor/lib/go.mod"), "module example.com/vendor\n\ngo 1.22\n")

	projects, err := Walk(WalkOptions{Root: root, MaxDepth: 5})
	if err != nil {
		t.Fatalf("Walk() error: %v", err)
	}

	for _, p := range projects {
		switch p.Name {
		case "secret-app", "hooks", "lib":
			t.Errorf("project %q inside a skipped dir should not be detected", p.Name)
		}
	}

	found := false
	for _, p := range projects {
		if p.Name == "real-app" {
			found = true
		}
	}
	if !found {
		t.Errorf("real-app should have been detected")
	}
}

func TestWalk_StopsRecursingIntoDetectedProject(t *testing.T) {
	root := t.TempDir()

	// Parent project
	writeFile(t, filepath.Join(root, "parent/go.mod"), "module example.com/parent\n\ngo 1.22\n")
	// Sub-project inside parent — should NOT be detected because walker stops at parent
	writeFile(t, filepath.Join(root, "parent/sub/go.mod"), "module example.com/sub\n\ngo 1.22\n")

	projects, err := Walk(WalkOptions{Root: root, MaxDepth: 5})
	if err != nil {
		t.Fatalf("Walk() error: %v", err)
	}

	for _, p := range projects {
		if p.Name == "sub" {
			t.Errorf("sub-project inside a detected project should not be walked")
		}
	}

	found := false
	for _, p := range projects {
		if p.Name == "parent" {
			found = true
		}
	}
	if !found {
		t.Errorf("parent project should have been detected")
	}
}

func TestWalk_DefaultMaxDepth(t *testing.T) {
	root := t.TempDir()

	// A project at depth 3 — should be found with default MaxDepth=5
	writeFile(t, filepath.Join(root, "a/b/c/go.mod"), "module example.com/c\n\ngo 1.22\n")

	projects, err := Walk(WalkOptions{Root: root}) // MaxDepth = 0 → defaults to 5
	if err != nil {
		t.Fatalf("Walk() error: %v", err)
	}

	found := false
	for _, p := range projects {
		if p.Name == "c" {
			found = true
		}
	}
	if !found {
		t.Errorf("project at depth 3 should be found with default MaxDepth=5")
	}
}

func TestWalk_ExcludeOption(t *testing.T) {
	root := t.TempDir()

	writeFile(t, filepath.Join(root, "real/go.mod"), "module example.com/real\n\ngo 1.22\n")
	writeFile(t, filepath.Join(root, "excluded-dir/go.mod"), "module example.com/excluded\n\ngo 1.22\n")

	projects, err := Walk(WalkOptions{
		Root:     root,
		MaxDepth: 5,
		Exclude:  []string{"excluded-dir"},
	})
	if err != nil {
		t.Fatalf("Walk() error: %v", err)
	}

	for _, p := range projects {
		if p.Name == "excluded" {
			t.Errorf("project in excluded dir should not be detected")
		}
	}
}
