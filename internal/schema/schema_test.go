package schema

import (
	"encoding/json"
	"testing"
)

func TestSchemaIsValidJSON(t *testing.T) {
	if !json.Valid(JSON) {
		t.Fatal("agentkit.schema.json is not valid JSON")
	}
	var doc map[string]any
	if err := json.Unmarshal(JSON, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["$schema"] == nil || doc["properties"] == nil {
		t.Fatalf("unexpected schema: %+v", doc)
	}
}
