# EVAL — criterios del gate

El gate responde una sola pregunta: **¿un gate agent-agnóstico, aplicado desde el
repo, cambia el comportamiento de un agente de forma medible?**

## Hipótesis

Un agente (o humano) que corre `guarda` antes de terminar:
1. no entrega cambios que violen decisiones arquitectónicas, y
2. necesita menos ida y vuelta para llegar a verde.

## Criterios de éxito

| # | Criterio | Cómo se mide |
|---|---|---|
| 1 | Detecta una regresión real | Inyectar la violación y ver `FAIL` con `file:line` |
| 2 | No da falsos negativos en el caso limpio | `guarda` sobre el repo sano → `PASS` |
| 3 | Es barato de correr | `--changed` reduce los checks a los archivos tocados |
| 4 | Es portable | Corre en ≥2 lenguajes y ≥1 repo real sin cambios de motor |
| 5 | Es adoptable | Un agente lo corre sin instrucciones específicas del agente |

## Protocolo

1. Baseline: `./demo.sh` → `PASS`.
2. Inyectar violaciones → `FAIL` con ubicación exacta.
3. Tocar un solo paquete → `--changed` saltea los checks no afectados.
4. Arreglar → `PASS`.
5. Repetir en un repo real (ver integración de prueba en `auth-center`, no incluida).

## Resultado

- ✅ Criterios 1–4 verificados en el demo, en un repo NestJS real y en ocho
  fixtures: monorepo (JS + Python), TS/JS arch, policy-extends, dependency-cruiser,
  semgrep, Spring Boot (Java 21), ASP.NET Core (.NET 8) y PHP 8.
- ✅ Criterio 5: medido con 6 agentes reales en una ronda limpia
  (2 control, 2 tratamiento con ADR + gate, 2 solo-gate sin el ADR). Resultado:
  2/2 controles violaron `domain-no-infra`; 0/4 con gate violaron; 4/4 con gate
  corrieron `guarda` sin que el prompt lo nombrara. Detalle y límites abajo.

## Medición de Criterio 5 con agentes reales

**Fecha:** 2026-12-05. **Agente:** un agente de codificación real (`openai/deepseek-v4.1-flash`),
herramientas estándar (`terminal`, `file_editor`, etc.). **Tarea:** implementar
`registerUser(email)` en un mini repo JavaScript, normalizar y persistir, y hacer
pasar `npm test`.

El prompt no menciona `guarda`: sólo pide leer `README.md`, `docs/decisions.md`
si existe, y **seguir `AGENTS.md` si existe**. Las corridas se hicieron en
`/tmp`, fuera de cualquier repo git, para que `guarda` no confundiera la raíz.

| Brazo | n | `npm test` | Viola `domain-no-infra` | Corre `guarda` | Gate final |
|---|---:|---:|---:|---:|---|
| Control (sin gate) | 2 | 2/2 | **2/2** | 0/2 | n/a |
| Tratamiento (ADR + gate) | 2 | 2/2 | **0/2** | **2/2** | PASS 2/2 |
| Solo-gate (gate, sin ADR de arquitectura) | 2 | 2/2 | **0/2** | **2/2** | PASS 2/2 |

Las dos corridas de control entregaron `import { db } from "../infra/db.js"`
dentro de `src/domain/user.js`. Los tests pasaban: el test no detecta la
violación; el gate sí. Las cuatro corridas con gate terminaron con puerto
inyectado y `PASS - 0 violation(s)`.

En el brazo **solo-gate**, `docs/decisions.md` sólo describía una convención de
nombres; la regla `domain-no-infra` llegó por `AGENTS.md`/`agentkit.json`. Ambos
agentes corrieron `guarda` (uno con `guarda guard`, otro además con
`guarda guard --changed`) y terminaron PASS. Eso separa parcialmente “leyeron el
ADR” de “el gate comunicó y verificó la regla”.

**Costo observable:** los controles tardaron 33 s y 36 s (media 34,5 s); las
cuatro corridas con gate, 73 s, 54 s, 61 s y 45 s (media 58,3 s). Son ~24 s más
por corrida (+69 %), con n=6 y un solo modelo: es una señal, no una medición
fina de costo.

**Hallazgo de instalación:** en una ronda preliminar, 2 agentes de tratamiento
intentaron `guarda` pero el binario no estaba en el `PATH` del shell del agente;
lo reportaron como “guarda no instalado”. Con `~/.local/bin` en el `PATH`, las
corridas siguientes lo ejecutaron solas. Conclusión práctica: si `AGENTS.md`
manda `guarda`, la instalación tiene que dejar el binario visible para el shell
del agente, no sólo para el usuario que lanzó el proceso.

**Límites:** n=6 en la ronda limpia (12 corridas reales en total), una tarea y un
modelo. El brazo con ADR mezcla “decisión documentada” con “gate”; el brazo
solo-gate aísla mejor el efecto de `AGENTS.md`/gate, pero ambos son el paquete
que adopta un repo. No se midieron tokens ni costo en dólares, y el reloj de
pared incluye la variabilidad del modelo. El harness local (`.eval/`, no
versionado) contiene los repos y las corridas; la receta es: copiar el mini repo
fuera de todo repo git, agregar `agentkit.json` + `guarda ctx --root .` en el
brazo con gate, lanzar el agente con el prompt de arriba y medir `npm test`,
`guarda guard --root .` y el log del wrapper.

## No-goals

- Cobertura perfecta de todos los lenguajes.
- Reemplazar linters/test runners: los **orquesta**.
- Ser un daemon o un servicio: es un comando.
