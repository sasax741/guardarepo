package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Deny struct {
	Pattern string `json:"pattern"`
	Message string `json:"message"`
}

type StringList []string

func (s *StringList) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var one string
		if err := json.Unmarshal(data, &one); err != nil {
			return err
		}
		*s = StringList{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return err
	}
	*s = many
	return nil
}

type Rule struct {
	ForbidImport StringList `json:"forbidImport"`
}

type SemgrepConfig struct {
	Config    string   `json:"config"`
	Severity  []string `json:"severity"`
	ExtraArgs []string `json:"extraArgs"`
	Bin       string   `json:"bin"`
}

type DepcruiseConfig struct {
	Config    string   `json:"config"`
	Severity  []string `json:"severity"`
	ExtraArgs []string `json:"extraArgs"`
	Bin       string   `json:"bin"`
}

type Check struct {
	Name           string          `json:"name"`
	Adapter        string          `json:"adapter"`
	Paths          []string        `json:"paths"`
	Except         []string        `json:"except"`
	Deny           []Deny          `json:"deny"`
	Rule           Rule            `json:"rule"`
	Semgrep        SemgrepConfig   `json:"semgrep"`
	Depcruise      DepcruiseConfig `json:"depcruise"`
	Command        string          `json:"command"`
	CommandWindows string          `json:"command_windows,omitempty"`
	Always         bool            `json:"always"`
	Requires       StringList      `json:"requires"`
	Timeout        string          `json:"timeout"`
	Source         string          `json:"-"`
}

type Config struct {
	Extends []string `json:"extends,omitempty"`
	Checks  []Check  `json:"checks"`
	Sources []string `json:"-"`
}

var knownAdapters = map[string]bool{"banned": true, "arch": true, "command": true, "semgrep": true, "depcruise": true}

const maxPolicyDepth = 32

// Load resolves `extends` relative to each policy file, then validates the
// merged result. Later layers override earlier checks by name; the repo's
// agentkit.json always wins.
func Load(path string) (*Config, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	cfg, err := load(abs, nil, 0)
	if err != nil {
		return nil, err
	}
	cfg.Extends = nil
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", abs, err)
	}
	return cfg, nil
}

func load(path string, stack []string, depth int) (*Config, error) {
	if depth > maxPolicyDepth {
		return nil, fmt.Errorf("policy extends too deep at %s", path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	for _, seen := range stack {
		if seen == abs {
			return nil, fmt.Errorf("policy cycle: %s -> %s", strings.Join(stack, " -> "), abs)
		}
	}

	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("read policy %s: %w", abs, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", abs, err)
	}
	for i := range cfg.Checks {
		cfg.Checks[i].Source = abs
	}
	if err := cfg.validateChecks(); err != nil {
		return nil, fmt.Errorf("%s: %w", abs, err)
	}

	merged := &Config{}
	for _, ext := range cfg.Extends {
		if strings.Contains(ext, "://") {
			return nil, fmt.Errorf("%s: extends must be local paths, got %q", abs, ext)
		}
		extPath := ext
		if !filepath.IsAbs(extPath) {
			extPath = filepath.Join(filepath.Dir(abs), extPath)
		}
		base, err := load(extPath, append(stack, abs), depth+1)
		if err != nil {
			return nil, err
		}
		mergeChecks(merged, base.Checks)
		merged.Sources = append(merged.Sources, base.Sources...)
	}
	mergeChecks(merged, cfg.Checks)
	merged.Sources = append(merged.Sources, abs)
	merged.Sources = dedupeStrings(merged.Sources)
	return merged, nil
}

func mergeChecks(dst *Config, checks []Check) {
	index := make(map[string]int, len(dst.Checks))
	for i, ch := range dst.Checks {
		index[ch.Name] = i
	}
	for _, ch := range checks {
		if i, ok := index[ch.Name]; ok {
			dst.Checks[i] = ch
			continue
		}
		index[ch.Name] = len(dst.Checks)
		dst.Checks = append(dst.Checks, ch)
	}
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func (c *Config) Validate() error {
	if len(c.Checks) == 0 {
		return fmt.Errorf("no checks defined")
	}
	return c.validateChecks()
}

func (c *Config) validateChecks() error {
	seen := map[string]bool{}
	for i, ch := range c.Checks {
		if ch.Name == "" {
			return fmt.Errorf("check #%d: missing name", i+1)
		}
		if seen[ch.Name] {
			return fmt.Errorf("duplicate check %q", ch.Name)
		}
		seen[ch.Name] = true
		if !knownAdapters[ch.Adapter] {
			return fmt.Errorf("check %q: unknown adapter %q", ch.Name, ch.Adapter)
		}
		switch ch.Adapter {
		case "banned":
			if len(ch.Paths) == 0 {
				return fmt.Errorf("check %q: adapter banned requires paths", ch.Name)
			}
			if len(ch.Deny) == 0 {
				return fmt.Errorf("check %q: adapter banned requires deny rules", ch.Name)
			}
			for _, d := range ch.Deny {
				if d.Pattern == "" {
					return fmt.Errorf("check %q: deny pattern is required", ch.Name)
				}
				if d.Message == "" {
					return fmt.Errorf("check %q: deny message is required", ch.Name)
				}
				if _, err := regexp.Compile(d.Pattern); err != nil {
					return fmt.Errorf("check %q: bad pattern %q: %w", ch.Name, d.Pattern, err)
				}
			}
		case "arch":
			if len(ch.Paths) == 0 {
				return fmt.Errorf("check %q: adapter arch requires paths", ch.Name)
			}
			if len(ch.Deny) == 0 && len(ch.Rule.ForbidImport) == 0 {
				return fmt.Errorf("check %q: adapter arch requires deny or rule.forbidImport", ch.Name)
			}
			for _, d := range ch.Deny {
				if d.Pattern == "" {
					return fmt.Errorf("check %q: deny pattern is required", ch.Name)
				}
			}
		case "command":
			if ch.Command == "" {
				return fmt.Errorf("check %q: command is required", ch.Name)
			}
		case "semgrep":
			if len(ch.Paths) == 0 {
				return fmt.Errorf("check %q: adapter semgrep requires paths", ch.Name)
			}
			if ch.Semgrep.Config == "" {
				return fmt.Errorf("check %q: semgrep.config is required", ch.Name)
			}
		}
		if ch.Timeout != "" {
			if _, err := time.ParseDuration(ch.Timeout); err != nil {
				return fmt.Errorf("check %q: bad timeout %q: %w", ch.Name, ch.Timeout, err)
			}
		}
	}
	return nil
}
