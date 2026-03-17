package registry

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/config"
)

// writeTempDockerConfig writes a docker config.json to a temp directory
// and sets DOCKER_CONFIG_PATH so readDockerConfig() uses it.
// Returns a cleanup function.
func writeTempDockerConfig(t *testing.T, cfg dockerConfigFile) (cleanup func()) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal docker config: %v", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatalf("write docker config: %v", err)
	}

	t.Setenv("DOCKER_CONFIG_PATH", path)
	return func() {} // t.Setenv handles cleanup automatically
}

// ---- hasDockerSession tests ----

func TestHasDockerSession_AuthsEntry(t *testing.T) {
	writeTempDockerConfig(t, dockerConfigFile{
		Auths: map[string]interface{}{
			"registry.example.com": map[string]string{"auth": "dXNlcjpwYXNz"},
		},
	})

	got, err := hasDockerSession("registry.example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got {
		t.Error("expected hasDockerSession to return true when auths entry exists")
	}
}

func TestHasDockerSession_CredHelpersEntry(t *testing.T) {
	writeTempDockerConfig(t, dockerConfigFile{
		Auths:       map[string]interface{}{},
		CredHelpers: map[string]string{"gcr.io": "gcloud"},
	})

	got, err := hasDockerSession("gcr.io")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got {
		t.Error("expected hasDockerSession to return true when credHelpers entry exists for registry")
	}
}

func TestHasDockerSession_GlobalCredsStore(t *testing.T) {
	writeTempDockerConfig(t, dockerConfigFile{
		Auths:      map[string]interface{}{},
		CredsStore: "osxkeychain",
	})

	got, err := hasDockerSession("any.registry.io")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got {
		t.Error("expected hasDockerSession to return true when global credsStore is configured")
	}
}

func TestHasDockerSession_EmptyConfig(t *testing.T) {
	writeTempDockerConfig(t, dockerConfigFile{
		Auths: map[string]interface{}{},
	})

	got, err := hasDockerSession("no.session.here")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got {
		t.Error("expected hasDockerSession to return false when config has no matching entries")
	}
}

func TestHasDockerSession_MissingConfigFile(t *testing.T) {
	// Point DOCKER_CONFIG_PATH to a non-existent file
	t.Setenv("DOCKER_CONFIG_PATH", filepath.Join(t.TempDir(), "nonexistent.json"))

	got, err := hasDockerSession("registry.example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got {
		t.Error("expected hasDockerSession to return false when config file is missing")
	}
}

func TestHasDockerSession_TrailingSlashNormalization(t *testing.T) {
	writeTempDockerConfig(t, dockerConfigFile{
		Auths: map[string]interface{}{
			"registry.example.com/": map[string]string{"auth": "dXNlcjpwYXNz"},
		},
	})

	// Query without trailing slash should match the entry WITH trailing slash
	got, err := hasDockerSession("registry.example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got {
		t.Error("expected trailing slash normalization to work")
	}
}

// ---- EnsureAuthenticated tests ----

func TestEnsureAuthenticated_NoCredentialsNoSession(t *testing.T) {
	// Empty config — no session
	writeTempDockerConfig(t, dockerConfigFile{
		Auths: map[string]interface{}{},
	})

	runner := &compiler.MockCommandRunner{}
	var buf strings.Builder

	err := EnsureAuthenticated(context.Background(), "registry.example.com", nil, runner, &buf)
	if err == nil {
		t.Fatal("expected error but got nil")
	}

	authErr, ok := err.(*AuthError)
	if !ok {
		t.Fatalf("expected *AuthError, got %T: %v", err, err)
	}
	if authErr.ExitCode() != 4 {
		t.Errorf("expected exit code 4, got %d", authErr.ExitCode())
	}
	if !strings.Contains(authErr.Error(), "registry.example.com") {
		t.Errorf("error message should mention the registry, got: %s", authErr.Error())
	}
	if !strings.Contains(authErr.Error(), "docker login") {
		t.Errorf("error message should suggest docker login, got: %s", authErr.Error())
	}
}

func TestEnsureAuthenticated_ExistingSession(t *testing.T) {
	writeTempDockerConfig(t, dockerConfigFile{
		Auths: map[string]interface{}{
			"registry.example.com": map[string]string{"auth": "dXNlcjpwYXNz"},
		},
	})

	runner := &compiler.MockCommandRunner{}
	var buf strings.Builder

	err := EnsureAuthenticated(context.Background(), "registry.example.com", nil, runner, &buf)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if !strings.Contains(buf.String(), "existing Docker session") {
		t.Errorf("expected output to mention existing session, got: %s", buf.String())
	}
	// No docker commands should have been run
	if len(runner.Calls) != 0 {
		t.Errorf("expected no commands to be run, got %d calls", len(runner.Calls))
	}
}

func TestEnsureAuthenticated_MissingUsernameEnv(t *testing.T) {
	writeTempDockerConfig(t, dockerConfigFile{Auths: map[string]interface{}{}})

	creds := &config.CredentialsConfig{
		UsernameEnv: "MY_REGISTRY_USER_MISSING",
		PasswordEnv: "MY_REGISTRY_PASS_MISSING",
	}
	// Ensure vars are NOT set
	t.Setenv("MY_REGISTRY_USER_MISSING", "")
	t.Setenv("MY_REGISTRY_PASS_MISSING", "")

	runner := &compiler.MockCommandRunner{}
	var buf strings.Builder

	err := EnsureAuthenticated(context.Background(), "registry.example.com", creds, runner, &buf)
	if err == nil {
		t.Fatal("expected error for missing env var")
	}
	if !strings.Contains(err.Error(), "MY_REGISTRY_USER_MISSING") {
		t.Errorf("error should mention the missing env var, got: %v", err)
	}
}

func TestEnsureAuthenticated_MissingPasswordEnv(t *testing.T) {
	writeTempDockerConfig(t, dockerConfigFile{Auths: map[string]interface{}{}})

	creds := &config.CredentialsConfig{
		UsernameEnv: "MY_REGISTRY_USER_SET",
		PasswordEnv: "MY_REGISTRY_PASS_MISSING2",
	}
	t.Setenv("MY_REGISTRY_USER_SET", "alice")
	t.Setenv("MY_REGISTRY_PASS_MISSING2", "")

	runner := &compiler.MockCommandRunner{}
	var buf strings.Builder

	err := EnsureAuthenticated(context.Background(), "registry.example.com", creds, runner, &buf)
	if err == nil {
		t.Fatal("expected error for missing password env var")
	}
	if !strings.Contains(err.Error(), "MY_REGISTRY_PASS_MISSING2") {
		t.Errorf("error should mention the missing env var, got: %v", err)
	}
}

func TestAuthError_ExitCode(t *testing.T) {
	err := &AuthError{Registry: "r", Message: "msg"}
	if err.ExitCode() != 4 {
		t.Errorf("expected exit code 4, got %d", err.ExitCode())
	}
	if err.Error() != "msg" {
		t.Errorf("expected error message 'msg', got: %s", err.Error())
	}
}
