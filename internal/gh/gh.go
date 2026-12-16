package gh

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// Find returns the path of the gh CLI, or "" when it is not installed.
func Find() string {
	path, err := exec.LookPath("gh")
	if err != nil {
		return ""
	}
	return path
}

// OpenPR opens in the browser the pull request of the branch checked out in dir.
func OpenPR(ctx context.Context, bin, dir string) error {
	cmd := exec.CommandContext(ctx, bin, "pr", "view", "--web")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
	// Without a controlling terminal, gh fails instead of prompting over the TUI.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n"); msg != "" {
			return errors.New(msg)
		}
		return err
	}
	return nil
}
