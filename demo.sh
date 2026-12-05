#!/usr/bin/env bash
# Demo: clean PASS -> inject violations -> FAIL -> scoped run -> restore.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
DEMO="${1:-/tmp/guarda-demo}"

rm -rf "$DEMO"
cp -r "$HERE/examples/monorepo" "$DEMO"
git -C "$DEMO" init -q
git -C "$DEMO" add -A

run() { GUARDA_ROOT="$DEMO" "$HERE/guarda" "$@" || true; }

echo "== 1. limpio =="
run guard

echo
echo "== 2. solo toco apps/web -> scoped =="
printf '\nexport const leak = () => console.log("x");\n' >> "$DEMO/apps/web/src/app.js"
run guard --changed

echo
echo "== 3. agrego violaciones de python -> full =="
printf '\nprint("debug")\n' >> "$DEMO/services/api/main.py"
printf 'from libs.infra import db\n' >> "$DEMO/services/api/main.py"
run guard

echo
echo "== 4. restauro y regenero contexto =="
cp -r "$HERE/examples/monorepo/." "$DEMO/"
run ctx
run guard
