package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/compile-kit/compile-kit/internal/compiler"
	"github.com/compile-kit/compile-kit/internal/config"
)

// dockerConfigFile represents the minimal structure of ~/.docker/config.json
type dockerConfigFile struct {
	Auths       map[string]interface{} `json:"auths"`
	CredsStore  string                 `json:"credsStore"`
	CredHelpers map[string]string      `json:"credHelpers"`
}

// dockerConfigPath returns the path to the docker config file.
// Can be overridden in tests via DOCKER_CONFIG_PATH env var.
func dockerConfigPath() string {
	if override := os.Getenv("DOCKER_CONFIG_PATH"); override != "" {
		return override
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".docker", "config.json")
}

// AuthError is returned when authentication cannot be established.
// It carries exit code 4 semantics.
type AuthError struct {
	Registry string
	Message  string
}

func (e *AuthError) Error() string {
	return e.Message
}

// ExitCode returns the exit code for this error type (4 for auth failures).
func (e *AuthError) ExitCode() int {
	return 4
}

// EnsureAuthenticated implements the 3-step auth flow:
//  1. If credentials configured → docker login
//  2. Else if ~/.docker/config.json has entry for registry → use existing session
//  3. Else → return error with clear instructions
func EnsureAuthenticated(ctx context.Context, registryURL string, creds *config.CredentialsConfig, runner compiler.CommandRunner, out io.Writer) error {
	// Step 1: explicit credentials configured
	if creds != nil && creds.UsernameEnv != "" && creds.PasswordEnv != "" {
		username := os.Getenv(creds.UsernameEnv)
		password := os.Getenv(creds.PasswordEnv)

		if username == "" {
			return fmt.Errorf("credential env var %q is not set", creds.UsernameEnv)
		}
		if password == "" {
			return fmt.Errorf("credential env var %q is not set", creds.PasswordEnv)
		}

		return loginWithCredentials(ctx, registryURL, username, password, out)
	}

	// Step 2: check for an existing docker session
	hasSession, err := hasDockerSession(registryURL)
	if err != nil {
		// Log the error but continue to the "no session" error path
		fmt.Fprintf(out, "[auth] warning: could not read docker config: %v\n", err)
	}

	if hasSession {
		fmt.Fprintf(out, "[auth] using existing Docker session for %s\n", registryURL)
		return nil
	}

	// Step 3: no credentials, no session → fail with instructions
	return &AuthError{
		Registry: registryURL,
		Message: fmt.Sprintf(
			"no credentials configured and no active Docker session found for %s\n\nTo fix, either:\n  1. Set username_env and password_env in compile-kit.yml under registries.{env}.credentials\n  2. Run: docker login %s",
			registryURL, registryURL,
		),
	}
}

// loginWithCredentials performs docker login by piping the password via stdin.
// We use os/exec directly instead of runner because piping stdin requires
// direct exec.Cmd.Stdin access, which the CommandRunner interface doesn't expose.
// This is the one deliberate bypass of CommandRunner — stdin pipe for --password-stdin
// cannot be expressed through the Run() interface without significant complexity.
func loginWithCredentials(ctx context.Context, registryURL, username, password string, out io.Writer) error {
	cmd := exec.CommandContext(ctx, "docker", "login", registryURL, "-u", username, "--password-stdin")
	cmd.Stdin = strings.NewReader(password)
	cmd.Stdout = out
	cmd.Stderr = out

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker login failed for %s: %w", registryURL, err)
	}

	fmt.Fprintf(out, "[auth] logged in to %s\n", registryURL)
	return nil
}

// hasDockerSession returns true if ~/.docker/config.json has an auth entry for the registry.
// Also returns true if credsStore or credHelpers[registry] is configured (credential helper present).
func hasDockerSession(registryURL string) (bool, error) {
	cfg, err := readDockerConfig()
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	// Normalize: strip trailing slashes for comparison
	target := strings.TrimRight(registryURL, "/")

	// Check auths map for a matching entry
	for key := range cfg.Auths {
		if strings.TrimRight(key, "/") == target {
			return true, nil
		}
	}

	// Check per-registry credential helpers
	for key := range cfg.CredHelpers {
		if strings.TrimRight(key, "/") == target {
			return true, nil
		}
	}

	// Check global credsStore: if set, Docker manages credentials externally.
	// We trust the external helper is configured correctly and return true.
	if cfg.CredsStore != "" {
		return true, nil
	}

	return false, nil
}

// readDockerConfig reads and parses the docker config file.
func readDockerConfig() (*dockerConfigFile, error) {
	path := dockerConfigPath()
	if path == "" {
		return nil, fmt.Errorf("could not determine docker config path")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg dockerConfigFile
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing docker config.json: %w", err)
	}
	return &cfg, nil
}
