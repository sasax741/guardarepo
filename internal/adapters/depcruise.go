package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/sasax741/guardarepo/internal/config"
	"github.com/sasax741/guardarepo/internal/glob"
)

// Depcruise runs dependency-cruiser over JS/TS paths and maps its rule
// violations to the gate. dependency-cruiser is an optional external binary.
type Depcruise struct{}

type depcruiseReport struct {
	Summary struct {
		Violations      []depcruiseViolation `json:"violations"`
		AdvisedExitCode int                  `json:"advisedExitCode"`
	} `json:"summary"`
	Violations []depcruiseViolation `json:"violations"`
}

type depcruiseViolation struct {
	Type         string `json:"type"`
	From         string `json:"from"`
	To           string `json:"to"`
	UnresolvedTo string `json:"unresolvedTo"`
	Rule         struct {
		Name     string `json:"name"`
		Severity string `json:"severity"`
	} `json:"rule"`
}

func (Depcruise) Run(ctx Context, check config.Check) (Result, error) {
	var targets []string
	if len(check.Paths) == 0 {
		targets = []string{"."}
	} else {
		for _, rel := range ctx.Files {
			if glob.MatchAny(check.Paths, rel) && !glob.MatchAny(check.Except, rel) {
				targets = append(targets, rel)
			}
		}
		if len(targets) == 0 {
			return Result{Skipped: true}, nil
		}
	}

	bin := check.Depcruise.Bin
	if bin == "" {
		bin = "depcruise"
	}
	if _, err := exec.LookPath(bin); err != nil {
		return Result{}, fmt.Errorf("depcruise not found (%q); install it or set depcruise.bin", bin)
	}

	timeout := 5 * time.Minute
	if check.Timeout != "" {
		if d, err := time.ParseDuration(check.Timeout); err == nil {
			timeout = d
		}
	}
	runCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	args := []string{"--output-type", "json"}
	if check.Depcruise.Config != "" {
		args = append(args, "--config", check.Depcruise.Config)
	}
	args = append(args, check.Depcruise.ExtraArgs...)
	args = append(args, targets...)

	cmd := exec.CommandContext(runCtx, bin, args...)
	cmd.Dir = ctx.Root
	out, err := cmd.Output()
	if runCtx.Err() == context.DeadlineExceeded {
		return Result{Violations: []Violation{{
			Check:   check.Name,
			Message: fmt.Sprintf("depcruise timed out after %s", timeout),
		}}}, nil
	}
	if len(bytes.TrimSpace(out)) == 0 {
		msg := "no output"
		if err != nil {
			msg = err.Error()
			if ee, ok := err.(*exec.ExitError); ok && len(bytes.TrimSpace(ee.Stderr)) > 0 {
				msg = strings.TrimSpace(string(ee.Stderr))
			}
		}
		return Result{Violations: []Violation{{
			Check:   check.Name,
			Message: "depcruise failed: " + firstLine(msg),
		}}}, nil
	}

	violations, total, advised, parseErr := parseDepcruise(ctx.Root, out, check.Depcruise.Severity)
	if parseErr != nil {
		if err != nil {
			return Result{Violations: []Violation{{
				Check:   check.Name,
				Message: "depcruise failed: " + firstLine(err.Error()),
			}}}, nil
		}
		return Result{}, fmt.Errorf("parse depcruise output: %w", parseErr)
	}
	if total == 0 && advised > 0 {
		return Result{Violations: []Violation{{
			Check:   check.Name,
			Message: fmt.Sprintf("depcruise reported a failure (advised exit %d) without violation details", advised),
		}}}, nil
	}
	if err != nil && len(violations) == 0 && total == 0 {
		return Result{Violations: []Violation{{
			Check:   check.Name,
			Message: "depcruise failed: " + firstLine(err.Error()),
		}}}, nil
	}
	for i := range violations {
		violations[i].Check = check.Name
	}
	return Result{Violations: violations}, nil
}

func parseDepcruise(root string, data []byte, severities []string) ([]Violation, int, int, error) {
	var report depcruiseReport
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, 0, 0, err
	}
	raw := report.Summary.Violations
	if len(raw) == 0 {
		raw = report.Violations
	}

	allowed := map[string]bool{}
	for _, s := range severities {
		allowed[strings.ToLower(s)] = true
	}

	var out []Violation
	for _, v := range raw {
		severity := strings.ToLower(v.Rule.Severity)
		if len(allowed) > 0 && !allowed[severity] {
			continue
		}
		to := v.To
		if to == "" {
			to = v.UnresolvedTo
		}
		message := v.Rule.Name
		if message == "" {
			message = v.Type
		}
		if to != "" {
			message += ": " + v.From + " -> " + to
		} else if v.From != "" {
			message += ": " + v.From
		}
		if severity != "" && severity != "error" {
			message = "[" + severity + "] " + message
		}
		out = append(out, Violation{
			File:    normalizePath(root, v.From),
			Message: message,
		})
	}
	return out, len(raw), report.Summary.AdvisedExitCode, nil
}
