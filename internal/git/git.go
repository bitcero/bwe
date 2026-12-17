package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
)

var environ = sync.OnceValue(func() []string {
	return append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
})

// command runs git with fsmonitor off: a repo's own configuration can name an
// fsmonitor program, and git would run it on every status bwe reads.
func command(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "core.fsmonitor=false"}, args...)...)
	cmd.Dir = dir
	cmd.Env = environ()
	return cmd
}

func run(ctx context.Context, dir string, args ...string) ([]byte, error) {
	out, _, err := runExit(ctx, dir, args...)
	return out, err
}

func runExit(ctx context.Context, dir string, args ...string) ([]byte, int, error) {
	cmd := command(ctx, dir, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.Bytes(), 0, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return stdout.Bytes(), exit.ExitCode(), commandError(args, stderr.String(), err)
	}
	return nil, -1, commandError(args, stderr.String(), err)
}

func commandError(args []string, stderr string, err error) error {
	msg := strings.TrimSpace(stderr)
	if msg == "" {
		msg = err.Error()
	}
	return fmt.Errorf("git %s: %s", args[0], msg)
}
