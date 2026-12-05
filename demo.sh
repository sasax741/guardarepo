#!/usr/bin/env bash
# Demo: clean PASS -> scoped FAIL -> full FAIL -> restore PASS.
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
DEMO="${1:-/tmp/guarda-demo}"
BIN="$HERE/bin/guarda"

if [ ! -x "$BIN" ]; then
  echo "building $BIN" >&2
  (cd "$HERE" && go build -o bin/guarda ./cmd/guarda)
fi

rm -rf "$DEMO"
cp -r "$HERE/examples/monorepo" "$DEMO"
git -C "$DEMO" init -q
git -C "$DEMO" -c user.name=demo -c user.email=demo@example.com add -A
git -C "$DEMO" -c user.name=demo -c user.email=demo@example.com commit -q -m "demo baseline"

run() { "$BIN" "$@" --root "$DEMO" || true; }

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
run
