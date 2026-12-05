package adapters

import "github.com/sasax741/guardarepo/internal/config"

type Violation struct {
	Check   string `json:"check"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
	Snippet string `json:"snippet,omitempty"`
}

type Context struct {
	Root    string
	Files   []string
	Changed map[string]bool
}

type Result struct {
	Violations []Violation
	Skipped    bool
}

type Adapter interface {
	Run(ctx Context, check config.Check) (Result, error)
}

func For(name string) (Adapter, bool) {
	switch name {
	case "banned":
		return Banned{}, true
	case "arch":
		return Arch{}, true
	case "command":
		return Command{}, true
	case "semgrep":
		return Semgrep{}, true
	case "depcruise":
		return Depcruise{}, true
	}
	return nil, false
}
