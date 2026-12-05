# guardARepo

**¡Guardá tu repo! — the why, enforced.**

Un gate **agent-agnóstico** para repositorios: una sola definición de "correcto"
que cualquier agente (o humano) puede ejecutar antes de terminar.

- **No es un plugin.** Es un comando (`guarda`) + archivos en el repo.
- Funciona con Copilot CLI, Claude Code, Devin, OpenHands, OpenCode, Crush, o a mano.
- El motor es genérico; la política vive en `agentkit.json` y en tus ADRs.

> **Estado: SPIKE.** Esto valida la idea. Antes de producto: binario Go, AST real
> (semgrep / dependency-cruiser), y separación motor/política.

---

## Por qué

Cada agente trae su forma de "terminar". Sin un punto único de enforcement, las
reglas se reescriben por prompt y se olvidan. `guarda` invierte eso:

1. La **verdad del repo** se genera en `AGENTS.md` (layout, reglas, comandos).
2. Las **decisiones** viven en `docs/decisions.md` (humano) y en `agentkit.json`
   (verificable).
3. Cualquier agente corre `guarda` antes de entregar. Un solo exit code.

## Quickstart

```bash
# 1. Traé el motor al repo (como un pre-commit config)
cp -r /ruta/a/guardarepo/{guarda,lib,checks} .

# 2. Definí tu política
cp /ruta/a/guardarepo/agentkit.json.example agentkit.json
#    ... editá paths/checks

# 3. Generá contexto y corré el gate
./guarda ctx      # AGENTS.md + CLAUDE.md + .github/copilot-instructions.md
./guarda          # frescura de contexto + todos los checks
```

O desde una instalación central, apuntando a cualquier repo:

```bash
cd mi-repo && /ruta/a/guardarepo/guarda guard
# o forzá el root:
GUARDA_ROOT=$(pwd) /ruta/a/guardarepo/guarda guard
```

## Comandos

| Comando | Qué hace |
|---|---|
| `guarda` | Verifica frescura de `AGENTS.md` + corre todos los checks |
| `guarda guard` | Solo checks (exit 0/1) |
| `guarda guard --changed` | Solo checks afectados por archivos cambiados |
| `guarda guard --only a,b` | Corre un subconjunto (útil en CI rápido) |
| `guarda guard --json` | Reporte JSON |
| `guarda ctx` | Regenera `AGENTS.md`, symlinks y verifica frescura (`--check`) |

## Modelo

`agentkit.json` declara checks. Cada check elige un **adapter**:

| Adapter | Uso | Ejemplo |
|---|---|---|
| `banned` | Regex prohibido por glob, con `except` | `console.log`, `synchronize: true` |
| `arch` | Fronteras de import (spike: Python) | `services` no importa `libs.infra` |
| `command` | Cualquier herramienta, cualquier lenguaje (exit code) | `npm test`, `go test ./...` |

Campos útiles: `paths` (globs), `except` (globs), `requires` (path que debe existir
o el check se saltea), `always` (corre aunque no haya archivos cambiados).

### Ejemplo

```json
{
  "checks": [
    { "name": "no-console-log", "adapter": "banned",
      "paths": ["apps/**/*.js"],
      "deny": [{ "pattern": "console\\.log\\(", "message": "no console.log" }] },
    { "name": "unit-tests", "adapter": "command", "always": true,
      "command": "npm test" }
  ]
}
```

Mirá `examples/monorepo/` y corré `./demo.sh` para ver PASS → FAIL → scoped.

## Compatibilidad

| Herramienta | Cómo lo usa |
|---|---|
| Copilot CLI / Claude Code / Crush / OpenCode | `AGENTS.md` + correr `guarda` |
| Devin / OpenHands | Igual: comando shell + `AGENTS.md` como contexto |
| Humano | `./guarda` antes del PR |
| CI | `guarda guard --only ...` o el gate completo |

No hay integración por-agente: mismo comando, mismo archivo, mismo resultado.

## Límites (honestos)

- `banned` es regex: puede marcar un patrón dentro de un comentario. Producto → AST.
- `arch` hoy solo entiende imports de Python. Producto → dependency-cruiser / ArchUnit.
- El motor es Python (spike). Producto → binario Go estático para correr en cualquier sandbox sin runtime.
- `--changed` compara contra el índice git.

## Layout

```
guarda                  # entrypoint
lib/runner.py           # motor: config → adapters → reporte
lib/agents_md.py        # genera AGENTS.md + symlinks
checks/{banned,arch,command}.py
examples/monorepo/      # repo de ejemplo autocontenido (JS + Python)
examples/springboot-crud/  # fixture Java/Spring Boot (static checks, sin JDK)
examples/dotnet-crud/      # fixture ASP.NET Core (static checks, sin SDK)
examples/php-crud/         # fixture PHP 8 + PDO (static checks, sin PHP)
mvp/                    # MVP en Go: binario único, stdlib, tests de paridad
demo.sh                 # PASS → inyecta violaciones → FAIL → restaura
```

## MVP en Go (`mvp/`)

Binario único, solo stdlib. Mismos `agentkit.json`, adapters y salida que el spike.

```bash
cd mvp
make test
make build
./bin/guarda guard --root ../examples/php-crud
```

Cubre `banned`, `arch`, `command`, `--changed`, `--only`, `--json`, `ctx` con
symlinks, y tests de paridad contra los 4 fixtures. Ver [`mvp/README.md`](mvp/README.md).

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

1. Binario Go único (`guarda`), sin Python.
2. AST checks: semgrep (multi-lenguaje) + dependency-cruiser (TS) + ArchUnit (JVM).
3. Servidor MCP opcional (`verify`, `decisions_for`).
4. Separar motor genérico (OSS) de política por empresa (config/plugins).

## Licencia

MIT (pendiente de archivo `LICENSE`).
