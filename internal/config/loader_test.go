package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_ValidConfig(t *testing.T) {
	cfg, err := Load(filepath.Join("testdata", "valid_workspace.yml"))
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if cfg.Version != "1" {
		t.Errorf("expected version '1', got %q", cfg.Version)
	}

	if cfg.Settings.Parallel != true {
		t.Error("expected settings.parallel to be true")
	}

	if cfg.Settings.MaxConcurrency != 4 {
		t.Errorf("expected maxConcurrency 4, got %d", cfg.Settings.MaxConcurrency)
	}

	if len(cfg.Projects) != 4 {
		t.Errorf("expected 4 projects, got %d", len(cfg.Projects))
	}

	if cfg.Projects[0].Name != "my-api" {
		t.Errorf("expected first project name 'my-api', got %q", cfg.Projects[0].Name)
	}

	if cfg.Projects[0].Type != "gradle" {
		t.Errorf("expected first project type 'gradle', got %q", cfg.Projects[0].Type)
	}
}

func TestLoad_MissingRequiredName(t *testing.T) {
	_, err := Load(filepath.Join("testdata", "missing_name.yml"))
	if err == nil {
		t.Fatal("expected validation error for missing name, got nil")
	}
}

func TestLoad_InvalidTypeEnum(t *testing.T) {
	_, err := Load(filepath.Join("testdata", "invalid_type.yml"))
	if err == nil {
		t.Fatal("expected validation error for invalid type enum, got nil")
	}
}

func TestLoad_EnvVarExpansion_Success(t *testing.T) {
	expectedURL := "https://myregistry.example.com"
	t.Setenv("REGISTRY_URL", expectedURL)

	cfg, err := Load(filepath.Join("testdata", "with_env_var.yml"))
	if err != nil {
		t.Fatalf("expected no error with env var set, got: %v", err)
	}

	reg, ok := cfg.Registries["prod"]
	if !ok {
		t.Fatal("expected 'prod' registry in config")
	}

	if reg.URL != expectedURL {
		t.Errorf("expected URL %q after expansion, got %q", expectedURL, reg.URL)
	}
}

func TestLoad_EnvVarExpansion_Missing(t *testing.T) {
	// Ensure the env var is definitely unset
	os.Unsetenv("REGISTRY_URL")

	_, err := Load(filepath.Join("testdata", "with_env_var.yml"))
	if err == nil {
		t.Fatal("expected error when env var is unset, got nil")
	}
}

func TestLoad_DefaultMaxConcurrency(t *testing.T) {
	// Create a minimal config without maxConcurrency
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "compile-kit.yml")
	content := `version: "1"
projects:
  - name: myapp
    type: go
    path: ./cmd/app
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if cfg.Settings.MaxConcurrency <= 0 {
		t.Errorf("expected positive default maxConcurrency, got %d", cfg.Settings.MaxConcurrency)
	}
}

func TestLoad_DefaultOutputFormat(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "compile-kit.yml")
	content := `version: "1"
projects:
  - name: myapp
    type: go
    path: ./cmd/app
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if cfg.Settings.OutputFormat != "text" {
		t.Errorf("expected default outputFormat 'text', got %q", cfg.Settings.OutputFormat)
	}
}

func TestLoad_InvalidOutputFormat(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "compile-kit.yml")
	content := `version: "1"
settings:
  outputFormat: xml
projects:
  - name: myapp
    type: go
    path: ./cmd/app
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(cfgPath)
	if err == nil {
		t.Fatal("expected validation error for invalid outputFormat, got nil")
	}
}

func TestLoad_ProjectPathResolvedRelativeToConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "compile-kit.yml")
	content := `version: "1"
projects:
  - name: myapp
    type: go
    path: ./services/myapp
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	expectedPath := filepath.Join(dir, "services", "myapp")
	if cfg.Projects[0].Path != expectedPath {
		t.Errorf("expected resolved path %q, got %q", expectedPath, cfg.Projects[0].Path)
	}
}

func TestExpandStr(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		envVars     map[string]string
		expected    string
		expectError bool
	}{
		{
			name:     "no substitution needed",
			input:    "plain string",
			expected: "plain string",
		},
		{
			name:     "single var expansion",
			input:    "https://${REGISTRY_HOST}/images",
			envVars:  map[string]string{"REGISTRY_HOST": "registry.example.com"},
			expected: "https://registry.example.com/images",
		},
		{
			name:     "multiple vars expansion",
			input:    "${USER}:${PASS}@${HOST}",
			envVars:  map[string]string{"USER": "admin", "PASS": "secret", "HOST": "db.local"},
			expected: "admin:secret@db.local",
		},
		{
			name:        "unset var returns error",
			input:       "url: ${MISSING_VAR}",
			expectError: true,
		},
		{
			name:     "bare dollar not expanded",
			input:    "price is $100",
			expected: "price is $100",
		},
		{
			name:     "empty input",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set env vars for this test
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}

			result, err := expandStr(tt.input)
			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestRedactSecrets(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		input    string
		expected string
	}{
		{
			name:     "redacts password",
			envVars:  map[string]string{"DB_PASSWORD": "mysecretpassword"},
			input:    "connecting with password mysecretpassword",
			expected: "connecting with password [REDACTED]",
		},
		{
			name:     "redacts token",
			envVars:  map[string]string{"API_TOKEN": "tok_abcdef123"},
			input:    "using token tok_abcdef123 for auth",
			expected: "using token [REDACTED] for auth",
		},
		{
			name:     "redacts secret",
			envVars:  map[string]string{"JWT_SECRET": "supersecret"},
			input:    "jwt secret is supersecret",
			expected: "jwt secret is [REDACTED]",
		},
		{
			name:     "redacts key",
			envVars:  map[string]string{"SIGNING_KEY": "mykey123"},
			input:    "signing with mykey123",
			expected: "signing with [REDACTED]",
		},
		{
			name:     "does not redact non-secret vars",
			envVars:  map[string]string{"APP_NAME": "compile-kit"},
			input:    "app is compile-kit",
			expected: "app is compile-kit",
		},
		{
			name:     "no env vars",
			input:    "normal log line",
			expected: "normal log line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}

			result := RedactSecrets(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}
