# Decisiones del ejemplo (ADR-lite)

## ADR-1: nada de `console.log` en código que se publica
*Check:* `no-console-log`.

## ADR-2: nada de `print()`; usar logging
*Check:* `py-no-print`.

## ADR-3: los servicios no importan infraestructura
Los servicios dependen de `libs/shared`; el acceso a `libs/infra` se inyecta.
*Check:* `services-must-not-import-infra`.
