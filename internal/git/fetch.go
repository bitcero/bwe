package git

import (
	"bytes"
	"context"
	"syscall"
)

func Fetch(ctx context.Context, dir string) error {
	cmd := command(ctx, dir, "fetch", "--quiet")
	// Without a controlling terminal, ssh fails instead of prompting over the TUI.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return commandError([]string{"fetch"}, stderr.String(), err)
	}
	return nil
}
