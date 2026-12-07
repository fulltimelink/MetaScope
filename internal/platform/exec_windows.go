//go:build windows

package platform

import (
	"context"
	"os/exec"
	"syscall"
)

// CommandContext creates an exec.Cmd configured to suppress console windows on Windows.
func CommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	return cmd
}
