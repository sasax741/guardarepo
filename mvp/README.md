# guarda MVP (Go)

Binario único, solo stdlib. Es la base del `guarda` definitivo; el spike en
Python sigue siendo la referencia de comportamiento.

## Build y tests

```bash
make test        # go test ./...
make build       # ./bin/guarda
```

## Uso

```bash
./bin/guarda guard --root ../examples/php-crud
./bin/guarda guard --root ../examples/php-crud --json
./bin/guarda guard --root ../examples/php-crud --changed
./bin/guarda guard --root ../examples/php-crud --only no-var-dump
./bin/guarda ctx   --root ../examples/php-crud
./bin/guarda ctx   --root ../examples/php-crud --check
```

`--root` también se puede fijar con `GUARDA_ROOT`; si no, usa la raíz del repo
git o el directorio actual.

## Paridad con el spike

Ya cubierto:

- `agentkit.json`: `banned`, `arch` (`deny` y `rule.forbidImport`), `command`
  (`always`, `requires`, `timeout`).
- Globs `**`, `*`, `?`, `except`.
- `--changed` (git diff + untracked), `--only`, `--json`.
- `AGENTS.md` + symlinks `CLAUDE.md`, `CRUSH.md`, `.github/copilot-instructions.md`.
- Detección de lenguaje: JS/TS, Python, Go, Rust, Java/Kotlin, C#/.NET, PHP.
- Tests de paridad contra `examples/{monorepo,springboot-crud,dotnet-crud,php-crud}`.

Pendiente para el MVP real:

- AST real (semgrep / ArchUnit / dependency-cruiser).
- Validación de schema con `jsonschema` embebido.
- SARIF y `--format`.
- `guarda init`, watch, servidor MCP.
