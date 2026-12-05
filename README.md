# guardARepo

**¡Guardá tu repo! — the why, enforced.**

Un gate **agent-agnóstico** para repositorios: una sola definición de "correcto"
que cualquier agente (o humano) puede ejecutar antes de terminar.

- **No es un plugin.** Es un comando (`guarda`) + archivos en el repo.
- Funciona con Copilot CLI, Claude Code, Devin, OpenHands, OpenCode, Crush, o a mano.
- El motor es un **binario Go estático**; la política vive en `agentkit.json` y en tus ADRs.

> **Estado: MVP.** El motor Go cubre `banned`, `arch`, `command`, `semgrep`,
> `--changed`, `--only`, `--json` y la generación de `AGENTS.md`. Falta
> dependency-cruiser/ArchUnit y validación de schema.

---

## Por qué

Cada agente trae su forma de "terminar". Sin un punto único de enforcement, las
reglas se reescriben por prompt y se olvidan. `guarda` invierte eso:

1. La **verdad del repo** se genera en `AGENTS.md` (layout, reglas, comandos).
2. Las **decisiones** viven en `docs/decisions.md` (humano) y en `agentkit.json`
   (verificable).
3. Cualquier agente corre `guarda` antes de entregar. Un solo exit code.

## Quickstart

### Construir

```bash
git clone https://github.com/sasax741/guardarepo
cd guardarepo
make build            # ./bin/guarda
./bin/guarda guard --root examples/php-crud
```

También podés instalarlo en el `PATH`:

```bash
go install github.com/sasax741/guardarepo/cmd/guarda@latest
```

### Adoptarlo en tu repo

```bash
cp /ruta/a/guardarepo/bin/guarda .
cp /ruta/a/guardarepo/agentkit.json.example agentkit.json
./guarda ctx      # AGENTS.md + CLAUDE.md + .github/copilot-instructions.md
./guarda          # frescura de contexto + todos los checks
```

O apuntando a cualquier repo sin copiar nada:

```bash
cd mi-repo && /ruta/a/guardarepo/bin/guarda guard
# o forzá el root:
GUARDA_ROOT=$(pwd) /ruta/a/guardarepo/bin/guarda guard
```

## Comandos

| Comando | Qué hace |
|---|---|
| `guarda` | Verifica frescura de `AGENTS.md` + corre todos los checks |
| `guarda guard` | Solo checks (exit 0/1) |
| `guarda guard --changed` | Solo checks afectados por archivos cambiados |
| `guarda guard --only a,b` | Corre un subconjunto (útil en CI rápido) |
| `guarda guard --json` | Reporte JSON |
| `guarda ctx` | Regenera `AGENTS.md` y symlinks (`--check` solo verifica) |

`--root` (o `GUARDA_ROOT`) apunta a cualquier repo; si no, usa la raíz git o el
directorio actual.

## Modelo

`agentkit.json` declara checks. Cada check elige un **adapter**:

| Adapter | Uso | Ejemplo |
|---|---|---|
| `banned` | Regex prohibido por glob, con `except` | `console.log`, `synchronize: true` |
| `arch` | Fronteras de import (`deny` o `rule.forbidImport`) | `services` no importa `libs.infra` |
| `semgrep` | Reglas semgrep (AST multi-lenguaje) | `eval(...)` en JS, `ddl-auto` en YAML |
| `command` | Cualquier herramienta, cualquier lenguaje (exit code) | `npm test`, `go test ./...` |

Campos útiles: `paths` (globs), `except` (globs), `requires` (path que debe existir
o el check se saltea), `always` (corre aunque no haya archivos cambiados),
`timeout`.

### Ejemplo

```json
{
  "checks": [
    { "name": "no-console-log", "adapter": "banned",
      "paths": ["apps/**/*.js"],
      "deny": [{ "pattern": "console\\.log\\(", "message": "no console.log" }] },
    { "name": "unit-tests", "adapter": "command", "always": true,
      "command": "npm test" },
    { "name": "no-eval", "adapter": "semgrep",
      "paths": ["src/**/*.js"],
      "semgrep": { "config": ".semgrep.yml", "severity": ["ERROR"] } }
  ]
}
```

Mirá `examples/monorepo/` y corré `./demo.sh` para ver PASS → FAIL → scoped → restore.

## Compatibilidad

| Herramienta | Cómo lo usa |
|---|---|
| Copilot CLI / Claude Code / Crush / OpenCode | `AGENTS.md` + correr `guarda` |
| Devin / OpenHands | Igual: comando shell + `AGENTS.md` como contexto |
| Humano | `guarda` antes del PR |
| CI | `guarda guard --only ...` o el gate completo |

No hay integración por-agente: mismo comando, mismo archivo, mismo resultado.

## Límites (honestos)

- `banned` es regex: puede marcar un patrón dentro de un comentario. Para AST real
  usá el adapter `semgrep` (requiere el binario en `PATH`).
- `arch` hoy solo entiende imports de Python. Producto → dependency-cruiser / ArchUnit.
- `semgrep` no se instala solo: si falta el binario, el check falla con un mensaje
  accionable en vez de saltearse.
- `--changed` compara contra `HEAD` en git (incluye archivos untracked).
- El binario no firma `agentkit.json`: la política es tan confiable como el repo.

## Layout

```
cmd/guarda/main.go      # CLI
internal/config/        # carga y valida agentkit.json
internal/engine/        # discovery, --changed, reporte
internal/adapters/      # banned, arch, command
internal/ctx/           # AGENTS.md + symlinks
internal/glob/          # globs **, *, ?
examples/monorepo/      # repo de ejemplo autocontenido (JS + Python)
examples/springboot-crud/  # fixture Java 21 / Spring Boot
examples/dotnet-crud/      # fixture .NET 8
examples/php-crud/         # fixture PHP 8
examples/semgrep-js/       # fixture AST con semgrep (requiere el binario)
demo.sh                 # PASS → inyecta violaciones → FAIL → restaura
```

## Fixtures funcionales (Docker)

Cada API de ejemplo corre **sin instalar el runtime local**:

| Fixture | Stack (LTS) | Puerto |
|---|---|---|
| `examples/php-crud` | PHP 8.3 | `localhost:18080` |
| `examples/springboot-crud` | Java 21 / Spring Boot 3 | `localhost:18081` |
| `examples/dotnet-crud` | .NET 8 / ASP.NET Core | `localhost:18082` |

```bash
cd examples/php-crud && docker compose up --build -d
curl -s localhost:18080/api/users
```

## Roadmap

1. ~~Binario Go único (`guarda`), sin Python~~ ✅
2. AST checks: ~~semgrep~~ ✅; dependency-cruiser (TS) y ArchUnit (JVM).
3. Validación de `agentkit.json` con schema embebido.
4. `--format sarif` para CI/code scanning.
5. Servidor MCP opcional (`verify`, `decisions_for`).
6. Separar motor genérico (OSS) de política por empresa (config/plugins).

## Licencia

MIT (pendiente de archivo `LICENSE`).
