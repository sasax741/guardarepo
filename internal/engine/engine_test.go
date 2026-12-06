package engine

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRunBanned(t *testing.T) {
	dir := t.TempDir()
	cfg := `{"checks":[{"name":"no-print","adapter":"banned","paths":["**/*.py"],"deny":[{"pattern":"^\\s*print\\(","message":"no print"}]}]}`
	if err := os.WriteFile(filepath.Join(dir, "agentkit.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.py"), []byte("print(1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(Options{Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Violations) != 1 {
		t.Fatalf("got %d violations, want 1", len(rep.Violations))
	}
	if rep.Pass() {
		t.Fatal("expected failure")
	}
}

func TestRunExtendedPolicy(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "policies"), 0o755); err != nil {
		t.Fatal(err)
	}
	base := `{"checks":[{"name":"base-no-print","adapter":"banned","paths":["**/*.py"],"deny":[{"pattern":"print","message":"no print"}]}]}`
	if err := os.WriteFile(filepath.Join(dir, "policies", "base.json"), []byte(base), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := `{"extends":["policies/base.json"],"checks":[{"name":"local","adapter":"banned","paths":["**/*.py"],"deny":[{"pattern":"eval","message":"no eval"}]}]}`
	if err := os.WriteFile(filepath.Join(dir, "agentkit.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.py"), []byte("print(1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(Options{Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Ran) != 2 {
		t.Fatalf("ran = %v, want base and local", rep.Ran)
	}
	if len(rep.Violations) != 1 || rep.Violations[0].Check != "base-no-print" {
		t.Fatalf("violations = %+v, want base-no-print", rep.Violations)
	}
}

func TestRunOnly(t *testing.T) {
	dir := t.TempDir()
	cfg := `{"checks":[
		{"name":"a","adapter":"banned","paths":["**/*.py"],"deny":[{"pattern":"print","message":"no print"}]},
		{"name":"b","adapter":"banned","paths":["**/*.py"],"deny":[{"pattern":"eval","message":"no eval"}]}
	]}`
	if err := os.WriteFile(filepath.Join(dir, "agentkit.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.py"), []byte("print(1)\neval('1')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(Options{Root: dir, Only: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Ran) != 1 || rep.Ran[0] != "a" {
		t.Fatalf("unexpected ran: %v", rep.Ran)
	}
	if len(rep.Violations) != 1 || rep.Violations[0].Check != "a" {
		t.Fatalf("unexpected violations: %+v", rep.Violations)
	}
}

func TestExamplesPass(t *testing.T) {
	base := filepath.Join("..", "..", "examples")
	for _, name := range []string{"monorepo", "springboot-crud", "dotnet-crud", "php-crud"} {
		t.Run(name, func(t *testing.T) {
			rep, err := Run(Options{Root: filepath.Join(base, name)})
			if err != nil {
				t.Fatal(err)
			}
			if !rep.Pass() {
				t.Fatalf("expected pass, got %d violations: %+v", len(rep.Violations), rep.Violations)
			}
		})
	}
}

func TestSemgrepExample(t *testing.T) {
	if _, err := exec.LookPath("semgrep"); err != nil {
		t.Skip("semgrep not installed")
	}
	rep, err := Run(Options{Root: filepath.Join("..", "..", "examples", "semgrep-js")})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Pass() {
		t.Fatalf("expected pass, got %d violations: %+v", len(rep.Violations), rep.Violations)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestChangedFilesBaseRef(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	git(t, dir, "config", "user.email", "test@example.com")
	git(t, dir, "config", "user.name", "test")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "a.txt")
	git(t, dir, "commit", "-qm", "base")
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "b.txt")
	git(t, dir, "commit", "-qm", "branch change")

	changed, err := ChangedFiles(dir, "HEAD~1")
	if err != nil {
		t.Fatal(err)
	}
	if !changed["b.txt"] || changed["a.txt"] {
		t.Fatalf("changed = %v, want only b.txt", changed)
	}

	changed, err = ChangedFiles(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("changed since HEAD = %v, want empty", changed)
	}
}
