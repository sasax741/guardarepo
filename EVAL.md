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
- ⏳ Criterio 5: cualitativo; pendiente de medirlo con agentes reales.

## No-goals

- Cobertura perfecta de todos los lenguajes.
- Reemplazar linters/test runners: los **orquesta**.
- Ser un daemon o un servicio: es un comando.
