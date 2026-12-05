package scaffold

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sasax741/guardarepo/internal/config"
	"github.com/sasax741/guardarepo/internal/engine"
)

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInitJS(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "src/app.js", "console.log('leak');\n")

	res, err := Init(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Checks == 0 || len(res.Languages) == 0 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if !res.DecisionsCreated {
		t.Fatal("expected docs/decisions.md")
	}
	cfg, err := config.Load(filepath.Join(dir, "agentkit.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Checks) != res.Checks {
		t.Fatalf("checks = %d, want %d", len(cfg.Checks), res.Checks)
	}

	rep, err := engine.Run(engine.Options{Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Pass() {
		t.Fatal("expected generated config to catch console.log")
	}

	if _, err := Init(dir, false); err == nil {
		t.Fatal("expected error when agentkit.json already exists")
	}
	if _, err := Init(dir, true); err != nil {
		t.Fatalf("force init failed: %v", err)
	}
}

func TestInitGo(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module example.com/x\n\ngo 1.22\n")
	write(t, dir, "main.go", "package main\n\nfunc main() {}\n")

	res, err := Init(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(filepath.Join(dir, "agentkit.json"))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, ch := range cfg.Checks {
		names[ch.Name] = true
	}
	if !names["no-panic"] || !names["go-vet"] {
		t.Fatalf("missing Go checks: %+v", names)
	}
	if res.Checks != 2 {
		t.Fatalf("checks = %d, want 2", res.Checks)
	}
}

func TestInitUnknownStack(t *testing.T) {
	if _, err := Init(t.TempDir(), false); err == nil {
		t.Fatal("expected error for empty repo")
	}
}
