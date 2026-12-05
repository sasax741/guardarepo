package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type wireResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

func run(t *testing.T, root string, lines ...string) []wireResponse {
	t.Helper()
	var out bytes.Buffer
	srv := New(root, "test")
	if err := srv.Serve(context.Background(), strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&out)
	var resps []wireResponse
	for {
		var r wireResponse
		err := dec.Decode(&r)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		resps = append(resps, r)
	}
	return resps
}

func write(t *testing.T, root, rel, data string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInitializeAndTools(t *testing.T) {
	resps := run(t, t.TempDir(),
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	)
	if len(resps) != 2 {
		t.Fatalf("got %d responses, want 2 (notification must be silent)", len(resps))
	}

	var init initializeResult
	if err := json.Unmarshal(resps[0].Result, &init); err != nil {
		t.Fatal(err)
	}
	if init.ProtocolVersion != "2025-06-18" || init.ServerInfo.Name != "guarda" {
		t.Fatalf("unexpected initialize result: %+v", init)
	}

	var list listResult
	if err := json.Unmarshal(resps[1].Result, &list); err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, tool := range list.Tools {
		names[tool.Name] = true
	}
	if !names["verify"] || !names["decisions_for"] {
		t.Fatalf("unexpected tools: %+v", list.Tools)
	}
}

func TestVerify(t *testing.T) {
	root := t.TempDir()
	write(t, root, "agentkit.json", `{"checks":[{"name":"no-console","adapter":"banned","paths":["src/**/*.js"],"deny":[{"pattern":"console\\.log","message":"no console"}]}]}`)
	write(t, root, "src/app.js", "console.log(1);\n")

	resps := run(t, root, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"verify","arguments":{}}}`)
	var result callResult
	if err := json.Unmarshal(resps[0].Result, &result); err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatalf("expected isError, got %+v", result)
	}
	text := result.Content[0].Text
	if !strings.Contains(text, "no-console") || !strings.Contains(text, "src/app.js:1") {
		t.Fatalf("unexpected verify text: %q", text)
	}

	write(t, root, "src/app.js", "export const answer = 42;\n")
	resps = run(t, root, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"verify","arguments":{}}}`)
	if err := json.Unmarshal(resps[0].Result, &result); err != nil {
		t.Fatal(err)
	}
	if result.IsError || !strings.Contains(result.Content[0].Text, "PASS") {
		t.Fatalf("expected PASS, got %+v", result)
	}
}

func TestDecisionsFor(t *testing.T) {
	root := t.TempDir()
	write(t, root, "docs/decisions.md", `# Decisions

## 0001 - Database

Use Postgres. Never use SQLite in production.

## 0002 - Frontend state

Use Redux Toolkit.
`)

	resps := run(t, root, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"decisions_for","arguments":{"query":"database"}}}`)
	var result callResult
	if err := json.Unmarshal(resps[0].Result, &result); err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %+v", result)
	}
	text := result.Content[0].Text
	if !strings.Contains(text, "Use Postgres") || strings.Contains(text, "Redux") {
		t.Fatalf("unexpected decisions text: %q", text)
	}

	resps = run(t, root, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"decisions_for","arguments":{"query":"kubernetes"}}}`)
	if err := json.Unmarshal(resps[0].Result, &result); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Content[0].Text, "No decision matched") {
		t.Fatalf("expected a miss, got %q", result.Content[0].Text)
	}
}

func TestErrors(t *testing.T) {
	resps := run(t, t.TempDir(), `{"jsonrpc":"2.0","id":1,"method":"nope"}`)
	if resps[0].Error == nil || resps[0].Error.Code != -32601 {
		t.Fatalf("unexpected method error: %+v", resps[0])
	}

	resps = run(t, t.TempDir(), `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"nope","arguments":{}}}`)
	if resps[0].Error == nil || resps[0].Error.Code != -32602 {
		t.Fatalf("unexpected tool error: %+v", resps[0])
	}

	resps = run(t, t.TempDir(), `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"decisions_for","arguments":{}}}`)
	if resps[0].Error == nil || resps[0].Error.Code != -32602 {
		t.Fatalf("unexpected missing query error: %+v", resps[0])
	}
}
