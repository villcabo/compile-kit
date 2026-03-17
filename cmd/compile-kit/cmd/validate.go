package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/compile-kit/compile-kit/internal/config"
)

var checkDeps bool

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate compile-kit.yml without building",
	Long:  `Validate loads and parses compile-kit.yml, checking for schema errors and cross-field constraints.`,
	RunE:  runValidate,
}

func init() {
	validateCmd.Flags().BoolVar(&checkDeps, "check-dependencies", false, "Verify required build tool binaries are available")
}

// requiredBinaries maps project type → binary name.
var requiredBinaries = map[string]string{
	"gradle":  "gradle", // or ./gradlew — checked separately
	"angular": "ng",
	"go":      "go",
	"node":    "npm",
	"docker":  "docker",
}

func runValidate(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(configFile)
	if err != nil {
		return &ExitError{Code: ExitCodeConfig, Err: fmt.Errorf("config validation failed: %w", err)}
	}

	fmt.Fprintf(os.Stdout, "✓  Config is valid (%d project(s) configured)\n", len(cfg.Projects))

	if checkDeps {
		if err := checkDependencies(cfg); err != nil {
			return err
		}
	}

	if verbose {
		b, _ := json.MarshalIndent(cfg, "", "  ")
		fmt.Printf("\n--- Resolved Config ---\n%s\n", string(b))
	}

	return nil
}

// checkDependencies verifies the required build tool binaries exist for each project type.
func checkDependencies(cfg *config.WorkspaceConfig) error {
	// Collect unique types
	required := make(map[string]bool)
	for _, p := range cfg.Projects {
		required[p.Type] = true
	}

	var missing []string
	for ptype := range required {
		bin, ok := requiredBinaries[ptype]
		if !ok {
			continue
		}

		// Gradle: prefer ./gradlew in the project directory
		if ptype == "gradle" {
			// Check for any gradlew in project paths
			hasWrapper := false
			for _, p := range cfg.Projects {
				if p.Type == "gradle" {
					gradlew := p.Path + "/gradlew"
					if _, err := os.Stat(gradlew); err == nil {
						hasWrapper = true
						break
					}
				}
			}
			if hasWrapper {
				fmt.Fprintf(os.Stdout, "✓  gradle   (using ./gradlew wrapper)\n")
				continue
			}
		}

		_, err := exec.LookPath(bin)
		if err != nil {
			missing = append(missing, fmt.Sprintf("%s (%s not found in PATH)", ptype, bin))
			fmt.Fprintf(os.Stdout, "✗  %-10s  %s not found in PATH\n", ptype, bin)
		} else {
			fmt.Fprintf(os.Stdout, "✓  %-10s  %s\n", ptype, bin)
		}
	}

	if len(missing) > 0 {
		return &ExitError{
			Code: ExitCodeDependency,
			Err:  fmt.Errorf("missing required binaries: %v", missing),
		}
	}

	fmt.Fprintf(os.Stdout, "✓  All dependencies found\n")
	return nil
}
