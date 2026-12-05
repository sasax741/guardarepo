package adapters

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/sasax741/guardarepo/mvp/internal/config"
	"github.com/sasax741/guardarepo/mvp/internal/glob"
)

type Command struct{}

func (Command) Run(ctx Context, check config.Check) (Result, error) {
	if len(check.Requires) > 0 {
		found := false
		for _, req := range check.Requires {
			for _, f := range ctx.Files {
				if glob.Match(req, f) {
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		if !found {
			return Result{Skipped: true}, nil
		}
	}

	timeout := 10 * time.Minute
	if check.Timeout != "" {
		if d, err := time.ParseDuration(check.Timeout); err == nil {
			timeout = d
		}
	}
	runCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "sh", "-c", check.Command)
	cmd.Dir = ctx.Root
	out, err := cmd.CombinedOutput()
	if runCtx.Err() == context.DeadlineExceeded {
		return Result{Violations: []Violation{{
			Check:   check.Name,
			Message: fmt.Sprintf("command timed out after %s: %s", timeout, check.Command),
		}}}, nil
	}
	if err != nil {
		code := -1
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		}
		return Result{Violations: []Violation{{
			Check:   check.Name,
			Message: fmt.Sprintf("command failed (exit %d): %s", code, check.Command),
			Snippet: tail(string(out), 20),
		}}}, nil
	}
	return Result{}, nil
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
