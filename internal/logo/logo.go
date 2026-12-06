package logo

import (
	"os"
	"strconv"
	"strings"
)

// Art is the character logo shared by the CLI and the documentation artwork.
const Art = `   ██████╗ ██╗   ██╗ █████╗ ██████╗ ██████╗  █████╗
  ██╔════╝ ██║   ██║██╔══██╗██╔══██╗██╔══██╗██╔══██╗
  ██║  ███╗██║   ██║███████║██████╔╝██║  ██║███████║
  ██║   ██║██║   ██║██╔══██║██╔══██╗██║  ██║██╔══██║
  ╚██████╔╝╚██████╔╝██║  ██║██║  ██║██████╔╝██║  ██║
   ╚═════╝  ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═════╝ ╚═╝  ╚═╝`

const tagline = "guardá tu repo — the why, enforced."

// Shades go from mint to deep green, one per logo line.
var shades = [6]int{120, 84, 48, 41, 35, 29}

// Render returns the logo with an optional 256-colour green gradient.
func Render(color bool) string {
	if !color {
		return Art + "\n" + tagline + "\n\n"
	}

	lines := strings.Split(Art, "\n")
	var b strings.Builder
	for i, line := range lines {
		// SGR 38;5;N selects a 256-colour foreground on ANSI terminals.
		b.WriteString("\x1b[38;5;")
		b.WriteString(strconv.Itoa(shades[i%len(shades)]))
		b.WriteString("m")
		b.WriteString(line)
		b.WriteString("\x1b[0m\n")
	}
	b.WriteString("\x1b[2;38;5;42m")
	b.WriteString(tagline)
	b.WriteString("\x1b[0m\n\n")
	return b.String()
}

// ColorEnabled reports whether stdout should receive ANSI colours.
func ColorEnabled() bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	return isTerminal(os.Stdout)
}

// EnabledForRun keeps the logo out of machine-readable or piped output.
func EnabledForRun() bool {
	if os.Getenv("GUARDA_NO_LOGO") != "" || os.Getenv("NO_COLOR") != "" {
		return false
	}
	return isTerminal(os.Stdout)
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
