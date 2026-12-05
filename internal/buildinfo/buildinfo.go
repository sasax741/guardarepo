package buildinfo

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func String() string {
	return "guarda " + Version + " (" + Commit + ", " + Date + ")"
}
