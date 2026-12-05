# Spring Boot CRUD fixture

Fixture mínimo para probar que `guarda` funciona en **Java/Spring Boot**, un stack
que el spike todavía no había tocado.

- `GET /api/users`, `GET /api/users/{id}`, `POST /api/users`, `DELETE /api/users/{id}`
- JPA + H2, validación con Jakarta, exception handler global.
- `agentkit.json` fija 5 decisiones (logging, stack traces, CORS, migraciones,
  controllers→services).

## Correr el gate

```bash
GUARDA_ROOT="$PWD" ../../guarda          # PASS
GUARDA_ROOT="$PWD" ../../guarda guard    # solo checks
```

## Qué demuestra

- El adapter `banned` es **realmente agnóstico**: las mismas reglas de Go/Python/JS
  funcionan sobre `.java` y `.yml` sin tocar el motor.
- Una regla de arquitectura (controller no importa repository) se puede expresar
  con `banned` + `paths` acotados a `web/`, sin AST.
- Límite conocido: el adapter `arch` del spike solo entiende imports de Python.
  Para Java de verdad hay que delegar a ArchUnit/semgrep (roadmap del MVP).

## Compilar (opcional)

Requiere JDK 21 + Maven, o Docker (recomendado):

```bash
docker compose up --build -d     # API en localhost:18081
mvn -q -DskipTests compile
mvn test
```
