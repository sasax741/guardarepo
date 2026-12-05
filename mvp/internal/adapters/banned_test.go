package adapters

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sasax741/guardarepo/mvp/internal/config"
)

func TestBanned(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.py"), []byte("x = 1\nprint(\"hi\")\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	check := config.Check{
		Name:    "no-print",
		Adapter: "banned",
		Paths:   []string{"**/*.py"},
		Deny:    []config.Deny{{Pattern: `^\s*print\(`, Message: "no print"}},
	}
	res, err := (Banned{}).Run(Context{Root: dir, Files: []string{"a.py"}}, check)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Violations) != 1 {
		t.Fatalf("got %d violations, want 1", len(res.Violations))
	}
	if res.Violations[0].Line != 2 || res.Violations[0].File != "a.py" {
		t.Fatalf("unexpected violation: %+v", res.Violations[0])
	}
}

func TestBannedExcept(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.py"), []byte("print(1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	check := config.Check{
		Name:    "no-print",
		Adapter: "banned",
		Paths:   []string{"**/*.py"},
		Except:  []string{"a.py"},
		Deny:    []config.Deny{{Pattern: `print\(`, Message: "no print"}},
	}
	res, err := (Banned{}).Run(Context{Root: dir, Files: []string{"a.py"}}, check)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Violations) != 0 {
		t.Fatalf("got %d violations, want 0", len(res.Violations))
	}
}
