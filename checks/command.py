"""Adapter: generic command escape hatch. Any tool, any language: exit 0 = pass.

check = {"name", "command": "make test"}
"""
import subprocess


def run(check, files, root):
    r = subprocess.run(check["command"], shell=True, cwd=root,
                       capture_output=True, text=True)
    if r.returncode == 0:
        return []
    tail = (r.stdout + r.stderr).strip().splitlines()[-8:]
    return [{
        "check": check["name"],
        "file": "-",
        "line": 0,
        "rule": f"command failed: {check['command']}",
        "text": " | ".join(tail)[:300],
    }]
