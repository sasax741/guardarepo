"""Adapter: architecture import rule (Python only, spike-grade).

check = {"name", "rule": {"forbidImport": "libs.infra"}}
Real version wraps dependency-cruiser / import-linter / ArchUnit instead.
"""
import re

_PY_IMPORT = re.compile(r"(?:from\s+([\w\.]+)|import\s+([\w\.]+))")


def run(check, files, root):
    out = []
    forbid = check["rule"]["forbidImport"]
    for rel in files:
        if not rel.endswith(".py"):
            continue
        try:
            lines = (root / rel).read_text(errors="replace").splitlines()
        except OSError:
            continue
        for n, line in enumerate(lines, 1):
            m = _PY_IMPORT.match(line.strip())
            if not m:
                continue
            mod = m.group(1) or m.group(2)
            if mod == forbid or mod.startswith(forbid + "."):
                out.append({
                    "check": check["name"],
                    "file": rel,
                    "line": n,
                    "rule": f"must not import {forbid}",
                    "text": line.strip()[:140],
                })
    return out
