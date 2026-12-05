package glob

import "testing"

func TestMatch(t *testing.T) {
	cases := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"**/*.py", "a.py", true},
		{"**/*.py", "x/y/a.py", true},
		{"*.js", "a.js", true},
		{"*.js", "x/a.js", false},
		{"src/main/java/**/*.java", "src/main/java/A.java", true},
		{"src/main/java/**/*.java", "src/main/java/com/x/A.java", true},
		{"Controllers/**/*.cs", "Controllers/UsersController.cs", true},
		{"Controllers/**/*.cs", "Services/UserService.cs", false},
		{"src/Controller/**/*.php", "src/Controller/UserController.php", true},
		{"src/Controller/**/*.php", "src/Service/UserService.php", false},
		{"**/*.{js,ts}", "a.js", false},
	}
	for _, c := range cases {
		if got := Match(c.pattern, c.path); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestMatchAny(t *testing.T) {
	patterns := []string{"**/*.py", "**/*.js"}
	if !MatchAny(patterns, "src/a.py") {
		t.Fatal("expected python match")
	}
	if MatchAny(patterns, "src/a.go") {
		t.Fatal("expected no match")
	}
}
