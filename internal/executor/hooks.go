package executor

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
)

// RunHooks executes a list of shell commands in sequence in the given directory.
// envVars are additional environment variables merged on top of the inherited process env.
// Supported variables: PROJECT_NAME, PROJECT_PATH, BUILD_OUTPUT, BUILD_DURATION, GIT_SHA, GIT_TAG, GIT_BRANCH.
func RunHooks(ctx context.Context, commands []string, dir string, envVars map[string]string, out io.Writer) error {
	if len(commands) == 0 {
		return nil
	}

	// Build the environment: inherit parent process env + hook-specific vars
	env := os.Environ()
	for k, v := range envVars {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	for _, command := range commands {
		if err := runHookCommand(ctx, command, dir, env, out); err != nil {
			return fmt.Errorf("hook command %q failed: %w", command, err)
		}
	}
	return nil
}

// runHookCommand executes a single shell command.
// On Unix: sh -c "{command}"
// On Windows: cmd /c "{command}"
func runHookCommand(ctx context.Context, command, dir string, env []string, out io.Writer) error {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/c", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}

	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = out
	cmd.Stderr = out

	return cmd.Run()
}
