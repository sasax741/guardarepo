package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr string
	}{
		{
			name: "valid banned",
			raw:  `{"checks":[{"name":"x","adapter":"banned","paths":["**/*.js"],"deny":[{"pattern":"console","message":"no"}]}]}`,
		},
		{
			name:    "banned without paths",
			raw:     `{"checks":[{"name":"x","adapter":"banned","deny":[{"pattern":"console","message":"no"}]}]}`,
			wantErr: "requires paths",
		},
		{
			name:    "banned without message",
			raw:     `{"checks":[{"name":"x","adapter":"banned","paths":["**/*.js"],"deny":[{"pattern":"console"}]}]}`,
			wantErr: "deny message is required",
		},
		{
			name:    "duplicate name",
			raw:     `{"checks":[{"name":"x","adapter":"command","always":true,"command":"true"},{"name":"x","adapter":"command","always":true,"command":"true"}]}`,
			wantErr: "duplicate",
		},
		{
			name:    "semgrep without config",
			raw:     `{"checks":[{"name":"x","adapter":"semgrep","paths":["**/*.js"]}]}`,
			wantErr: "semgrep.config is required",
		},
		{
			name:    "semgrep without paths",
			raw:     `{"checks":[{"name":"x","adapter":"semgrep","semgrep":{"config":"rules.yml"}}]}`,
			wantErr: "requires paths",
		},
		{
			name:    "bad timeout",
			raw:     `{"checks":[{"name":"x","adapter":"command","always":true,"command":"true","timeout":"soon"}]}`,
			wantErr: "bad timeout",
		},
		{
			name: "valid arch forbidImport",
			raw:  `{"checks":[{"name":"x","adapter":"arch","paths":["**/*.py"],"rule":{"forbidImport":["libs.infra"]}}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cfg Config
			if err := json.Unmarshal([]byte(tt.raw), &cfg); err != nil {
				t.Fatal(err)
			}
			err := cfg.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestStringListAcceptsStringAndArray(t *testing.T) {
	for _, raw := range []string{
		`{"checks":[{"name":"x","adapter":"command","always":true,"command":"true","requires":"go.mod"}]}`,
		`{"checks":[{"name":"x","adapter":"command","always":true,"command":"true","requires":["go.mod"]}]}`,
	} {
		var cfg Config
		if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if len(cfg.Checks[0].Requires) != 1 {
			t.Fatalf("%s: requires = %+v", raw, cfg.Checks[0].Requires)
		}
	}
}

func writePolicy(t *testing.T, dir, rel, raw string) string {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	return full
}

func TestLoadExtendsMergesAndOverrides(t *testing.T) {
	dir := t.TempDir()
	base := writePolicy(t, dir, "policies/base.json", `{"checks":[
		{"name":"base-banned","adapter":"banned","paths":["**/*.js"],"deny":[{"pattern":"console","message":"no"}]},
		{"name":"shared","adapter":"command","always":true,"command":"false"}
	]}`)
	root := writePolicy(t, dir, "agentkit.json", `{"extends":["policies/base.json"],"checks":[
		{"name":"local","adapter":"command","always":true,"command":"true"},
		{"name":"shared","adapter":"command","always":true,"command":"true"}
	]}`)

	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Checks) != 3 {
		t.Fatalf("checks = %d, want 3: %+v", len(cfg.Checks), cfg.Checks)
	}
	byName := map[string]Check{}
	for _, ch := range cfg.Checks {
		byName[ch.Name] = ch
	}
	if byName["shared"].Command != "true" {
		t.Fatalf("local layer did not override shared: %+v", byName["shared"])
	}
	if byName["base-banned"].Source != base {
		t.Fatalf("base-banned source = %q, want %q", byName["base-banned"].Source, base)
	}
	if byName["local"].Source != root {
		t.Fatalf("local source = %q, want %q", byName["local"].Source, root)
	}
	if len(cfg.Sources) != 2 || cfg.Sources[0] != base || cfg.Sources[1] != root {
		t.Fatalf("sources = %+v, want [%s %s]", cfg.Sources, base, root)
	}
	if cfg.Extends != nil {
		t.Fatalf("extends should be resolved, got %+v", cfg.Extends)
	}
}

func TestLoadExtendsNestedRelative(t *testing.T) {
	dir := t.TempDir()
	extra := writePolicy(t, dir, "policies/nested/extra.json", `{"checks":[
		{"name":"extra","adapter":"command","always":true,"command":"true"}
	]}`)
	base := writePolicy(t, dir, "policies/base.json", `{"extends":["./nested/extra.json"],"checks":[
		{"name":"base","adapter":"command","always":true,"command":"true"}
	]}`)
	root := writePolicy(t, dir, "agentkit.json", `{"extends":["policies/base.json"]}`)

	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Checks) != 2 || cfg.Checks[0].Name != "extra" || cfg.Checks[1].Name != "base" {
		t.Fatalf("unexpected checks: %+v", cfg.Checks)
	}
	want := []string{extra, base, root}
	if len(cfg.Sources) != len(want) {
		t.Fatalf("sources = %+v, want %+v", cfg.Sources, want)
	}
	for i := range want {
		if cfg.Sources[i] != want[i] {
			t.Fatalf("sources = %+v, want %+v", cfg.Sources, want)
		}
	}
}

func TestLoadExtendsRejectsCycleAndRemote(t *testing.T) {
	dir := t.TempDir()
	a := writePolicy(t, dir, "a.json", `{"extends":["b.json"],"checks":[{"name":"a","adapter":"command","always":true,"command":"true"}]}`)
	writePolicy(t, dir, "b.json", `{"extends":["a.json"],"checks":[{"name":"b","adapter":"command","always":true,"command":"true"}]}`)
	if _, err := Load(a); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("cycle error = %v", err)
	}

	remote := writePolicy(t, dir, "remote.json", `{"extends":["https://example.com/policy.json"],"checks":[{"name":"x","adapter":"command","always":true,"command":"true"}]}`)
	if _, err := Load(remote); err == nil || !strings.Contains(err.Error(), "local") {
		t.Fatalf("remote error = %v", err)
	}

	missing := writePolicy(t, dir, "missing.json", `{"extends":["nope.json"]}`)
	if _, err := Load(missing); err == nil || !strings.Contains(err.Error(), "read policy") {
		t.Fatalf("missing error = %v", err)
	}
}

func TestLoadExtendsOnlyBase(t *testing.T) {
	dir := t.TempDir()
	writePolicy(t, dir, "base.json", `{"checks":[{"name":"base","adapter":"command","always":true,"command":"true"}]}`)
	root := writePolicy(t, dir, "agentkit.json", `{"extends":["base.json"]}`)
	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Checks) != 1 || cfg.Checks[0].Name != "base" {
		t.Fatalf("unexpected checks: %+v", cfg.Checks)
	}
}
