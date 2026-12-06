# guardARepo

<p align="center">
  <img src="docs/logo.svg" width="680" alt="guarda — guardá tu repo, the why enforced">
</p>

**¡Guardá tu repo! — the why, enforced.**

Un gate **agent-agnóstico** para repositorios: una sola definición de "correcto"
que cualquier agente (o humano) puede ejecutar antes de terminar.

- **No es un plugin.** Es un comando (`guarda`) + archivos en el repo.
- Funciona con Copilot CLI, Claude Code, Devin, OpenCode, Crush, o a mano.
- El motor es un **binario Go estático**; la política vive en `agentkit.json` y en tus ADRs.

> **Estado: MVP.** El motor Go cubre `banned`, `arch` (Python, TS/JS,
> Java/Kotlin, C#), `command`, `semgrep`, `depcruise`, `init`, `validate`,
> `--changed`, `--only`, `--format sarif`, `mcp`, `policy` y `AGENTS.md`.
> ArchUnit se integra con `command` (es una librería JUnit, no un CLI).

---

## Por qué

Cada agente trae su forma de "terminar". Sin un punto único de enforcement, las
reglas se reescriben por prompt y se olvidan. `guarda` invierte eso:

1. La **verdad del repo** se genera en `AGENTS.md` (layout, reglas, comandos).
2. Las **decisiones** viven en `docs/decisions.md` (humano) y en `agentkit.json`
   (verificable).
3. Cualquier agente corre `guarda` antes de entregar. Un solo exit code.

## Quickstart

### Instalación en una línea

Linux/macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/sasax741/guardarepo/main/install.sh | sh
```

Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/sasax741/guardarepo/main/install.ps1 | iex
```

El instalador baja la última release, verifica el SHA-256 contra `checksums.txt`
y deja el binario en `~/.local/bin` (Linux/macOS) o `%USERPROFILE%\bin`
(Windows). Para fijar versión o destino:

```bash
curl -fsSL https://raw.githubusercontent.com/sasax741/guardarepo/main/install.sh \
  | sh -s -- --version v1.0.0 --install-dir "$HOME/bin"
```

```powershell
$env:GUARDA_VERSION = "v1.0.0"
$env:GUARDA_INSTALL_DIR = "$env:USERPROFILE\bin"
irm https://raw.githubusercontent.com/sasax741/guardarepo/main/install.ps1 | iex
```

Si preferís revisar el script antes de ejecutarlo:

```bash
curl -fsSLO https://raw.githubusercontent.com/sasax741/guardarepo/main/install.sh
sh install.sh
```

También podés usar `--help` para ver las opciones.

### Primeros pasos después de instalar

**1. Verificá que el binario esté disponible:**

```bash
guarda version
```

Si dice `command not found`, abrí una terminal nueva o agregá el directorio de
instalación al `PATH`:

```bash
export PATH="$HOME/.local/bin:$PATH"   # Linux/macOS; podés dejarlo en ~/.bashrc o ~/.zshrc
```

En Windows, cerrá y abrí PowerShell de nuevo: el instalador ya agregó
`%USERPROFILE%\bin` al `PATH` del usuario.

**2. Inicializá tu repo:**

```bash
cd mi-repo
guarda init      # detecta el stack: agentkit.json, docs/decisions.md, AGENTS.md y enlaces
guarda           # valida contexto + todos los checks
```

`init` no pisa un `agentkit.json` existente (`--force` para regenerarlo). Si tu
stack no se detecta, partí de `agentkit.json.example`.

**3. Commiteá los archivos generados:**

```bash
git add agentkit.json AGENTS.md docs/decisions.md \
        CLAUDE.md CRUSH.md .github/copilot-instructions.md
git commit -m "chore: add repo guardrails"
```

**4. Uso diario:**

```bash
guarda                                      # contexto + todos los checks
guarda guard                                # solo checks
guarda guard --changed                      # solo lo afectado por tus cambios
guarda guard --changed --base origin/main   # en un PR o CI
guarda --help                               # ayuda completa
```

Cuando cambie el stack o el layout del repo, regenerá el contexto con
`guarda ctx`; `guarda ctx --check` verifica que esté fresco.

### Instalación manual paso a paso

**1. Descargá el binario correcto** desde
[Releases](https://github.com/sasax741/guardarepo/releases). Elegí según tu
sistema y arquitectura:

| Sistema | Archivo |
|---|---|
| Linux x86_64 | `guarda_<version>_linux_amd64.tar.gz` |
| Linux ARM64 | `guarda_<version>_linux_arm64.tar.gz` |
| macOS Intel | `guarda_<version>_darwin_amd64.tar.gz` |
| macOS Apple Silicon | `guarda_<version>_darwin_arm64.tar.gz` |
| Windows x86_64 | `guarda_<version>_windows_amd64.zip` |
| Windows ARM64 | `guarda_<version>_windows_arm64.zip` |

**2. Descomprimí y dejá `guarda` en el `PATH`.**

Linux/macOS (cambiá el nombre del archivo por el que bajaste):

```bash
tar -xzf guarda_1.0.0_linux_amd64.tar.gz
chmod +x guarda
mkdir -p ~/.local/bin
install -m 755 guarda ~/.local/bin/guarda
export PATH="$HOME/.local/bin:$PATH"   # agregalo a ~/.bashrc o ~/.zshrc
```

Si preferís una instalación global: `sudo install -m 755 guarda /usr/local/bin/guarda`.

En macOS, si Gatekeeper bloquea el binario:

```bash
xattr -d com.apple.quarantine ~/.local/bin/guarda 2>/dev/null || true
```

Windows PowerShell:

```powershell
Expand-Archive .\guarda_1.0.0_windows_amd64.zip -DestinationPath .
New-Item -ItemType Directory -Force "$env:USERPROFILE\bin" | Out-Null
Move-Item .\guarda.exe "$env:USERPROFILE\bin\guarda.exe" -Force
$env:Path += ";$env:USERPROFILE\bin"
```

Para que quede permanente, agregá `%USERPROFILE%\bin` al `PATH` del usuario
desde “Variables de entorno”.

Con eso ya está instalado. Continuá con **Primeros pasos después de instalar**.

### Alternativa con Go

Si tenés Go instalado:

```bash
go install github.com/sasax741/guardarepo/cmd/guarda@latest
guarda version
```

Asegurate de que `$(go env GOPATH)/bin` esté en el `PATH`. Después seguí
**Primeros pasos después de instalar**.

### Construir

```bash
git clone https://github.com/sasax741/guardarepo
cd guardarepo
make build            # ./bin/guarda
./bin/guarda guard --root examples/php-crud
```

En una terminal interactiva, `guarda` muestra el logo con un degradado verde.
No aparece cuando la salida está pipeada, con `--format json|sarif`, ni con
`NO_COLOR=1` o `GUARDA_NO_LOGO=1`; así los scripts y el CI reciben solo datos.

### Adoptarlo en tu repo

```bash
cp /ruta/a/guardarepo/bin/guarda .
./guarda init      # detecta el stack: agentkit.json + docs/decisions.md
./guarda           # frescura de contexto + todos los checks
```

`init` no pisa un `agentkit.json` existente (`--force` para regenerarlo). Si tu
stack no se detecta, partí de `agentkit.json.example`.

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
| `guarda guard --changed --base REF` | Cambios desde un ref git (CI sobre ramas ya commiteadas) |
| `guarda guard --only a,b` | Corre un subconjunto (útil en CI rápido) |
| `guarda guard --json` | Reporte JSON (`--format json`) |
| `guarda guard --format sarif` | Reporte SARIF 2.1.0 para code scanning |
| `guarda ctx` | Regenera `AGENTS.md` y enlaces por herramienta (`--check` verifica contenido y enlaces) |
| `guarda init` | Detecta el stack y crea `agentkit.json`, `docs/decisions.md` y `AGENTS.md` |
| `guarda validate` | Valida `agentkit.json` y sale 0/1 |
| `guarda schema` | Imprime el JSON Schema (para autocompletado del editor) |
| `guarda version` | Versión, commit y fecha del binario |
| `guarda mcp` | Servidor MCP por stdio (`verify`, `decisions_for`) |
| `guarda policy` | Política efectiva (con `extends`) y procedencia de cada check |

`--root` (o `GUARDA_ROOT`) apunta a cualquier repo; si no, usa la raíz git o el
directorio actual.

## Modelo

`agentkit.json` declara checks. Cada check elige un **adapter**:

| Adapter | Uso | Ejemplo |
|---|---|---|
| `banned` | Regex prohibido por glob, con `except` | `console.log`, `synchronize: true` |
| `arch` | Fronteras de import (Python, TS/JS, Java/Kotlin, C#) | `services` no importa `libs.infra` |
| `semgrep` | Reglas semgrep (AST multi-lenguaje) | `eval(...)` en JS, `ddl-auto` en YAML |
| `depcruise` | Grafo JS/TS con dependency-cruiser (capas, ciclos) | `src/api` no depende de `src/infra` |
| `command` | Cualquier herramienta, cualquier lenguaje (exit code) | `npm test`, `go test ./...` |

Campos útiles: `paths` (globs), `except` (globs), `requires` (path que debe existir
o el check se saltea), `always` (corre aunque no haya archivos cambiados),
`timeout`, y `command_windows` (override del comando en Windows). En `depcruise`,
`config` apunta a `.dependency-cruiser.js` y `severity` filtra
`error`/`warn`/`info`.

En TS/JS los imports relativos se resuelven a rutas del repo antes de comparar,
así que `libs.infra` y `libs/infra` describen la misma frontera. Los alias
(`@/libs/infra`) se comparan tal cual: usá el alias como `pattern`.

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
      "semgrep": { "config": ".semgrep.yml", "severity": ["ERROR"] } },
    { "name": "no-api-to-infra", "adapter": "depcruise",
      "paths": ["src/**/*.js"],
      "depcruise": { "config": ".dependency-cruiser.js", "severity": ["error"] } }
  ]
}
```

Mirá `examples/monorepo/` y corré `./demo.sh` para ver PASS → FAIL → scoped → restore.
`depcruise` requiere `npm install -g dependency-cruiser`; lee
`summary.violations` y no confía en el exit code. ArchUnit se corre como test JVM
con `command`.

### Políticas compartidas

El motor es genérico; la política de una empresa puede vivir en otro archivo o
repo y heredarse:

```json
{
  "extends": ["policies/base.json", "../company-policy/guarda.json"],
  "checks": [
    { "name": "no-console-log", "adapter": "banned",
      "paths": ["apps/**/*.js"],
      "deny": [{ "pattern": "console\\.log\\(", "message": "no console.log" }] }
  ]
}
```

- Las capas se cargan en orden; una capa posterior pisa un check con el mismo
  `name`. El `agentkit.json` del repo siempre gana.
- Las rutas son locales y relativas al archivo que las declara (o absolutas).
  No hay fetch remoto: versioná la política con git o un submódulo.
- `guarda policy` muestra la política efectiva y de qué archivo sale cada check;
  `guarda policy --json` emite el JSON ya resuelto.

Ver `examples/policy-extends/` para un caso ejecutable.

## CI y SARIF

```bash
guarda guard --format sarif > guarda.sarif
```

En GitHub Actions:

```yaml
- run: ./guarda guard --format sarif > guarda.sarif || true
- uses: github/codeql-action/upload-sarif@v3
  if: always()
  with:
    sarif_file: guarda.sarif
