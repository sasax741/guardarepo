# Decisiones de guardARepo

## ADR-1: el gate se mantiene verde

Todo PR se cierra con `guarda` en verde. Las reglas verificables viven en
`agentkit.json`; si una regla deja de aplicar, se actualiza acá con la razón.

## ADR-2: el motor no imprime

`internal/**` no usa `fmt.Print*`; la salida es responsabilidad de `cmd/guarda`.
Eso mantiene el motor testeable y evita logs accidentales dentro del gate.

## ADR-3: cada adapter nuevo trae un fixture

Un adapter nuevo agrega un ejemplo ejecutable en `examples/` y cobertura en CI.
Así el comportamiento queda demostrado, no solo documentado.

## ADR-4: MCP es transporte, no un segundo motor

`guarda mcp` habla JSON-RPC sobre stdio y reutiliza `engine.Run` y
`docs/decisions.md`. No duplica reglas ni guarda estado: si el gate cambia, MCP
cambia con él. La única dependencia es la stdlib.

## ADR-5: la política se hereda, el motor no se toca

`extends` carga archivos locales antes del `agentkit.json` del repo. Las capas
posteriores pisan checks por `name`; el motor sigue genérico y no conoce
empresas. No hay fetch remoto: la política se versiona con git o submódulo, y
`guarda policy` muestra de qué archivo sale cada check.

## ADR-6: dependency-cruiser para grafos; ArchUnit vía `command`

`dependency-cruiser` expone CLI y JSON estable; el adapter lee
`summary.violations` y `advisedExitCode` (v18 no devuelve exit code por
violaciones). No reimplementa capas ni ciclos. ArchUnit es una librería JUnit sin
CLI de grafo: se corre como test con `command` y Surefire es la fuente de verdad;
un adapter propio duplicaría el runner.
