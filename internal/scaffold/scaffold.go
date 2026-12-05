package scaffold

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sasax741/guardarepo/internal/ctx"
)

type Result struct {
	Checks           int
	Languages        []string
	DecisionsCreated bool
}

type denyRule struct {
	Pattern string `json:"pattern"`
	Message string `json:"message"`
}

type check struct {
	Name    string     `json:"name"`
	Adapter string     `json:"adapter"`
	Paths   []string   `json:"paths,omitempty"`
	Except  []string   `json:"except,omitempty"`
	Deny    []denyRule `json:"deny,omitempty"`
	Always  bool       `json:"always,omitempty"`
	Command string     `json:"command,omitempty"`
}

type configFile struct {
	Checks []check `json:"checks"`
}

var langOrder = []string{
	"TypeScript/JavaScript", "Python", "Go", "Java/Kotlin", "C#/.NET", "PHP", "Rust",
}

// Init writes a minimal agentkit.json based on the stacks found under root.
// It never touches an existing config unless force is set.
func Init(root string, force bool) (Result, error) {
	configPath := filepath.Join(root, "agentkit.json")
	if !force {
		if _, err := os.Stat(configPath); err == nil {
			return Result{}, fmt.Errorf("agentkit.json already exists (use --force to overwrite)")
		}
	}

	langs := ctx.DetectLanguages(root)
	checks := checksFor(langs)
	if len(checks) == 0 {
		return Result{}, fmt.Errorf("no known stack detected; create agentkit.json manually (see agentkit.json.example)")
	}

	data, err := json.MarshalIndent(configFile{Checks: checks}, "", "  ")
	if err != nil {
		return Result{}, err
	}
	if err := os.WriteFile(configPath, append(data, '\n'), 0o644); err != nil {
		return Result{}, err
	}

	res := Result{Checks: len(checks), Languages: langs}
	decisionsPath := filepath.Join(root, "docs", "decisions.md")
	if _, err := os.Stat(decisionsPath); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(decisionsPath), 0o755); err != nil {
			return Result{}, err
		}
		if err := os.WriteFile(decisionsPath, []byte(decisionsTemplate), 0o644); err != nil {
			return Result{}, err
		}
		res.DecisionsCreated = true
	}
	return res, nil
}

func checksFor(langs []string) []check {
	have := map[string]bool{}
	for _, lang := range langs {
		have[lang] = true
	}

	var out []check
	for _, lang := range langOrder {
		if !have[lang] {
			continue
		}
		switch lang {
		case "TypeScript/JavaScript":
			out = append(out, check{
				Name:    "no-console-log",
				Adapter: "banned",
				Paths:   []string{"**/*.js", "**/*.jsx", "**/*.ts", "**/*.tsx"},
				Except:  []string{"**/*.test.js", "**/*.test.jsx", "**/*.test.ts", "**/*.test.tsx", "**/*.spec.js", "**/*.spec.ts"},
				Deny:    []denyRule{{Pattern: `console\.log\(`, Message: "no console.log in shipped code"}},
			})
		case "Python":
			out = append(out, check{
				Name:    "no-print",
				Adapter: "banned",
				Paths:   []string{"**/*.py"},
				Except:  []string{"**/test_*.py", "**/*_test.py", "**/conftest.py"},
				Deny:    []denyRule{{Pattern: `^\s*print\(`, Message: "use logging instead of print()"}},
			})
		case "Go":
			out = append(out,
				check{
					Name:    "no-panic",
					Adapter: "banned",
					Paths:   []string{"**/*.go"},
					Except:  []string{"**/*_test.go"},
					Deny:    []denyRule{{Pattern: `panic\(`, Message: "return an error instead of panic"}},
				},
				check{
					Name:    "go-vet",
					Adapter: "command",
					Always:  true,
					Command: "go vet ./...",
				},
			)
		case "Java/Kotlin":
			out = append(out, check{
				Name:    "no-system-out",
				Adapter: "banned",
				Paths:   []string{"**/*.java", "**/*.kt"},
				Except:  []string{"**/*Test.java", "**/*Tests.java", "**/*Test.kt"},
				Deny:    []denyRule{{Pattern: `System\.out\.print`, Message: "use a logger instead of System.out"}},
			})
		case "C#/.NET":
			out = append(out, check{
				Name:    "no-console-writeline",
				Adapter: "banned",
				Paths:   []string{"**/*.cs"},
				Except:  []string{"**/*Test.cs", "**/*Tests.cs"},
				Deny:    []denyRule{{Pattern: `Console\.WriteLine\(`, Message: "use a logger instead of Console.WriteLine"}},
			})
		case "PHP":
			out = append(out, check{
				Name:    "no-var-dump",
				Adapter: "banned",
				Paths:   []string{"**/*.php"},
				Except:  []string{"**/*Test.php"},
				Deny:    []denyRule{{Pattern: `var_dump\(`, Message: "no var_dump; use a logger"}},
			})
		case "Rust":
			out = append(out, check{
				Name:    "no-dbg",
				Adapter: "banned",
				Paths:   []string{"**/*.rs"},
				Deny:    []denyRule{{Pattern: `dbg!\(`, Message: "remove dbg!() before shipping"}},
			})
		}
	}
	return out
}

const decisionsTemplate = "# Decisiones\n\n" +
	"## ADR-1: el gate se mantiene verde\n\n" +
	"Todo cambio se cierra con `guarda` en verde. Las reglas verificables viven en\n" +
	"`agentkit.json`; si una regla deja de aplicar, se actualiza acá con la razón.\n\n" +
	"<!-- Una sección por decisión: contexto, decisión, consecuencias. -->\n"
