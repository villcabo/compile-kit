package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetect(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(dir string) error
		wantOk   bool
		wantType ProjectType
		wantJib  bool
		wantMod  string
		wantPM   string
		wantTask string
	}{
		{
			name: "gradle detection with build.gradle",
			setup: func(dir string) error {
				return os.WriteFile(filepath.Join(dir, "build.gradle"), []byte(`apply plugin: 'java'`), 0644)
			},
			wantOk:   true,
			wantType: TypeGradle,
			wantJib:  false,
			wantTask: "build",
		},
		{
			name: "gradle+jib detection (build.gradle with jib plugin string)",
			setup: func(dir string) error {
				content := `plugins {
    id 'com.google.cloud.tools.jib' version '3.3.1'
}
`
				return os.WriteFile(filepath.Join(dir, "build.gradle"), []byte(content), 0644)
			},
			wantOk:   true,
			wantType: TypeGradleJib,
			wantJib:  true,
			wantTask: "jib",
		},
		{
			name: "gradle+jib detection (build.gradle.kts with jib plugin)",
			setup: func(dir string) error {
				content := `plugins {
    id("com.google.cloud.tools.jib") version "3.3.1"
}
`
				return os.WriteFile(filepath.Join(dir, "build.gradle.kts"), []byte(content), 0644)
			},
			wantOk:   true,
			wantType: TypeGradleJib,
			wantJib:  true,
			wantTask: "jib",
		},
		{
			name: "angular detection with angular.json",
			setup: func(dir string) error {
				return os.WriteFile(filepath.Join(dir, "angular.json"), []byte(`{"version": 1}`), 0644)
			},
			wantOk:   true,
			wantType: TypeAngular,
		},
		{
			name: "go detection with go.mod",
			setup: func(dir string) error {
				content := "module github.com/example/myapp\n\ngo 1.22\n"
				return os.WriteFile(filepath.Join(dir, "go.mod"), []byte(content), 0644)
			},
			wantOk:   true,
			wantType: TypeGo,
			wantMod:  "github.com/example/myapp",
		},
		{
			name: "node detection with package.json (no angular.json)",
			setup: func(dir string) error {
				return os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"my-app"}`), 0644)
			},
			wantOk:   true,
			wantType: TypeNode,
			wantPM:   "npm",
		},
		{
			name: "node with pnpm lock file",
			setup: func(dir string) error {
				if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{}`), 0644); err != nil {
					return err
				}
				return os.WriteFile(filepath.Join(dir, "pnpm-lock.yaml"), []byte(""), 0644)
			},
			wantOk:   true,
			wantType: TypeNode,
			wantPM:   "pnpm",
		},
		{
			name: "node with yarn.lock",
			setup: func(dir string) error {
				if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{}`), 0644); err != nil {
					return err
				}
				return os.WriteFile(filepath.Join(dir, "yarn.lock"), []byte(""), 0644)
			},
			wantOk:   true,
			wantType: TypeNode,
			wantPM:   "yarn",
		},
		{
			name: "docker detection with Dockerfile only",
			setup: func(dir string) error {
				return os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM alpine\n"), 0644)
			},
			wantOk:   true,
			wantType: TypeDocker,
		},
		{
			name:   "no detection for empty directory",
			setup:  func(dir string) error { return nil },
			wantOk: false,
		},
		{
			name: "priority: angular wins over node when both angular.json and package.json present",
			setup: func(dir string) error {
				if err := os.WriteFile(filepath.Join(dir, "angular.json"), []byte(`{"version":1}`), 0644); err != nil {
					return err
				}
				return os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"ng-app"}`), 0644)
			},
			wantOk:   true,
			wantType: TypeAngular,
		},
		{
			name: "priority: gradle wins over docker when both build.gradle and Dockerfile present",
			setup: func(dir string) error {
				if err := os.WriteFile(filepath.Join(dir, "build.gradle"), []byte("apply plugin: 'java'"), 0644); err != nil {
					return err
				}
				return os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM openjdk:17"), 0644)
			},
			wantOk:   true,
			wantType: TypeGradle,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := tc.setup(dir); err != nil {
				t.Fatalf("setup failed: %v", err)
			}

			got, ok := Detect(dir)

			if ok != tc.wantOk {
				t.Errorf("Detect() ok = %v, want %v", ok, tc.wantOk)
				return
			}
			if !tc.wantOk {
				return
			}

			if got.Type != tc.wantType {
				t.Errorf("Type = %q, want %q", got.Type, tc.wantType)
			}
			if got.HasJib != tc.wantJib {
				t.Errorf("HasJib = %v, want %v", got.HasJib, tc.wantJib)
			}
			if tc.wantMod != "" && got.Module != tc.wantMod {
				t.Errorf("Module = %q, want %q", got.Module, tc.wantMod)
			}
			if tc.wantPM != "" && got.PackageManager != tc.wantPM {
				t.Errorf("PackageManager = %q, want %q", got.PackageManager, tc.wantPM)
			}
			if tc.wantTask != "" && got.GradleTask != tc.wantTask {
				t.Errorf("GradleTask = %q, want %q", got.GradleTask, tc.wantTask)
			}
			if got.Name == "" {
				t.Errorf("Name must not be empty")
			}
		})
	}
}
