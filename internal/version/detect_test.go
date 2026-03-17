package version

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFile is a helper that creates a file with given content inside dir.
func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("writeFile %s: %v", name, err)
	}
}

func TestDetectGradle_GroovyDSL(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "double quotes with equals",
			content: `version = "1.2.3"`,
			want:    "1.2.3",
		},
		{
			name:    "single quotes with equals",
			content: `version = '2.0.0'`,
			want:    "2.0.0",
		},
		{
			name:    "double quotes without equals",
			content: `version "3.4.5"`,
			want:    "3.4.5",
		},
		{
			name:    "single quotes without equals",
			content: `version '0.9.1-SNAPSHOT'`,
			want:    "0.9.1-SNAPSHOT",
		},
		{
			name: "with surrounding lines",
			content: `
plugins {
    id 'java'
}

group = 'com.example'
version = '1.0.0'
`,
			want: "1.0.0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "build.gradle", tc.content)

			got, err := detectGradle(dir)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDetectGradle_KotlinDSL(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "simple version",
			content: `version = "1.5.0"`,
			want:    "1.5.0",
		},
		{
			name:    "version with pre-release",
			content: `version = "2.0.0-beta.1"`,
			want:    "2.0.0-beta.1",
		},
		{
			name: "with surrounding context",
			content: `
plugins {
    kotlin("jvm") version "1.9.0"
}

group = "com.example"
version = "1.2.3"
`,
			want: "1.2.3",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "build.gradle.kts", tc.content)

			got, err := detectGradle(dir)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDetectGradle_PropertiesFallback(t *testing.T) {
	dir := t.TempDir()
	// No build.gradle or build.gradle.kts — only gradle.properties
	writeFile(t, dir, "gradle.properties", `
# Project properties
group=com.example
version=1.0.5
description=My app
`)

	got, err := detectGradle(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1.0.5" {
		t.Errorf("got %q, want %q", got, "1.0.5")
	}
}

func TestDetectGradle_KtsPreferredOverGroovy(t *testing.T) {
	dir := t.TempDir()
	// Both files present — KTS should win
	writeFile(t, dir, "build.gradle.kts", `version = "2.0.0"`)
	writeFile(t, dir, "build.gradle", `version = "1.0.0"`)

	got, err := detectGradle(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2.0.0" {
		t.Errorf("expected KTS version 2.0.0, got %q", got)
	}
}

func TestDetectAngular_PackageJSON(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "standard package.json",
			content: `{"name": "my-app", "version": "1.0.0"}`,
			want:    "1.0.0",
		},
		{
			name:    "pre-release version",
			content: `{"version": "2.1.0-beta.3", "name": "app"}`,
			want:    "2.1.0-beta.3",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "package.json", tc.content)

			got, err := detectAngular(dir)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDetectNode_PackageJSON(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"name": "my-node-app", "version": "3.2.1"}`)

	got, err := detectNode(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3.2.1" {
		t.Errorf("got %q, want %q", got, "3.2.1")
	}
}

func TestDetectGo_VersionGo(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "const Version",
			content: `package main\n\nconst Version = "1.2.3"`,
			want:    "1.2.3",
		},
		{
			name:    "var Version",
			content: "package version\n\nvar Version = \"0.5.0\"",
			want:    "0.5.0",
		},
		{
			name:    "const Version with type",
			content: "package version\n\nconst Version string = \"2.0.0\"",
			want:    "2.0.0",
		},
		{
			name:    "var Version with type",
			content: "package version\n\nvar Version string = \"1.9.0-rc1\"",
			want:    "1.9.0-rc1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "version.go", tc.content)

			got, err := detectGo(dir)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDetectGo_FallbackToDevWhenNoVersionGo(t *testing.T) {
	dir := t.TempDir()
	// No version.go, not a git repo → Detect() should return "0.0.0-dev"

	got, err := Detect("go", dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "0.0.0-dev" {
		t.Errorf("got %q, want %q", got, "0.0.0-dev")
	}
}

func TestDetect_UnknownType_FallsBackToDev(t *testing.T) {
	dir := t.TempDir()
	// docker type in a dir with no git → 0.0.0-dev
	got, err := Detect("docker", dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "0.0.0-dev" {
		t.Errorf("got %q, want %q", got, "0.0.0-dev")
	}
}
