package adapters

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/sasax741/guardarepo/mvp/internal/config"
	"github.com/sasax741/guardarepo/mvp/internal/glob"
)

var (
	pyImport = regexp.MustCompile(`^\s*import\s+([A-Za-z_][A-Za-z0-9_.]*)`)
	pyFrom   = regexp.MustCompile(`^\s*from\s+([A-Za-z_][A-Za-z0-9_.]*)\s+import\b`)
)

// Arch enforces forbidden import prefixes. It currently understands Python;
// other ecosystems use `banned` with scoped paths until semgrep/ArchUnit land.
type Arch struct{}

func (Arch) Run(ctx Context, check config.Check) (Result, error) {
	type forbidden struct{ prefix, message string }
	var prefixes []forbidden
	for _, d := range check.Deny {
		prefixes = append(prefixes, forbidden{d.Pattern, d.Message})
	}
	for _, p := range check.Rule.ForbidImport {
		prefixes = append(prefixes, forbidden{p, "forbidden import: " + p})
	}

	var out []Violation
	for _, rel := range ctx.Files {
		if !strings.HasSuffix(rel, ".py") || !glob.MatchAny(check.Paths, rel) || glob.MatchAny(check.Except, rel) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(ctx.Root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			module := ""
			if m := pyImport.FindStringSubmatch(line); m != nil {
				module = m[1]
			}
			if m := pyFrom.FindStringSubmatch(line); m != nil {
				module = m[1]
			}
			if module == "" {
				continue
			}
			for _, d := range prefixes {
				if module == d.prefix || strings.HasPrefix(module, d.prefix+".") {
					out = append(out, Violation{
						Check:   check.Name,
						File:    rel,
						Line:    i + 1,
						Message: d.message,
						Snippet: strings.TrimSpace(line),
					})
					break
				}
			}
		}
	}
	return Result{Violations: out}, nil
}
