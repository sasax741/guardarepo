package adapters

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sasax741/guardarepo/internal/config"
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

func TestArchMultiLanguage(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"src/api/main.ts":       "import express from \"express\";\nimport { db } from \"../../libs/infra/db\";\n",
		"src/api/legacy.js":     "const db = require(\"../../libs/infra/db\");\n",
		"src/domain/Model.java": "package demo;\nimport com.acme.infra.Db;\n",
		"src/domain/Model.kt":   "package demo\nimport com.acme.infra.Repo\n",
		"src/domain/Model.cs":   "using Acme.Infra.Db;\n",
		"src/domain/ok.ts":      "import { x } from \"../../libs/shared/util\";\n",
	}
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	names := make([]string, 0, len(files))
	for rel := range files {
		names = append(names, rel)
	}
	check := config.Check{
		Name:    "boundaries",
		Adapter: "arch",
		Paths:   []string{"**/*.ts", "**/*.js", "**/*.java", "**/*.kt", "**/*.cs"},
		Deny: []config.Deny{
			{Pattern: "libs.infra", Message: "no infra"},
			{Pattern: "com.acme.infra", Message: "no jvm infra"},
			{Pattern: "Acme.Infra", Message: "no c# infra"},
		},
	}
	res, err := (Arch{}).Run(Context{Root: dir, Files: names}, check)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]int{
		"src/api/main.ts":       1,
		"src/api/legacy.js":     1,
		"src/domain/Model.java": 1,
		"src/domain/Model.kt":   1,
		"src/domain/Model.cs":   1,
	}
	got := map[string]int{}
	for _, v := range res.Violations {
		got[v.File]++
		if v.Message == "" || v.Line == 0 {
			t.Fatalf("incomplete violation: %+v", v)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("files with violations = %v, want %v", got, want)
	}
	for rel, n := range want {
		if got[rel] != n {
			t.Fatalf("%s: got %d violations, want %d (%+v)", rel, got[rel], n, res.Violations)
		}
	}
}
