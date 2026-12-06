package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/sasax741/guardarepo/internal/adapters"
	"github.com/sasax741/guardarepo/internal/buildinfo"
	"github.com/sasax741/guardarepo/internal/config"
	"github.com/sasax741/guardarepo/internal/ctx"
	"github.com/sasax741/guardarepo/internal/engine"
	"github.com/sasax741/guardarepo/internal/logo"
	"github.com/sasax741/guardarepo/internal/mcp"
	"github.com/sasax741/guardarepo/internal/sarif"
	"github.com/sasax741/guardarepo/internal/scaffold"
	"github.com/sasax741/guardarepo/internal/schema"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	command := "all"
	if len(args) > 0 {
		switch args[0] {
		case "guard", "ctx", "all", "init", "validate", "schema", "version", "mcp", "policy":
			command = args[0]
			args = args[1:]
		case "help", "-h", "--help":
			printUsage()
			return 0
		default:
			if !strings.HasPrefix(args[0], "-") {
				fmt.Fprintf(os.Stderr, "guarda: unknown command %q\n\n", args[0])
				printUsage()
				return 2
			}
		}
	}
	switch command {
	case "guard":
		return runGuard(args)
	case "ctx":
		return runCtx(args)
	case "init":
		return runInit(args)
	case "validate":
		return runValidate(args)
	case "schema":
		return runSchema(args)
	case "version":
		return runVersion(args)
	case "mcp":
		return runMCP(args)
	case "policy":
		return runPolicy(args)
	default:
		return runAll(args)
	}
}

func runGuard(args []string) int {
	fs := flag.NewFlagSet("guard", flag.ContinueOnError)
	rootFlag := fs.String("root", "", "repository root")
	changed := fs.Bool("changed", false, "only checks affected by changed files")
	base := fs.String("base", "", "git ref for --changed (default HEAD)")
	only := fs.String("only", "", "comma-separated check names")
	formatFlag := fs.String("format", "text", "output format: text, json, sarif")
	jsonOut := fs.Bool("json", false, "JSON output (alias for --format json)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	format, err := resolveFormat(*formatFlag, *jsonOut)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	root, err := resolveRoot(*rootFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	printLogo(format)
	report, err := engine.Run(options(root, *changed, *base, *only))
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	if code := writeReport(report, format); code != 0 {
		return code
	}
	if report.Pass() {
		return 0
	}
	return 1
}

func runAll(args []string) int {
	fs := flag.NewFlagSet("all", flag.ContinueOnError)
	rootFlag := fs.String("root", "", "repository root")
	changed := fs.Bool("changed", false, "only checks affected by changed files")
	base := fs.String("base", "", "git ref for --changed (default HEAD)")
	only := fs.String("only", "", "comma-separated check names")
	formatFlag := fs.String("format", "text", "output format: text, json, sarif")
	jsonOut := fs.Bool("json", false, "JSON output (alias for --format json)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	format, err := resolveFormat(*formatFlag, *jsonOut)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	root, err := resolveRoot(*rootFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	printLogo(format)
	report, err := engine.Run(options(root, *changed, *base, *only))
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}

	stale := false
	if fresh, err := ctx.Check(root); err == nil && !fresh {
		stale = true
	}
	if stale && format != "text" {
		report.Violations = append(report.Violations, adapters.Violation{
			Check:   "context-stale",
			Message: "AGENTS.md is stale; run `guarda ctx`",
		})
	}
	if code := writeReport(report, format); code != 0 {
		return code
	}
	if stale && format == "text" {
		fmt.Fprintln(os.Stderr, "\ncontext stale: run `guarda ctx`")
	}
	if report.Pass() && !stale {
		return 0
	}
	return 1
}

func runCtx(args []string) int {
	fs := flag.NewFlagSet("ctx", flag.ContinueOnError)
	rootFlag := fs.String("root", "", "repository root")
	check := fs.Bool("check", false, "only check freshness")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	root, err := resolveRoot(*rootFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	if *check {
		fresh, err := ctx.Check(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, "guarda:", err)
			return 2
		}
		if fresh {
			fmt.Println("  ok context fresh")
			return 0
		}
		fmt.Println("  x context stale: run `guarda ctx`")
		return 1
	}
	if err := ctx.Write(root); err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	fmt.Println("  ok AGENTS.md regenerated (root + packages + symlinks)")
	return 0
}

func runInit(args []string) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	rootFlag := fs.String("root", "", "repository root")
	force := fs.Bool("force", false, "overwrite agentkit.json")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	root, err := resolveRoot(*rootFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	res, err := scaffold.Init(root, *force)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 1
	}
	fmt.Printf("  ok agentkit.json (%d checks: %s)\n", res.Checks, strings.Join(res.Languages, ", "))
	if res.DecisionsCreated {
		fmt.Println("  ok docs/decisions.md")
	}
	if err := ctx.Write(root); err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	fmt.Println("  ok AGENTS.md + symlinks")
	return 0
}

