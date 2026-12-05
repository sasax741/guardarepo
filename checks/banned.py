"""Adapter: regex-denied patterns. Universal across languages; zero deps.

check = {"name", "deny": [{"pattern", "message"}], "except": ["glob", ...]}
"""
import fnmatch
import re


def run(check, files, root):
    out = []
    deny = check.get("deny", [])
    excepts = check.get("except", [])
    for rel in files:
        if excepts and any(fnmatch.fnmatch(rel, e) for e in excepts):
            continue
        try:
            lines = (root / rel).read_text(errors="replace").splitlines()
        except OSError:
            continue
        for n, line in enumerate(lines, 1):
            for d in deny:
                if re.search(d["pattern"], line):
                    out.append({
                        "check": check["name"],
                        "file": rel,
                        "line": n,
                        "rule": d.get("message", d["pattern"]),
                        "text": line.strip()[:140],
                    })
    return out
