package buildinfo

import (
	"strings"
	"testing"
)

func TestString(t *testing.T) {
	got := String()
	for _, want := range []string{"guarda ", Version, Commit, Date} {
		if !strings.Contains(got, want) {
			t.Fatalf("String() = %q, want containing %q", got, want)
		}
	}
}