```

`guarda` sale 1 si hay violaciones; `|| true` deja que el upload corra igual.
Cada `ruleId` es el nombre del check (`no-console-log`, `no-eval`, ...).

## MCP

`guarda mcp` expone el gate por stdio, sin copiar el binario ni parsear la CLI:

```json
{
  "mcpServers": {
    "guarda": {
      "command": "guarda",
      "args": ["mcp", "--root", "/ruta/al/repo"]
    }
  }
}
```

Herramientas:

- **`verify`** — corre el gate completo (o `changed`/`only`) y devuelve
  `PASS`/`FAIL` con cada violación en `file:line`. En `FAIL`, `isError` es true.
- **`decisions_for`** — busca en `docs/decisions.md` (o `docs/decisions/*.md`)
  las decisiones relevantes a un tema, pregunta o path.

El agente llama `verify` antes de decir que terminó y `decisions_for` antes de
cambiar arquitectura. El servidor reutiliza el mismo motor: no hay reglas
duplicadas.

## Compatibilidad

| Herramienta | Cómo lo usa |
|---|---|
| Copilot CLI / Claude Code / Crush / OpenCode | `AGENTS.md` + correr `guarda` |
| Devin / agentes autónomos | Igual: comando shell + `AGENTS.md` como contexto |
| Humano | `guarda` antes del PR |
| CI | `guarda guard --only ...` o el gate completo |

No hay integración por-agente: mismo comando, mismo archivo, mismo resultado.

## Límites (honestos)

- `banned` es regex: puede marcar un patrón dentro de un comentario. Para AST real
  usá el adapter `semgrep` (requiere el binario en `PATH`).
- `arch` cubre imports de Python, TS/JS, Java/Kotlin y C#; para capas y ciclos
  más ricos en JS/TS usá `depcruise`; ArchUnit vía `command`.
- `semgrep` y `depcruise` no se instalan solos: si falta el binario, el check
  falla con un mensaje accionable en vez de saltearse.
- `--changed` compara contra `HEAD` en git (incluye archivos untracked). En CI
  donde la rama ya está commiteada, usá `--changed --base origin/main` (o el SHA
  base del PR) para comparar contra el punto de bifurcación.
- En Windows el adapter `command` usa `cmd /C`; en Linux/macOS usa `sh -c`.
- En Windows sin permiso de symlinks, `guarda ctx` cae a copias de `AGENTS.md` y
  `--check` las valida por contenido.
- El binario no firma `agentkit.json`: la política es tan confiable como el repo.

## Layout

```
cmd/guarda/main.go      # CLI
internal/config/        # carga y valida agentkit.json
internal/engine/        # discovery, --changed, reporte
internal/adapters/      # banned, arch, command, semgrep, depcruise
internal/ctx/           # AGENTS.md + symlinks
internal/glob/          # globs **, *, ?
internal/scaffold/      # guarda init
internal/schema/        # JSON Schema embebido
agentkit.json           # política del propio repo (dogfooding)
docs/decisions.md       # ADRs del proyecto
examples/monorepo/      # repo de ejemplo autocontenido (JS + Python)
examples/springboot-crud/  # fixture Java 21 / Spring Boot
examples/dotnet-crud/      # fixture .NET 8
examples/php-crud/         # fixture PHP 8
examples/semgrep-js/       # fixture AST con semgrep (requiere el binario)
examples/depcruise-js/     # fixture de grafo con dependency-cruiser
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
2. AST checks: semgrep ✅; `arch` nativo multi-lenguaje ✅; dependency-cruiser
   ✅; ArchUnit vía `command` (librería JUnit, no CLI de grafo).
3. Schema: `guarda schema` + `guarda validate` ✅.
4. `--format sarif` para CI/code scanning ✅.
5. Servidor MCP (`verify`, `decisions_for`) ✅.
6. Motor genérico + política por empresa: `extends` + `guarda policy` ✅;
   plugins vía `command`.

## Release

Los tags `v*` disparan `.github/workflows/release.yml` con GoReleaser y publican
en GitHub Releases binarios linux/macOS/Windows (amd64/arm64), archivos
`.tar.gz`/`.zip` y `checksums.txt`.

```bash
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```

## Licencia

MIT. Ver [`LICENSE`](LICENSE).