func runValidate(args []string) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	rootFlag := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	root, err := resolveRoot(*rootFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	cfg, err := config.Load(filepath.Join(root, "agentkit.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 1
	}
	fmt.Printf("  ok agentkit.json (%d checks)\n", len(cfg.Checks))
	return 0
}

func runPolicy(args []string) int {
	fs := flag.NewFlagSet("policy", flag.ContinueOnError)
	rootFlag := fs.String("root", "", "repository root")
	jsonOut := fs.Bool("json", false, "print effective policy as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	root, err := resolveRoot(*rootFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	path := filepath.Join(root, "agentkit.json")
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 1
	}
	if *jsonOut {
		eff := *cfg
		eff.Extends = nil
		eff.Sources = nil
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(eff); err != nil {
			fmt.Fprintln(os.Stderr, "guarda:", err)
			return 1
		}
		return 0
	}
	fmt.Printf("policy: %s\n", displayPath(root, path))
	fmt.Println("sources:")
	for _, src := range cfg.Sources {
		fmt.Printf("  %s\n", displayPath(root, src))
	}
	fmt.Printf("checks (%d):\n", len(cfg.Checks))
	for _, ch := range cfg.Checks {
		src := ch.Source
		if src == "" {
			src = path
		}
		fmt.Printf("  %-28s <- %s\n", ch.Name, displayPath(root, src))
	}
	return 0
}

func displayPath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func runSchema(args []string) int {
	fs := flag.NewFlagSet("schema", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	fmt.Print(string(schema.JSON))
	return 0
}

func runVersion(args []string) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	fmt.Println(buildinfo.String())
	return 0
}

func runMCP(args []string) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	rootFlag := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	root, err := resolveRoot(*rootFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "guarda:", err)
		return 2
	}
	if err := mcp.New(root, buildinfo.Version).Serve(context.Background(), os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "guarda mcp:", err)
		return 1
	}
	return 0
}

func printLogo(format string) {
	if format != "text" || !logo.EnabledForRun() {
		return
	}
	fmt.Print(logo.Render(logo.ColorEnabled()))
}

func printUsage() {
	fmt.Print(logo.Render(logo.ColorEnabled()))
	fmt.Print(`guarda - agent-agnostic repo gate

usage:
  guarda [--root DIR] [--changed] [--base REF] [--only a,b] [--format text|json|sarif]
  guarda guard [--root DIR] [--changed] [--base REF] [--only a,b] [--format text|json|sarif]
  guarda ctx [--root DIR] [--check]
  guarda init [--root DIR] [--force]
  guarda validate [--root DIR]
  guarda schema
  guarda version
  guarda mcp [--root DIR]
  guarda policy [--root DIR] [--json]
`)
}

func resolveFormat(format string, jsonOut bool) (string, error) {
	if jsonOut {
		if format != "text" && format != "json" {
			return "", fmt.Errorf("--json conflicts with --format %s", format)
		}
		return "json", nil
	}
	switch format {
	case "text", "json", "sarif":
		return format, nil
	default:
		return "", fmt.Errorf("unknown format %q (use text, json or sarif)", format)
	}
}

func writeReport(r *engine.Report, format string) int {
	switch format {
	case "text":
		printReport(r)
	case "json":
		out, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "guarda:", err)
			return 2
		}
		fmt.Println(string(out))
	case "sarif":
		out, err := sarif.Build(r)
		if err != nil {
			fmt.Fprintln(os.Stderr, "guarda:", err)
			return 2
		}
		fmt.Print(string(out))
	default:
		fmt.Fprintf(os.Stderr, "guarda: unknown format %q (use text, json or sarif)\n", format)
		return 2
	}
	return 0
}

func options(root string, changed bool, base, only string) engine.Options {
	opts := engine.Options{Root: root, Changed: changed, Base: base}
	for _, name := range strings.Split(only, ",") {
		if name = strings.TrimSpace(name); name != "" {
			opts.Only = append(opts.Only, name)
		}
	}
	return opts
}

func resolveRoot(flagVal string) (string, error) {
	if flagVal != "" {
		return filepath.Abs(flagVal)
	}
	if env := os.Getenv("GUARDA_ROOT"); env != "" {
		return filepath.Abs(env)
	}
	if out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output(); err == nil {
		return strings.TrimSpace(string(out)), nil
	}
	return os.Getwd()
}

func printReport(r *engine.Report) {
	for _, v := range r.Violations {
		switch {
		case v.File != "" && v.Line > 0:
			fmt.Printf("  x [%s] %s:%d  %s\n", v.Check, v.File, v.Line, v.Message)
		case v.File != "":
			fmt.Printf("  x [%s] %s  %s\n", v.Check, v.File, v.Message)
		default:
			fmt.Printf("  x [%s]  %s\n", v.Check, v.Message)
		}
		if v.Snippet != "" {
			fmt.Printf("      %s\n", strings.ReplaceAll(v.Snippet, "\n", "\n      "))
		}
	}
	fmt.Printf("\nroot: %s\n", r.Root)
	fmt.Printf("ran: %s\n", strings.Join(r.Ran, ", "))
	if len(r.Skipped) > 0 {
		fmt.Printf("skipped: %s\n", strings.Join(r.Skipped, ", "))
	}
	if r.Pass() {
		fmt.Println("\nPASS - 0 violation(s)")
	} else {
		fmt.Printf("\nFAIL - %d violation(s)\n", len(r.Violations))
	}
}
