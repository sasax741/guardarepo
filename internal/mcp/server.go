package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sasax741/guardarepo/internal/engine"
)

const defaultProtocolVersion = "2025-06-18"

var supportedProtocolVersions = map[string]bool{
	"2024-11-05": true,
	"2025-03-26": true,
	"2025-06-18": true,
}

// Server exposes the repository gate over MCP's stdio transport.
type Server struct {
	root    string
	version string
}

func New(root, version string) *Server {
	return &Server{root: root, version: version}
}

// Serve reads newline-delimited JSON-RPC from in and writes responses to out.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	encoder := json.NewEncoder(out)
	encoder.SetEscapeHTML(false)

	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			if err := encoder.Encode(response{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &rpcError{Code: -32700, Message: "parse error"},
			}); err != nil {
				return err
			}
			continue
		}
		if len(req.ID) == 0 || string(req.ID) == "null" {
			continue
		}
		if err := encoder.Encode(s.handle(ctx, req)); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (s *Server) handle(_ context.Context, req request) response {
	resp := response{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		var params initializeParams
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &params); err != nil {
				resp.Error = &rpcError{Code: -32602, Message: "invalid initialize params"}
				return resp
			}
		}
		version := params.ProtocolVersion
		if !supportedProtocolVersions[version] {
			version = defaultProtocolVersion
		}
		resp.Result = initializeResult{
			ProtocolVersion: version,
			Capabilities:    capabilities{Tools: toolsCapability{}},
			ServerInfo:      serverInfo{Name: "guarda", Version: s.version},
			Instructions:    "Run `verify` before reporting any task complete. Use `decisions_for` before changing architecture.",
		}
	case "ping":
		resp.Result = struct{}{}
	case "tools/list":
		resp.Result = listResult{Tools: tools()}
	case "tools/call":
		var params callParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			resp.Error = &rpcError{Code: -32602, Message: "invalid tools/call params"}
			return resp
		}
		result, rpcErr := s.call(params)
		if rpcErr != nil {
			resp.Error = rpcErr
		} else {
			resp.Result = result
		}
	default:
		resp.Error = &rpcError{Code: -32601, Message: "method not found: " + req.Method}
	}
	return resp
}

func (s *Server) call(params callParams) (callResult, *rpcError) {
	switch params.Name {
	case "verify":
		var args verifyArgs
		if len(params.Arguments) > 0 {
			if err := json.Unmarshal(params.Arguments, &args); err != nil {
				return callResult{}, &rpcError{Code: -32602, Message: "invalid verify arguments: " + err.Error()}
			}
		}
		return s.verify(args), nil
	case "decisions_for":
		var args decisionsArgs
		if len(params.Arguments) > 0 {
			if err := json.Unmarshal(params.Arguments, &args); err != nil {
				return callResult{}, &rpcError{Code: -32602, Message: "invalid decisions_for arguments: " + err.Error()}
			}
		}
		if strings.TrimSpace(args.Query) == "" {
			return callResult{}, &rpcError{Code: -32602, Message: "query is required"}
		}
		return s.decisions(args), nil
	default:
		return callResult{}, &rpcError{Code: -32602, Message: "unknown tool: " + params.Name}
	}
}

func (s *Server) verify(args verifyArgs) callResult {
	root, err := s.rootFor(args.Root)
	if err != nil {
		return toolError(err)
	}
	report, err := engine.Run(engine.Options{Root: root, Changed: args.Changed, Only: args.Only})
	if err != nil {
		return toolError(err)
	}

	var b strings.Builder
	if report.Pass() {
		b.WriteString("PASS - 0 violation(s)\n")
	} else {
		fmt.Fprintf(&b, "FAIL - %d violation(s)\n", len(report.Violations))
	}
	fmt.Fprintf(&b, "root: %s\n", report.Root)
	if len(report.Ran) > 0 {
		fmt.Fprintf(&b, "ran: %s\n", strings.Join(report.Ran, ", "))
	}
	for _, v := range report.Violations {
		fmt.Fprintf(&b, "- [%s] %s", v.Check, v.File)
		if v.Line > 0 {
			fmt.Fprintf(&b, ":%d", v.Line)
		}
		fmt.Fprintf(&b, " %s\n", v.Message)
	}
	return callResult{
		Content: []content{{Type: "text", Text: strings.TrimRight(b.String(), "\n")}},
		IsError: !report.Pass(),
	}
}

