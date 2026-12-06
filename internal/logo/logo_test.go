package logo

import (
	"strings"
	"testing"
)

func TestRenderPlain(t *testing.T) {
	out := Render(false)
	if !strings.HasPrefix(out, Art) {
		t.Fatal("plain logo should start with the art")
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("plain logo must not contain ANSI escapes")
	}
	if !strings.Contains(out, tagline) {
		t.Fatal("plain logo should include the tagline")
	}
}

func TestRenderColor(t *testing.T) {
	out := Render(true)
	if !strings.Contains(out, "\x1b[38;5;120m") || !strings.Contains(out, "\x1b[38;5;29m") {
		t.Fatalf("missing green gradient: %q", out)
	}
	if strings.Count(out, "\x1b[0m") != 7 {
		t.Fatalf("expected six lines plus tagline reset, got %d", strings.Count(out, "\x1b[0m"))
	}
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if line != "" && !strings.Contains(line, "\x1b[") {
			t.Fatalf("uncoloured line: %q", line)
		}
	}
}

func TestColorDisabledByEnv(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if ColorEnabled() {
		t.Fatal("NO_COLOR must disable colour")
	}
	if EnabledForRun() {
		t.Fatal("NO_COLOR must disable the logo")
	}
}
