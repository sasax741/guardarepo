package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sasax741/guardarepo/internal/config"
)

func TestParseDepcruise(t *testing.T) {
	data := []byte(`{
		"summary": {
			"violations": [
				{"type":"dependency","from":"src/api/main.js","to":"src/infra/db.js","rule":{"name":"no-api-to-infra","severity":"error"}},
				{"type":"dependency","from":"src/lib/a.js","to":"src/lib/b.js","rule":{"name":"warn-rule","severity":"warn"}}
			],
			"error": 1,
			"advisedExitCode": 1
		}
	}`)
	out, total, advised, err := parseDepcruise(t.TempDir(), data, []string{"error"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || total != 2 || advised != 1 {
		t.Fatalf("got %d violations (total %d, advised %d), want 1/2/1: %+v", len(out), total, advised, out)
	}
	if out[0].File != "src/api/main.js" || !strings.Contains(out[0].Message, "no-api-to-infra") {
		t.Fatalf("unexpected violation: %+v", out[0])
	}

	all, _, _, err := parseDepcruise(t.TempDir(), data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || !strings.Contains(all[1].Message, "[warn]") {
		t.Fatalf("unexpected all violations: %+v", all)
	}
}

func TestParseDepcruiseTopLevel(t *testing.T) {
	data := []byte(`{"violations":[{"type":"cycle","from":"src/a.js","to":"src/b.js","rule":{"name":"no-circular","severity":"error"}}]}`)
	out, total, _, err := parseDepcruise(t.TempDir(), data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || total != 1 || !strings.Contains(out[0].Message, "no-circular") {
		t.Fatalf("unexpected violations: %+v", out)
	}
}

func TestDepcruiseRuns(t *testing.T) {
	requirePOSIXShell(t)
	dir := t.TempDir()
	script := filepath.Join(dir, "fake-depcruise")
	body := `#!/bin/sh
cat <<'JSON'
{"summary":{"violations":[{"type":"dependency","from":"a.js","to":"b.js","rule":{"name":"no-a-to-b","severity":"error"}}],"error":1,"advisedExitCode":1}}
JSON
exit 1
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	check := config.Check{
		Name:      "no-a-to-b",
		Adapter:   "depcruise",
		Paths:     []string{"**/*.js"},
		Depcruise: config.DepcruiseConfig{Bin: script, Config: "rules.js"},
	}
	res, err := (Depcruise{}).Run(Context{Root: dir, Files: []string{"a.js"}}, check)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Violations) != 1 {
		t.Fatalf("got %d violations, want 1: %+v", len(res.Violations), res.Violations)
	}
	if res.Violations[0].Check != "no-a-to-b" || res.Violations[0].File != "a.js" {
		t.Fatalf("unexpected violation: %+v", res.Violations[0])
	}
}

func TestDepcruiseAdvisedExitWithoutDetails(t *testing.T) {
	requirePOSIXShell(t)
	dir := t.TempDir()
	script := writeDepcruiseScript(t, dir, `{"summary":{"violations":[],"advisedExitCode":1}}`)
	check := config.Check{
		Name:      "no-a-to-b",
		Adapter:   "depcruise",
		Paths:     []string{"**/*.js"},
		Depcruise: config.DepcruiseConfig{Bin: script},
	}
	res, err := (Depcruise{}).Run(Context{Root: dir, Files: []string{"a.js"}}, check)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Violations) != 1 || !strings.Contains(res.Violations[0].Message, "advised exit 1") {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestDepcruiseSeverityFilterPasses(t *testing.T) {
	requirePOSIXShell(t)
	dir := t.TempDir()
	script := writeDepcruiseScript(t, dir, `{"summary":{"violations":[{"type":"dependency","from":"a.js","to":"b.js","rule":{"name":"warn-rule","severity":"warn"}}],"advisedExitCode":1}}`)
	check := config.Check{
		Name:      "no-a-to-b",
		Adapter:   "depcruise",
		Paths:     []string{"**/*.js"},
		Depcruise: config.DepcruiseConfig{Bin: script, Severity: []string{"error"}},
	}
	res, err := (Depcruise{}).Run(Context{Root: dir, Files: []string{"a.js"}}, check)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Violations) != 0 {
		t.Fatalf("expected filtered result, got %+v", res.Violations)
	}
}

func writeDepcruiseScript(t *testing.T, dir, report string) string {
	t.Helper()
	script := filepath.Join(dir, "fake-depcruise")
	body := "#!/bin/sh\ncat <<'JSON'\n" + report + "\nJSON\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

func TestDepcruiseSkipsWithoutTargets(t *testing.T) {
	check := config.Check{
		Name:    "no-a-to-b",
		Adapter: "depcruise",
		Paths:   []string{"src/**/*.js"},
	}
	res, err := (Depcruise{}).Run(Context{Root: t.TempDir(), Files: []string{"a.py"}}, check)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Skipped {
		t.Fatalf("expected skipped result: %+v", res)
	}
}

func TestDepcruiseMissing(t *testing.T) {
	check := config.Check{
		Name:      "no-a-to-b",
		Adapter:   "depcruise",
		Paths:     []string{"**/*.js"},
		Depcruise: config.DepcruiseConfig{Bin: filepath.Join(t.TempDir(), "nope")},
	}
	if _, err := (Depcruise{}).Run(Context{Root: t.TempDir(), Files: []string{"a.js"}}, check); err == nil {
		t.Fatal("expected error for missing depcruise binary")
	}
}