func (s *Server) decisions(args decisionsArgs) callResult {
	root, err := s.rootFor(args.Root)
	if err != nil {
		return toolError(err)
	}
	paths, err := decisionFiles(root)
	if err != nil {
		return toolError(err)
	}

	limit := args.Limit
	if limit <= 0 {
		limit = 3
	}
	if limit > 10 {
		limit = 10
	}
	terms := termsFor(args.Query)

	var all []section
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return toolError(err)
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			rel = p
		}
		for _, sec := range parseSections(string(data)) {
			sec.Source = filepath.ToSlash(rel)
			all = append(all, sec)
		}
	}
	if len(all) == 0 {
		return callResult{Content: []content{{Type: "text", Text: "no decisions found in docs/decisions.md"}}}
	}

	type scored struct {
		section
		score int
	}
	ranked := make([]scored, 0, len(all))
	for _, sec := range all {
		ranked = append(ranked, scored{section: sec, score: scoreSection(sec, terms)})
	}
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })

	var b strings.Builder
	if len(terms) == 0 || ranked[0].score == 0 {
		fmt.Fprintf(&b, "No decision matched %q. Available decisions:\n", args.Query)
		for _, r := range ranked {
			fmt.Fprintf(&b, "- %s (%s)\n", r.Title, r.Source)
		}
		return callResult{Content: []content{{Type: "text", Text: strings.TrimRight(b.String(), "\n")}}}
	}

	fmt.Fprintf(&b, "Decisions matching %q:\n\n", args.Query)
	for i, r := range ranked {
		if i >= limit || r.score == 0 {
			break
		}
		fmt.Fprintf(&b, "## %s\n\n_source: %s_\n\n%s\n\n", r.Title, r.Source, r.Body)
	}
	return callResult{Content: []content{{Type: "text", Text: strings.TrimRight(b.String(), "\n")}}}
}

func (s *Server) rootFor(arg string) (string, error) {
	if arg == "" {
		return s.root, nil
	}
	if !filepath.IsAbs(arg) {
		arg = filepath.Join(s.root, arg)
	}
	return filepath.Abs(arg)
}

func toolError(err error) callResult {
	return callResult{
		Content: []content{{Type: "text", Text: "guarda: " + err.Error()}},
		IsError: true,
	}
}

func decisionFiles(root string) ([]string, error) {
	primary := filepath.Join(root, "docs", "decisions.md")
	if _, err := os.Stat(primary); err == nil {
		return []string{primary}, nil
	}
	matches, _ := filepath.Glob(filepath.Join(root, "docs", "decisions", "*.md"))
	if len(matches) > 0 {
		sort.Strings(matches)
		return matches, nil
	}
	return nil, fmt.Errorf("no docs/decisions.md in %s; run `guarda init`", root)
}

type section struct {
	Title  string
	Body   string
	Source string
}

func parseSections(data string) []section {
	var sections []section
	var title strings.Builder
	var body strings.Builder
	flush := func() {
		if title.Len() == 0 {
			return
		}
		sections = append(sections, section{
			Title: strings.TrimSpace(title.String()),
			Body:  strings.TrimSpace(body.String()),
		})
	}
	for _, line := range strings.Split(data, "\n") {
		if strings.HasPrefix(line, "## ") {
			flush()
			title.Reset()
			title.WriteString(strings.TrimSpace(strings.TrimPrefix(line, "## ")))
			body.Reset()
			continue
		}
		if title.Len() > 0 {
			body.WriteString(line)
			body.WriteByte('\n')
		}
	}
	flush()
	return sections
}

func scoreSection(s section, terms []string) int {
	if len(terms) == 0 {
		return 0
	}
	title := strings.ToLower(s.Title)
	body := strings.ToLower(s.Body)
	score := 0
	for _, term := range terms {
		if strings.Contains(title, term) {
			score += 3
		}
		score += strings.Count(body, term)
	}
	return score
}

func termsFor(query string) []string {
	fields := strings.FieldsFunc(strings.ToLower(query), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
	seen := make(map[string]bool, len(fields))
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if len(field) < 3 || seen[field] {
			continue
		}
		seen[field] = true
		out = append(out, field)
	}
	return out
}

func tools() []tool {
	return []tool{
		{
			Name:        "verify",
			Description: "Run the repository gate and return PASS/FAIL with every violation. Call this before reporting any task complete.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"root":    map[string]any{"type": "string", "description": "Repository root; defaults to the server root."},
					"changed": map[string]any{"type": "boolean", "description": "Only checks affected by changed files."},
					"only":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Run only these check names."},
				},
				"additionalProperties": false,
			},
		},
		{
			Name:        "decisions_for",
			Description: "Find the architectural decisions relevant to a topic, question or path. Call this before changing architecture.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{"type": "string", "description": "Topic, question or repo path."},
					"root":  map[string]any{"type": "string", "description": "Repository root; defaults to the server root."},
					"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 10, "default": 3, "description": "Maximum decisions to return."},
				},
				"required":             []string{"query"},
				"additionalProperties": false,
			},
		},
	}
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type initializeParams struct {
	ProtocolVersion string `json:"protocolVersion"`
}

type initializeResult struct {
	ProtocolVersion string       `json:"protocolVersion"`
	Capabilities    capabilities `json:"capabilities"`
	ServerInfo      serverInfo   `json:"serverInfo"`
	Instructions    string       `json:"instructions,omitempty"`
}

type capabilities struct {
	Tools toolsCapability `json:"tools"`
}

type toolsCapability struct {
	ListChanged bool `json:"listChanged"`
}

type serverInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type callParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type verifyArgs struct {
	Root    string   `json:"root"`
	Changed bool     `json:"changed"`
	Only    []string `json:"only"`
}

type decisionsArgs struct {
	Query string `json:"query"`
	Root  string `json:"root"`
	Limit int    `json:"limit"`
}

type tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type listResult struct {
	Tools []tool `json:"tools"`
}

type content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type callResult struct {
	Content []content `json:"content"`
	IsError bool      `json:"isError"`
}
