package schema

import _ "embed"

// JSON is the agentkit.json JSON Schema, embedded for `guarda schema` and
// editor integration.
//
//go:embed agentkit.schema.json
var JSON []byte
