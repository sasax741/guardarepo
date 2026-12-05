#!/usr/bin/env python3
"""guarda — agent-agnostic repo gate. SPIKE: throwaway, redesign before productizing.

Design:
  - Adapters live in TOOL_DIR/checks/<adapter>.py and expose run(check, files, root).
  - The target repo is the git top-level of the current directory (or $GUARDA_ROOT).
  - The engine only reads config and shells out: language- and agent-agnostic.
"""
import argparse
import importlib.util
import json
import os
import re
import subprocess
import sys
from pathlib import Path

TOOL_DIR = Path(__file__).resolve().parent.parent
EXCLUDE_DIRS = {
    ".git", "node_modules", ".venv", "venv", "env", "dist", "build",
    "target", "vendor", ".next", "__pycache__", ".idea", ".mypy_cache",
}


def find_root():
    env = os.environ.get("GUARDA_ROOT")
    if env:
        return Path(env).resolve()
    r = subprocess.run(["git", "rev-parse", "--show-toplevel"],
                       capture_output=True, text=True)
    if r.returncode == 0 and r.stdout.strip():
        return Path(r.stdout.strip()).resolve()
    return Path.cwd().resolve()


ROOT = find_root()


def load_config():
    return json.loads((ROOT / "agentkit.json").read_text())


def glob_to_re(pat: str) -> re.Pattern:
    out, i = ["^"], 0
    while i < len(pat):
        c = pat[i]
        if c == "*":
            if i + 1 < len(pat) and pat[i + 1] == "*":
                out.append(".*")
                i += 2
                if i < len(pat) and pat[i] == "/":
                    i += 1
                continue
            out.append("[^/]*")
        elif c == "?":
            out.append("[^/]")
        else:
            out.append(re.escape(c))
        i += 1
    out.append("$")
    return re.compile("".join(out))


def matches(rel: str, globs) -> bool:
    return any(glob_to_re(g).match(rel) for g in globs)


def repo_files():
    files = []
    for p in ROOT.rglob("*"):
        if not p.is_file():
            continue
        rel = p.relative_to(ROOT)
        if set(rel.parts[:-1]) & EXCLUDE_DIRS:
            continue
        rs = rel.as_posix()
        if rs.endswith((".pyc", ".bak")):
            continue
        files.append(rs)
    return sorted(files)


def changed_files():
    diff = subprocess.run(["git", "-C", str(ROOT), "diff", "--name-only"],
                          capture_output=True, text=True)
    if diff.returncode != 0:
        return None
    out = [l for l in diff.stdout.splitlines() if l.strip()]
    others = subprocess.run(
        ["git", "-C", str(ROOT), "ls-files", "--others", "--exclude-standard"],
        capture_output=True, text=True)
    out += [l for l in others.stdout.splitlines() if l.strip()]
    return list(dict.fromkeys(out))


def load_adapter(name):
    path = TOOL_DIR / "checks" / f"{name}.py"
    spec = importlib.util.spec_from_file_location(f"adapter_{name}", path)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def main():
    ap = argparse.ArgumentParser(prog="guarda guard", description="run repo checks")
    ap.add_argument("--changed", action="store_true", help="scope to files changed in git")
    ap.add_argument("--json", action="store_true", help="emit JSON report to stdout")
    ap.add_argument("--only", default=None, help="comma-separated check names to run")
    args = ap.parse_args()

    cfg = load_config()
    scope = repo_files()
    if args.changed:
        ch = changed_files()
        if ch is None:
            print("warning: not a git repo; --changed ignored", file=sys.stderr)
        else:
            scope = ch

    violations, ran, skipped = [], [], []
    only = set(args.only.split(",")) if args.only else None
    for chk in cfg["checks"]:
        name, adapter = chk["name"], chk["adapter"]
        if only and name not in only:
            skipped.append(f"{name} (filtered)")
            continue
        paths = chk.get("paths")
        applicable = [f for f in scope if matches(f, paths)] if paths else list(scope)
        req = chk.get("requires")
        if req and not (ROOT / req).exists():
            skipped.append(f"{name} (missing {req})")
            continue
        always = adapter == "command" or chk.get("always", False)
        if args.changed and paths and not applicable and not always:
            skipped.append(name)
            continue
        ran.append(name)
        violations.extend(load_adapter(adapter).run(chk, applicable, ROOT))

    fails = len(violations)
    report = {"ok": fails == 0, "root": str(ROOT), "checks_run": ran,
              "checks_skipped": skipped, "violations": violations}
    if args.json:
        print(json.dumps(report, indent=2))
    else:
        for v in violations:
            loc = v["file"] if v["line"] == 0 else f'{v["file"]}:{v["line"]}'
            print(f"  x [{v['check']}] {loc}  {v['rule']}")
            if v.get("text"):
                print(f"      {v['text']}")
        print()
        print(f"root: {ROOT}")
        print(f"ran: {', '.join(ran) or '-'}")
        if skipped:
            print(f"skipped: {', '.join(skipped)}")
        print(f"\n{'FAIL' if fails else 'PASS'} - {fails} violation(s)")

    if (ROOT / ".git").exists() or (ROOT / "agentkit.json").exists():
        try:
            (ROOT / "guarda-report.json").write_text(json.dumps(report, indent=2))
        except OSError:
            pass
    sys.exit(1 if fails else 0)


if __name__ == "__main__":
    main()
