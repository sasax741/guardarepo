package sarif

import (
	"encoding/json"
	"testing"

	"github.com/sasax741/guardarepo/internal/adapters"
	"github.com/sasax741/guardarepo/internal/engine"
)

func TestBuild(t *testing.T) {
	report := &engine.Report{Violations: []adapters.Violation{
		{Check: "no-eval", File: "src/a b.js", Line: 5, Message: "do not use eval()"},
		{Check: "no-eval", File: "src/c.js", Line: 2, Message: "do not use eval()"},
		{Check: "go-vet", Message: "go vet failed"},
	}}

	data, err := Build(report)
	if err != nil {
		t.Fatal(err)
	}
	var log Log
	if err := json.Unmarshal(data, &log); err != nil {
		t.Fatal(err)
	}
	if log.Version != Version || log.Schema != SchemaURL {
		t.Fatalf("unexpected header: %+v", log)
	}
	if len(log.Runs) != 1 {
		t.Fatalf("runs = %d, want 1", len(log.Runs))
	}
	run := log.Runs[0]
	if run.Tool.Driver.Name != "guarda" {
		t.Fatalf("driver = %q", run.Tool.Driver.Name)
	}
	if len(run.Tool.Driver.Rules) != 2 {
		t.Fatalf("rules = %d, want 2", len(run.Tool.Driver.Rules))
	}
	if run.Tool.Driver.Rules[0].ID != "go-vet" || run.Tool.Driver.Rules[1].ID != "no-eval" {
		t.Fatalf("rules not sorted: %+v", run.Tool.Driver.Rules)
	}
	if len(run.Results) != 3 {
		t.Fatalf("results = %d, want 3", len(run.Results))
	}
	first := run.Results[0]
	if first.RuleID != "no-eval" || first.RuleIndex != 1 || first.Level != "error" {
		t.Fatalf("unexpected result: %+v", first)
	}
	if len(first.Locations) != 1 {
		t.Fatalf("locations = %d, want 1", len(first.Locations))
	}
	physical := first.Locations[0].PhysicalLocation
	if physical.ArtifactLocation.URI != "src/a%20b.js" {
		t.Fatalf("uri = %q", physical.ArtifactLocation.URI)
	}
	if physical.Region == nil || physical.Region.StartLine != 5 {
		t.Fatalf("region = %+v", physical.Region)
	}
	if len(run.Results[2].Locations) != 0 {
		t.Fatalf("location-less violation should not have locations: %+v", run.Results[2])
	}
}

func TestBuildEmpty(t *testing.T) {
	data, err := Build(&engine.Report{})
	if err != nil {
		t.Fatal(err)
	}
	var log Log
	if err := json.Unmarshal(data, &log); err != nil {
		t.Fatal(err)
	}
	run := log.Runs[0]
	if run.Results == nil || len(run.Results) != 0 {
		t.Fatalf("results = %#v, want empty slice", run.Results)
	}
	if run.Tool.Driver.Rules == nil || len(run.Tool.Driver.Rules) != 0 {
		t.Fatalf("rules = %#v, want empty slice", run.Tool.Driver.Rules)
	}
}

func TestFileURI(t *testing.T) {
	if got := fileURI(`src\a.js`); got != "src/a.js" {
		t.Fatalf("fileURI = %q", got)
	}
}
