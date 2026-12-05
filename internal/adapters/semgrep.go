package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/sasax741/guardarepo/internal/config"
	"github.com/sasax741/guardarepo/internal/glob"
)

// Semgrep runs a repo-owned semgrep config over the check's paths and maps
// findings to violations. Semgrep is an optional external binary: the adapter
// fails loudly when it is missing instead of silently skipping the check.
type Semgrep struct{}

type semgrepReport struct {
	Results []struct {
		CheckID string `json:"check_id"`
		Path    string `json:"path"`
		Start   struct {
			Line int `json:"line"`
		} `json:"start"`
		Extra struct {
			Message  string `json:"message"`
			Severity string `json:"severity"`
			Lines    string `json:"lines"`
		} `json:"extra"`
	} `json:"results"`
	Errors []struct {
		Message string `json:"message"`
		Path    string `json:"path"`
		Type    string `json:"type"`
	} `json:"errors"`
}

func (Semgrep) Run(ctx Context, check config.Check) (Result, error) {
	var targets []string
	for _, rel := range ctx.Files {
		if glob.MatchAny(check.Paths, rel) && !glob.MatchAny(check.Except, rel) {
			targets = append(targets, rel)
		}
	}
	if len(targets) == 0 {
		return Result{Skipped: true}, nil
	}

	bin := check.Semgrep.Bin
	if bin == "" {
		bin = "semgrep"
	}
	if _, err := exec.LookPath(bin); err != nil {
		return Result{}, fmt.Errorf("semgrep not found (%q); install it or set semgrep.bin", bin)
	}

	timeout := 5 * time.Minute
	if check.Timeout != "" {
		if d, err := time.ParseDuration(check.Timeout); err == nil {
			timeout = d
		}
	}
	runCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	args := []string{
		"scan", "--json", "--quiet",
		"--metrics=off", "--disable-version-check",
		"--config", check.Semgrep.Config,
	}
	args = append(args, check.Semgrep.ExtraArgs...)
	args = append(args, targets...)

	cmd := exec.CommandContext(runCtx, bin, args...)
	cmd.Dir = ctx.Root
	out, err := cmd.Output()
	if runCtx.Err() == context.DeadlineExceeded {
		return Result{Violations: []Violation{{
			Check:   check.Name,
			Message: fmt.Sprintf("semgrep timed out after %s", timeout),
		}}}, nil
	}
	if err != nil && len(bytes.TrimSpace(out)) == 0 {
		msg := err.Error()
		if ee, ok := err.(*exec.ExitError); ok && len(bytes.TrimSpace(ee.Stderr)) > 0 {
			msg = strings.TrimSpace(string(ee.Stderr))
		}
		return Result{Violations: []Violation{{
			Check:   check.Name,
			Message: "semgrep failed: " + firstLine(msg),
		}}}, nil
	}

	violations, parseErr := parseSemgrep(ctx.Root, out, check.Semgrep.Severity)
	if parseErr != nil {
		return Result{}, fmt.Errorf("parse semgrep output: %w", parseErr)
	}
	for i := range violations {
		violations[i].Check = check.Name
	}
	return Result{Violations: violations}, nil
}

func parseSemgrep(root string, data []byte, severities []string) ([]Violation, error) {
	var report semgrepReport
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, err
	}

	allowed := map[string]bool{}
	for _, s := range severities {
		allowed[strings.ToUpper(s)] = true
	}

	var out []Violation
	for _, r := range report.Results {
		if len(allowed) > 0 && !allowed[strings.ToUpper(r.Extra.Severity)] {
			continue
		}
		file := normalizePath(root, r.Path)
		message := r.Extra.Message
		if message == "" {
			message = r.CheckID
		}
		out = append(out, Violation{
			File:    file,
			Line:    r.Start.Line,
			Message: message,
			Snippet: lineAt(root, file, r.Start.Line),
		})
	}
	for _, e := range report.Errors {
		msg := e.Message
		if msg == "" {
			msg = e.Type
		}
		out = append(out, Violation{
			File:    normalizePath(root, e.Path),
			Message: "semgrep error: " + msg,
		})
	}
	return out, nil
}

func normalizePath(root, path string) string {
	if path == "" {
		return ""
	}
	if filepath.IsAbs(path) {
		if rel, err := filepath.Rel(root, path); err == nil {
			path = rel
		}
	}
	return strings.TrimPrefix(filepath.ToSlash(path), "./")
}

func lineAt(root, file string, line int) string {
	if file == "" || line < 1 {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	if line > len(lines) {
		return ""
	}
	return strings.TrimSpace(lines[line-1])
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
