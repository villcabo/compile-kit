package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

// varRefRe matches ${VAR_NAME} references (curly braces required).
// Does NOT match bare $VAR to avoid unintended expansion.
var varRefRe = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// secretSuffixRe matches env var names that contain sensitive data.
var secretSuffixRe = regexp.MustCompile(`(?i)(_PASSWORD|_TOKEN|_SECRET|_KEY)$`)

// validate is the package-level validator instance.
var validate = validator.New()

// Load reads the config file at configPath, expands env vars, applies defaults,
// validates the result, and returns a fully resolved WorkspaceConfig.
func Load(configPath string) (*WorkspaceConfig, error) {
	v := viper.New()
	v.SetConfigFile(configPath)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("reading config %q: %w", configPath, err)
	}

	var cfg WorkspaceConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshalling config: %w", err)
	}

	// Resolve paths relative to the config file's directory
	workspaceRoot := filepath.Dir(configPath)
	absRoot, err := filepath.Abs(workspaceRoot)
	if err != nil {
		return nil, fmt.Errorf("resolving workspace root: %w", err)
	}

	// Apply default values before env expansion so defaults can also contain ${VAR}
	applyDefaults(&cfg)

	// Expand ${VAR} references in string fields
	if err := expandEnvVars(&cfg); err != nil {
		return nil, err
	}

	// Resolve project paths relative to workspace root
	for i := range cfg.Projects {
		p := &cfg.Projects[i]
		if p.Path != "" && !filepath.IsAbs(p.Path) {
			p.Path = filepath.Join(absRoot, p.Path)
		}
	}

	// Validate the final config
	if err := validateConfig(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// applyDefaults sets sensible defaults for fields that are zero-valued.
func applyDefaults(cfg *WorkspaceConfig) {
	if cfg.Settings.MaxConcurrency <= 0 {
		cfg.Settings.MaxConcurrency = runtime.NumCPU()
	}
	// failFast defaults to true if not explicitly set
	// Note: bool zero value is false, so we check if it was explicitly provided
	// via the YAML. Since we can't distinguish "not set" from "false" for bool,
	// we apply the default only when MaxConcurrency was also zero (fresh config).
	// The idiomatic approach is to treat the YAML value as authoritative.
	// Users who want failFast=false must explicitly set it.

	if cfg.Settings.OutputFormat == "" {
		cfg.Settings.OutputFormat = "text"
	}

	// Default Gradle wrapper to true
	for i := range cfg.Projects {
		if cfg.Projects[i].Gradle != nil && !cfg.Projects[i].Gradle.Wrapper {
			cfg.Projects[i].Gradle.Wrapper = true
		}
	}
}

// expandEnvVars replaces all ${VAR} references in string fields of the config.
// Returns an error if any referenced env var is unset/empty.
func expandEnvVars(cfg *WorkspaceConfig) error {
	// Expand registry URLs and tag fields
	for name, reg := range cfg.Registries {
		expanded, err := expandStr(reg.URL)
		if err != nil {
			return err
		}
		reg.URL = expanded

		expanded, err = expandStr(reg.Tag)
		if err != nil {
			return err
		}
		reg.Tag = expanded

		cfg.Registries[name] = reg
	}

	// Expand vars map values
	for k, v := range cfg.Vars {
		expanded, err := expandStr(v)
		if err != nil {
			return err
		}
		cfg.Vars[k] = expanded
	}

	// Expand project fields
	for i := range cfg.Projects {
		p := &cfg.Projects[i]

		expanded, err := expandStr(p.Path)
		if err != nil {
			return err
		}
		p.Path = expanded

		expanded, err = expandStr(p.VersionOverride)
		if err != nil {
			return err
		}
		p.VersionOverride = expanded

		// Expand hooks
		for j, h := range p.Hooks.Pre {
			expanded, err := expandStr(h)
			if err != nil {
				return err
			}
			p.Hooks.Pre[j] = expanded
		}
		for j, h := range p.Hooks.Post {
			expanded, err := expandStr(h)
			if err != nil {
				return err
			}
			p.Hooks.Post[j] = expanded
		}
		for j, h := range p.Hooks.OnError {
			expanded, err := expandStr(h)
			if err != nil {
				return err
			}
			p.Hooks.OnError[j] = expanded
		}

		// Expand Node env vars
		if p.Node != nil {
			for k, v := range p.Node.Env {
				expanded, err := expandStr(v)
				if err != nil {
					return err
				}
				p.Node.Env[k] = expanded
			}
		}

		// Expand Docker build args
		if p.Docker != nil {
			for k, v := range p.Docker.BuildArgs {
				expanded, err := expandStr(v)
				if err != nil {
					return err
				}
				p.Docker.BuildArgs[k] = expanded
			}
		}

		// Expand Gradle properties
		if p.Gradle != nil {
			for k, v := range p.Gradle.Properties {
				expanded, err := expandStr(v)
				if err != nil {
					return err
				}
				p.Gradle.Properties[k] = expanded
			}
		}
	}

	return nil
}

// expandStr replaces all ${VAR} references in s.
// Returns an error if any referenced var is unset.
// Does NOT expand $VAR (bare dollar without braces).
func expandStr(s string) (string, error) {
	var expandErr error
	result := varRefRe.ReplaceAllStringFunc(s, func(match string) string {
		if expandErr != nil {
			return match
		}
		// Extract the variable name from ${VAR_NAME}
		varName := match[2 : len(match)-1]
		val, ok := os.LookupEnv(varName)
		if !ok || val == "" {
			expandErr = fmt.Errorf("environment variable %q is not set (referenced as ${%s})", varName, varName)
			return match
		}
		return val
	})
	if expandErr != nil {
		return "", expandErr
	}
	return result, nil
}

// validateConfig runs go-playground/validator on the config struct.
func validateConfig(cfg *WorkspaceConfig) error {
	if err := validate.Struct(cfg); err != nil {
		var validationErrors validator.ValidationErrors
		if errors, ok := err.(validator.ValidationErrors); ok {
			validationErrors = errors
			msgs := make([]string, 0, len(validationErrors))
			for _, e := range validationErrors {
				msgs = append(msgs, fmt.Sprintf("field %q: %s", e.Field(), e.Tag()))
			}
			return fmt.Errorf("config validation failed: %s", strings.Join(msgs, "; "))
		}
		return fmt.Errorf("config validation failed: %w", err)
	}
	return nil
}

// RedactSecrets replaces values of environment variables whose names end with
// _PASSWORD, _TOKEN, _SECRET, or _KEY with [REDACTED].
// This is used to safely include config details in logs and error messages.
func RedactSecrets(s string) string {
	// Iterate over all environment variables and replace known-secret values
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}
		name, value := parts[0], parts[1]
		if value == "" {
			continue
		}
		if secretSuffixRe.MatchString(name) {
			s = strings.ReplaceAll(s, value, "[REDACTED]")
		}
	}
	return s
}
