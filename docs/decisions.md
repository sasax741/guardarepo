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
