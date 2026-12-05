package sarif

import (
	"encoding/json"
	"net/url"
	"sort"
	"strings"

	"github.com/sasax741/guardarepo/internal/adapters"
	"github.com/sasax741/guardarepo/internal/buildinfo"
	"github.com/sasax741/guardarepo/internal/engine"
)

const (
	Version   = "2.1.0"
	SchemaURL = "https://json.schemastore.org/sarif-2.1.0.json"
	InfoURL   = "https://github.com/sasax741/guardarepo"
)

type Log struct {
	Schema  string `json:"$schema"`
	Version string `json:"version"`
	Runs    []Run  `json:"runs"`
}

type Run struct {
	Tool    Tool     `json:"tool"`
	Results []Result `json:"results"`
}

type Tool struct {
	Driver Driver `json:"driver"`
}

type Driver struct {
	Name           string `json:"name"`
	InformationURI string `json:"informationUri,omitempty"`
	Version        string `json:"version,omitempty"`
	Rules          []Rule `json:"rules"`
}

type Rule struct {
	ID               string  `json:"id"`
	Name             string  `json:"name,omitempty"`
	ShortDescription Message `json:"shortDescription"`
}

type Message struct {
	Text string `json:"text"`
}

type Result struct {
	RuleID    string     `json:"ruleId"`
	RuleIndex int        `json:"ruleIndex"`
	Level     string     `json:"level"`
	Message   Message    `json:"message"`
	Locations []Location `json:"locations,omitempty"`
}

type Location struct {
	PhysicalLocation PhysicalLocation `json:"physicalLocation"`
}

type PhysicalLocation struct {
	ArtifactLocation ArtifactLocation `json:"artifactLocation"`
	Region           *Region          `json:"region,omitempty"`
}

type ArtifactLocation struct {
	URI string `json:"uri"`
}

type Region struct {
	StartLine int `json:"startLine"`
}

// Build renders a report as SARIF 2.1.0, ready for GitHub code scanning.
func Build(report *engine.Report) ([]byte, error) {
	rules, index := rulesFor(report.Violations)
	results := make([]Result, 0, len(report.Violations))
	for _, v := range report.Violations {
		result := Result{
			RuleID:    v.Check,
			RuleIndex: index[v.Check],
			Level:     "error",
			Message:   Message{Text: v.Message},
		}
		if v.File != "" {
			location := Location{PhysicalLocation: PhysicalLocation{
				ArtifactLocation: ArtifactLocation{URI: fileURI(v.File)},
			}}
			if v.Line > 0 {
				location.PhysicalLocation.Region = &Region{StartLine: v.Line}
			}
			result.Locations = []Location{location}
		}
		results = append(results, result)
	}

	log := Log{
		Schema:  SchemaURL,
		Version: Version,
		Runs: []Run{{
			Tool: Tool{Driver: Driver{
				Name:           "guarda",
				InformationURI: InfoURL,
				Version:        buildinfo.Version,
				Rules:          rules,
			}},
			Results: results,
		}},
	}
	data, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func rulesFor(violations []adapters.Violation) ([]Rule, map[string]int) {
	seen := map[string]bool{}
	names := make([]string, 0)
	for _, v := range violations {
		if !seen[v.Check] {
			seen[v.Check] = true
			names = append(names, v.Check)
		}
	}
	sort.Strings(names)

	rules := make([]Rule, 0, len(names))
	index := make(map[string]int, len(names))
	for i, name := range names {
		rules = append(rules, Rule{
			ID:               name,
			Name:             name,
			ShortDescription: Message{Text: "guarda check " + name},
		})
		index[name] = i
	}
	return rules, index
}

func fileURI(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	return (&url.URL{Path: path}).String()
}
