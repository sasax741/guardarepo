package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sasax741/guardarepo/internal/config"
)

func TestParseSemgrep(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "src", "a.js"), []byte("const x = 1;\neval(x);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	data := []byte(`{
		"results": [
			{"check_id":"no-eval","path":"src/a.js","start":{"line":2},"extra":{"message":"no eval","severity":"ERROR"}},
			{"check_id":"style","path":"src/a.js","start":{"line":1},"extra":{"message":"style","severity":"WARNING"}}
		],
		"errors": []
	}`)
	out, err := parseSemgrep(dir, data, []string{"ERROR"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 {
		t.Fatalf("got %d violations, want 1: %+v", len(out), out)
	}
	if out[0].File != "src/a.js" || out[0].Line != 2 || out[0].Snippet != "eval(x);" {
		t.Fatalf("unexpected violation: %+v", out[0])
	}
}

func TestParseSemgrepErrors(t *testing.T) {
	out, err := parseSemgrep(t.TempDir(), []byte(`{"results":[],"errors":[{"message":"bad syntax","path":"a.js"}]}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || !strings.Contains(out[0].Message, "bad syntax") {
		t.Fatalf("unexpected violations: %+v", out)
	}
}

func TestSemgrepRuns(t *testing.T) {
	requirePOSIXShell(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.js"), []byte("const x = 1;\neval(x);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "fake-semgrep")
	body := `#!/bin/sh
cat <<'JSON'
{"results":[{"check_id":"no-eval","path":"a.js","start":{"line":2},"extra":{"message":"no eval","severity":"ERROR"}}],"errors":[]}
JSON
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	check := config.Check{
		Name:    "no-eval",
		Adapter: "semgrep",
		Paths:   []string{"**/*.js"},
		Semgrep: config.SemgrepConfig{Bin: script, Config: "rules.yml"},
	}
	res, err := (Semgrep{}).Run(Context{Root: dir, Files: []string{"a.js"}}, check)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Violations) != 1 {
		t.Fatalf("got %d violations, want 1", len(res.Violations))
	}
	if res.Violations[0].Check != "no-eval" || res.Violations[0].Line != 2 {
		t.Fatalf("unexpected violation: %+v", res.Violations[0])
	}
}

func TestSemgrepMissing(t *testing.T) {
	check := config.Check{
		Name:    "no-eval",
		Adapter: "semgrep",
		Paths:   []string{"**/*.js"},
		Semgrep: config.SemgrepConfig{Bin: filepath.Join(t.TempDir(), "nope"), Config: "rules.yml"},
	}
	if _, err := (Semgrep{}).Run(Context{Root: t.TempDir(), Files: []string{"a.js"}}, check); err == nil {
		t.Fatal("expected error for missing semgrep binary")
	}
}
