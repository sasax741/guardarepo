package ctx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := `{"checks":[{"name":"no-console","adapter":"banned","paths":["**/*.js"],"deny":[{"pattern":"console\\.log","message":"no console"}]}]}`
	if err := os.WriteFile(filepath.Join(dir, "agentkit.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := Generate(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"TypeScript/JavaScript", "no-console", "AGENTS.md"} {
		if !strings.Contains(out, want) {
			t.Fatalf("generated output missing %q:\n%s", want, out)
		}
	}
}

func TestWriteAndCheck(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := `{"checks":[{"name":"no-console","adapter":"banned","paths":["**/*.js"],"deny":[{"pattern":"console\\.log","message":"no console"}]}]}`
	if err := os.WriteFile(filepath.Join(dir, "agentkit.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	fresh, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if fresh {
		t.Fatal("expected stale before writing")
	}
	if err := Write(dir); err != nil {
		t.Fatal(err)
	}
	fresh, err = Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !fresh {
		t.Fatal("expected fresh after writing")
	}
	for _, link := range []string{"CLAUDE.md", "CRUSH.md", filepath.Join(".github", "copilot-instructions.md")} {
		if _, err := os.Lstat(filepath.Join(dir, link)); err != nil {
			t.Fatalf("missing %s: %v", link, err)
		}
	}

	if err := os.Remove(filepath.Join(dir, "CLAUDE.md")); err != nil {
		t.Fatal(err)
	}
	fresh, err = Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if fresh {
		t.Fatal("expected stale after removing CLAUDE.md")
	}
}
