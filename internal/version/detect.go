package version

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/compile-kit/compile-kit/internal/gitinfo"
)

// Gradle version patterns:
// Groovy DSL: version '1.2.3' or version "1.2.3" or version = '1.2.3'
var gradleGroovyVersionRe = regexp.MustCompile(`(?m)^\s*version\s*[=]?\s*['"]([0-9][^'"]+)['"]`)

// Kotlin DSL: version = "1.2.3"
var gradleKotlinVersionRe = regexp.MustCompile(`(?m)^\s*version\s*=\s*"([0-9][^"]+)"`)

// gradle.properties: version=1.2.3
var gradlePropsVersionRe = regexp.MustCompile(`(?m)^version\s*=\s*(.+)$`)

// Go version.go: const Version = "1.2.3" or var Version = "1.2.3"
// Also matches: const Version string = "1.2.3" or var Version string = "1.2.3"
var goVersionRe = regexp.MustCompile(`(?m)(?:const|var)\s+Version(?:\s+string)?\s*=\s*"([^"]+)"`)

// packageJSON is used to decode package.json files.
type packageJSON struct {
	Version string `json:"version"`
}

// Detect returns the version for a project at the given path.
// It tries the type-specific strategy first, then falls back to git tag, then "0.0.0-dev".
func Detect(projectType, projectPath string) (string, error) {
	var (
		version string
		err     error
	)

	switch projectType {
	case "gradle":
		version, err = detectGradle(projectPath)
	case "angular":
		version, err = detectAngular(projectPath)
	case "go":
		version, err = detectGo(projectPath)
	case "node":
		version, err = detectNode(projectPath)
	default:
		// docker or unknown — go straight to git fallback
	}

	if err != nil {
		return "", fmt.Errorf("version detection for %s: %w", projectType, err)
	}

	if version != "" {
		return version, nil
	}

	// Fallback 1: git describe --tags --exact-match
	tag, err := gitinfo.GetTag()
	if err != nil {
		return "", fmt.Errorf("git tag fallback: %w", err)
	}
	if tag != "" {
		return tag, nil
	}

	// Fallback 2: last resort
	fmt.Fprintf(os.Stderr, "WARNING: could not detect version for %s at %s, using 0.0.0-dev\n", projectType, projectPath)
	return "0.0.0-dev", nil
}

// detectGradle parses version from build.gradle or build.gradle.kts.
// Patterns tried:
//   - Kotlin DSL (build.gradle.kts): version = "1.2.3"
//   - Groovy DSL (build.gradle):     version '1.2.3' or version = '1.2.3'
//   - gradle.properties:             version=1.2.3
func detectGradle(projectPath string) (string, error) {
	// Try Kotlin DSL first (more explicit syntax)
	ktsPath := filepath.Join(projectPath, "build.gradle.kts")
	if v, found, err := readGradleKts(ktsPath); err != nil {
		return "", err
	} else if found {
		return v, nil
	}

	// Try Groovy DSL
	groovyPath := filepath.Join(projectPath, "build.gradle")
	if v, found, err := readGradleGroovy(groovyPath); err != nil {
		return "", err
	} else if found {
		return v, nil
	}

	// Try gradle.properties fallback
	propsPath := filepath.Join(projectPath, "gradle.properties")
	if v, found, err := readGradleProperties(propsPath); err != nil {
		return "", err
	} else if found {
		return v, nil
	}

	return "", nil
}

func readGradleKts(path string) (string, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}

	if m := gradleKotlinVersionRe.FindSubmatch(data); m != nil {
		return strings.TrimSpace(string(m[1])), true, nil
	}
	return "", false, nil
}

func readGradleGroovy(path string) (string, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}

	if m := gradleGroovyVersionRe.FindSubmatch(data); m != nil {
		return strings.TrimSpace(string(m[1])), true, nil
	}
	return "", false, nil
}

func readGradleProperties(path string) (string, bool, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if m := gradlePropsVersionRe.FindStringSubmatch(line); m != nil {
			v := strings.TrimSpace(m[1])
			if v != "" {
				return v, true, nil
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return "", false, err
	}
	return "", false, nil
}

// detectAngular reads version from package.json.
func detectAngular(projectPath string) (string, error) {
	return readPackageJSONVersion(projectPath)
}

// detectGo looks for a version.go file with a Version constant or variable.
// Pattern: Version = "1.2.3" or Version string = "1.2.3"
// Falls back to gitinfo.GetTag() if no version.go found.
func detectGo(projectPath string) (string, error) {
	versionGoPath := filepath.Join(projectPath, "version.go")
	data, err := os.ReadFile(versionGoPath)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}

	if err == nil {
		if m := goVersionRe.FindSubmatch(data); m != nil {
			return strings.TrimSpace(string(m[1])), nil
		}
	}

	// version.go not found or no Version constant — fall through to caller's git fallback
	return "", nil
}

// detectNode reads version from package.json.
func detectNode(projectPath string) (string, error) {
	return readPackageJSONVersion(projectPath)
}

// readPackageJSONVersion parses the "version" field from package.json in the given directory.
func readPackageJSONVersion(projectPath string) (string, error) {
	pkgPath := filepath.Join(projectPath, "package.json")
	data, err := os.ReadFile(pkgPath)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return "", fmt.Errorf("parsing package.json: %w", err)
	}

	return strings.TrimSpace(pkg.Version), nil
}
