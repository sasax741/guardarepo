package config

import (
	"encoding/json"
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
