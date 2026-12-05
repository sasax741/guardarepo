package adapters

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sasax741/guardarepo/mvp/internal/config"
)

func TestArch(t *testing.T) {
	dir := t.TempDir()
	src := "from libs.infra.db import conn\nimport libs.shared.util\n"
	if err := os.WriteFile(filepath.Join(dir, "a.py"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	check := config.Check{
		Name:    "services-must-not-import-infra",
		Adapter: "arch",
		Paths:   []string{"**/*.py"},
		Deny:    []config.Deny{{Pattern: "libs.infra", Message: "no infra imports"}},
	}
	res, err := (Arch{}).Run(Context{Root: dir, Files: []string{"a.py"}}, check)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Violations) != 1 {
		t.Fatalf("got %d violations, want 1: %+v", len(res.Violations), res.Violations)
	}
	if res.Violations[0].Line != 1 {
		t.Fatalf("unexpected line: %+v", res.Violations[0])
	}
}
