package adapters

import (
	"reflect"
	"runtime"
	"testing"

	"github.com/sasax741/guardarepo/internal/config"
)

func requirePOSIXShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake command uses a POSIX shell script")
	}
}

func TestShellFor(t *testing.T) {
	tests := []struct {
		goos string
		want string
		args []string
	}{
		{"linux", "sh", []string{"-c", "npm test"}},
		{"darwin", "sh", []string{"-c", "npm test"}},
		{"windows", "cmd", []string{"/C", "npm test"}},
	}
	for _, tt := range tests {
		shell, args := shellFor(tt.goos, "npm test")
		if shell != tt.want || !reflect.DeepEqual(args, tt.args) {
			t.Fatalf("%s: got %s %v, want %s %v", tt.goos, shell, args, tt.want, tt.args)
		}
	}
}

func TestCommandFor(t *testing.T) {
	check := config.Check{Command: "npm test", CommandWindows: "npm.cmd test"}
	if got := commandFor("linux", check); got != "npm test" {
		t.Fatalf("linux: got %q", got)
	}
	if got := commandFor("windows", check); got != "npm.cmd test" {
		t.Fatalf("windows override: got %q", got)
	}
	check.CommandWindows = ""
	if got := commandFor("windows", check); got != "npm test" {
		t.Fatalf("windows fallback: got %q", got)
	}
}

func TestCommandRunsInRoot(t *testing.T) {
	dir := t.TempDir()
	res, err := (Command{}).Run(Context{Root: dir}, config.Check{
		Name: "check-go", Adapter: "command", Command: "go version",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Violations) != 0 {
		t.Fatalf("unexpected violations: %+v", res.Violations)
	}
}
