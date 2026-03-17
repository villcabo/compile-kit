package gitinfo

import (
	"bytes"
	"os/exec"
	"strings"
)

// GetShortCommit returns the first 7 characters of the current git commit SHA.
// Returns ("", nil) if not in a git repository or no commits exist.
func GetShortCommit() (string, error) {
	out, err := runGit("rev-parse", "--short=7", "HEAD")
	if err != nil {
		// Not a git repo or no commits — not an error for our purposes
		return "", nil
	}
	return out, nil
}

// GetTag returns the current git tag using `git describe --tags --exact-match`.
// Returns ("", nil) if HEAD is not tagged or not in a git repository.
func GetTag() (string, error) {
	out, err := runGit("describe", "--tags", "--exact-match")
	if err != nil {
		// No exact tag on HEAD — this is normal, not an error
		return "", nil
	}
	return out, nil
}

// GetBranch returns the current git branch name.
// Returns ("", nil) if not in a git repository or in a detached HEAD state.
func GetBranch() (string, error) {
	out, err := runGit("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", nil
	}
	// "HEAD" means detached HEAD state
	if out == "HEAD" {
		return "", nil
	}
	return out, nil
}

// runGit executes a git command and returns trimmed stdout output.
// Returns an error if the command fails (non-zero exit code) or git is not installed.
func runGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", err
	}

	return strings.TrimSpace(stdout.String()), nil
}
