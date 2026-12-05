package adapters

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/sasax741/guardarepo/internal/config"
	"github.com/sasax741/guardarepo/internal/glob"
)

var (
	pyImport = regexp.MustCompile(`^\s*import\s+([A-Za-z_][A-Za-z0-9_.]*)`)
	pyFrom   = regexp.MustCompile(`^\s*from\s+([A-Za-z_][A-Za-z0-9_.]*)\s+import\b`)

	jsFrom    = regexp.MustCompile(`\bfrom\s+["']([^"']+)["']`)
	jsBare    = regexp.MustCompile(`^\s*import\s+["']([^"']+)["']`)
	jsRequire = regexp.MustCompile(`\brequire\s*\(\s*["']([^"']+)["']\s*\)`)
	jsDynamic = regexp.MustCompile(`\bimport\s*\(\s*["']([^"']+)["']\s*\)`)

	javaImport   = regexp.MustCompile(`^\s*import\s+(?:static\s+)?([A-Za-z_][A-Za-z0-9_.]*)`)
	kotlinImport = regexp.MustCompile(`^\s*import\s+([A-Za-z_][A-Za-z0-9_.]*)`)
	csUsing      = regexp.MustCompile(`^\s*using\s+(?:static\s+)?(?:[A-Za-z_][A-Za-z0-9_]*\s*=\s*)?([A-Za-z_][A-Za-z0-9_.]*)\s*;`)
)

type forbidden struct {
	prefix  string
	message string
}

// Arch enforces forbidden import prefixes across Python, TS/JS, Java/Kotlin
// and C#. Relative TS/JS imports are resolved to repo paths before matching,
// so `libs.infra` and `libs/infra` both describe the same boundary.
type Arch struct{}

func (Arch) Run(ctx Context, check config.Check) (Result, error) {
	var prefixes []forbidden
	for _, d := range check.Deny {
		prefixes = append(prefixes, forbidden{d.Pattern, d.Message})
	}
	for _, p := range check.Rule.ForbidImport {
		prefixes = append(prefixes, forbidden{p, "forbidden import: " + p})
	}

	var out []Violation
	for _, rel := range ctx.Files {
		if !glob.MatchAny(check.Paths, rel) || glob.MatchAny(check.Except, rel) {
			continue
		}
		lang := languageOf(rel)
		if lang == "" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(ctx.Root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			for _, module := range importsFor(lang, line) {
				resolved := ""
				if lang == "js" {
					resolved = resolveJS(rel, module)
				}
				if message, ok := matchImport(prefixes, module, resolved); ok {
					out = append(out, Violation{
						Check:   check.Name,
						File:    rel,
						Line:    i + 1,
						Message: message,
						Snippet: strings.TrimSpace(line),
					})
					break
				}
			}
		}
	}
	return Result{Violations: out}, nil
}

func languageOf(rel string) string {
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".py":
		return "py"
	case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs":
		return "js"
	case ".java":
		return "java"
	case ".kt", ".kts":
		return "kotlin"
	case ".cs":
		return "csharp"
	}
	return ""
}

func importsFor(lang, line string) []string {
	switch lang {
	case "py":
		if m := pyImport.FindStringSubmatch(line); m != nil {
			return []string{m[1]}
		}
		if m := pyFrom.FindStringSubmatch(line); m != nil {
			return []string{m[1]}
		}
	case "js":
		var modules []string
		for _, re := range []*regexp.Regexp{jsFrom, jsBare, jsRequire, jsDynamic} {
			if m := re.FindStringSubmatch(line); m != nil {
				modules = append(modules, m[1])
			}
		}
		return dedupe(modules)
	case "java":
		if m := javaImport.FindStringSubmatch(line); m != nil {
			return []string{m[1]}
		}
	case "kotlin":
		if m := kotlinImport.FindStringSubmatch(line); m != nil {
			return []string{m[1]}
		}
	case "csharp":
		if m := csUsing.FindStringSubmatch(line); m != nil {
			return []string{m[1]}
		}
	}
	return nil
}

func dedupe(in []string) []string {
	if len(in) < 2 {
		return in
	}
	seen := make(map[string]bool, len(in))
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func resolveJS(rel, spec string) string {
	if !strings.HasPrefix(spec, ".") {
		return ""
	}
	p := path.Clean(path.Join(path.Dir(filepath.ToSlash(rel)), spec))
	for _, ext := range []string{".d.ts", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs"} {
		if strings.HasSuffix(p, ext) {
			p = strings.TrimSuffix(p, ext)
			break
		}
	}
	return strings.TrimSuffix(p, "/index")
}

func matchImport(prefixes []forbidden, module, resolved string) (string, bool) {
	for _, d := range prefixes {
		if importMatches(module, resolved, d.prefix) {
			return d.message, true
		}
	}
	return "", false
}

func importMatches(module, resolved, prefix string) bool {
	variants := []string{prefix, strings.ReplaceAll(prefix, ".", "/"), strings.ReplaceAll(prefix, "/", ".")}
	for _, candidate := range []string{module, resolved} {
		if candidate == "" {
			continue
		}
		for _, variant := range variants {
			variant = strings.Trim(variant, "./")
			if variant == "" {
				continue
			}
			if candidate == variant ||
				strings.HasPrefix(candidate, variant+".") ||
				strings.HasPrefix(candidate, variant+"/") {
				return true
			}
		}
	}
	return false
}
