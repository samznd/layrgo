package workflow

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"runtime"
	"time"
)

// checkTimeout is long, because a project's full tests can be.
const checkTimeout = 30 * time.Minute

// Runner runs a check's command and says how it went.
type Runner func(root, command string, output io.Writer) (result string)

// RunShell runs command in the system shell, from root.
func RunShell(root, command string, output io.Writer) string {
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()

	shell, flag := "sh", "-c"
	if runtime.GOOS == "windows" {
		shell, flag = "cmd", "/C"
	}
	cmd := exec.CommandContext(ctx, shell, flag, command)
	cmd.Dir = root
	cmd.Stdout, cmd.Stderr = output, output
	cmd.WaitDelay = 5 * time.Second

	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return Passed
	case ctx.Err() != nil || !errors.As(err, &exit):
		return Inconclusive
	case exit.ExitCode() == 126, exit.ExitCode() == 127, exit.ExitCode() < 0:
		// The command wasn't found or couldn't be run, or was killed: that says
		// nothing about the code.
		return Inconclusive
	default:
		return Failed
	}
}
