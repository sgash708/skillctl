package pluginclient

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
)

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// output returns what the command printed, for use in error messages. It prefers stderr and falls back to
// stdout, because some failures are only explained there. If the CLI did not know the command or a flag, it
// is most likely older than skillctl expects, so suggest updating it.
func (r Result) output() string {
	out := strings.TrimSpace(r.Stderr)
	if out == "" {
		out = strings.TrimSpace(r.Stdout)
	}
	if out == "" {
		return "(no output)"
	}
	// The first two are from claude, the others from codex.
	for _, usageError := range []string{"unknown option", "unknown command", "unexpected argument", "unrecognized subcommand"} {
		if strings.Contains(out, usageError) {
			return out + "\nThis CLI may be too old for skillctl. Update it and try again."
		}
	}
	return out
}

type Runner interface {
	Run(ctx context.Context, name string, args ...string) (Result, error)
}

type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, name string, args ...string) (Result, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return Result{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: exitErr.ExitCode()}, nil
		}
		return Result{ExitCode: -1}, err
	}
	return Result{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: 0}, nil
}
