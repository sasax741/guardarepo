package adapters

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/sasax741/guardarepo/mvp/internal/config"
	"github.com/sasax741/guardarepo/mvp/internal/glob"
)

type Banned struct{}

func (Banned) Run(ctx Context, check config.Check) (Result, error) {
	patterns := make([]*regexp.Regexp, len(check.Deny))
	for i, d := range check.Deny {
		re, err := regexp.Compile(d.Pattern)
		if err != nil {
			return Result{}, err
		}
		patterns[i] = re
	}

	var out []Violation
	for _, rel := range ctx.Files {
		if !glob.MatchAny(check.Paths, rel) || glob.MatchAny(check.Except, rel) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(ctx.Root, filepath.FromSlash(rel)))
		if err != nil || bytes.IndexByte(data, 0) >= 0 {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			for j, re := range patterns {
				if re.MatchString(line) {
					out = append(out, Violation{
						Check:   check.Name,
						File:    rel,
						Line:    i + 1,
						Message: check.Deny[j].Message,
						Snippet: strings.TrimSpace(line),
					})
				}
			}
		}
	}
	return Result{Violations: out}, nil
}
