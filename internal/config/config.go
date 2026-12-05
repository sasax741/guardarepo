package config

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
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

type Check struct {
	Name     string        `json:"name"`
	Adapter  string        `json:"adapter"`
	Paths    []string      `json:"paths"`
	Except   []string      `json:"except"`
	Deny     []Deny        `json:"deny"`
	Rule     Rule          `json:"rule"`
	Semgrep  SemgrepConfig `json:"semgrep"`
	Command  string        `json:"command"`
	Always   bool          `json:"always"`
	Requires StringList    `json:"requires"`
	Timeout  string        `json:"timeout"`
}

type Config struct {
	Checks []Check `json:"checks"`
}

var knownAdapters = map[string]bool{"banned": true, "arch": true, "command": true, "semgrep": true}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) Validate() error {
	if len(c.Checks) == 0 {
		return fmt.Errorf("no checks defined")
	}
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
