package engine

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sasax741/guardarepo/internal/adapters"
	"github.com/sasax741/guardarepo/internal/config"
	"github.com/sasax741/guardarepo/internal/glob"
)

var excludedDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, ".venv": true, "venv": true,
	"__pycache__": true, "dist": true, "build": true, "target": true, "bin": true,
	"obj": true, "var": true, ".idea": true, ".gradle": true, "coverage": true, ".next": true,
}

type Options struct {
	Root    string
	Changed bool
	Base    string
	Only    []string
}

type Report struct {
	Root       string               `json:"root"`
	Ran        []string             `json:"ran"`
	Skipped    []string             `json:"skipped"`
	Violations []adapters.Violation `json:"violations"`
}

func (r *Report) Pass() bool { return len(r.Violations) == 0 }

func Run(opts Options) (*Report, error) {
	cfg, err := config.Load(filepath.Join(opts.Root, "agentkit.json"))
	if err != nil {
		return nil, err
	}
	files, err := ListFiles(opts.Root)
	if err != nil {
		return nil, err
	}
	changed := map[string]bool{}
	if opts.Changed {
		changed, err = ChangedFiles(opts.Root, opts.Base)
		if err != nil {
			return nil, err
		}
	}

	only := map[string]bool{}
	for _, n := range opts.Only {
		only[n] = true
	}

	report := &Report{
		Root:       opts.Root,
		Ran:        []string{},
		Skipped:    []string{},
		Violations: []adapters.Violation{},
	}
	for _, check := range cfg.Checks {
		if len(only) > 0 && !only[check.Name] {
			continue
		}
		if opts.Changed && !check.Always && !affected(check, changed) {
			report.Skipped = append(report.Skipped, check.Name)
			continue
		}
		adapter, ok := adapters.For(check.Adapter)
		if !ok {
			return nil, fmt.Errorf("check %q: unknown adapter %q", check.Name, check.Adapter)
		}
		res, err := adapter.Run(adapters.Context{Root: opts.Root, Files: files, Changed: changed}, check)
		if err != nil {
			return nil, fmt.Errorf("check %q: %w", check.Name, err)
		}
		if res.Skipped {
			report.Skipped = append(report.Skipped, check.Name)
			continue
		}
		report.Ran = append(report.Ran, check.Name)
		report.Violations = append(report.Violations, res.Violations...)
	}

	sort.SliceStable(report.Violations, func(i, j int) bool {
		a, b := report.Violations[i], report.Violations[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Check < b.Check
	})
	return report, nil
}

func affected(check config.Check, changed map[string]bool) bool {
	for f := range changed {
		if glob.MatchAny(check.Paths, f) && !glob.MatchAny(check.Except, f) {
			return true
		}
	}
	return false
}

func ListFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && excludedDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(files)
	return files, err
}

// ChangedFiles returns files changed since base (HEAD when empty), including
// working-tree and untracked files. A base ref makes --changed usable on CI
// checkouts where the branch diff is already committed.
func ChangedFiles(root, base string) (map[string]bool, error) {
	out := map[string]bool{}
	git := func(args ...string) ([]byte, error) {
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		return cmd.Output()
	}
	if _, err := git("rev-parse", "--is-inside-work-tree"); err != nil {
		return nil, errors.New("--changed requires a git repository")
	}
	if base == "" {
		base = "HEAD"
	}
	diff, err := git("diff", "--name-only", base)
	if err != nil {
		return nil, fmt.Errorf("git diff %s: %w", base, err)
	}
	untracked, _ := git("ls-files", "--others", "--exclude-standard")
	for _, data := range [][]byte{diff, untracked} {
		sc := bufio.NewScanner(bytes.NewReader(data))
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line != "" {
				out[filepath.ToSlash(line)] = true
			}
		}
	}
	return out, nil
}
