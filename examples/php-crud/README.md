# PHP CRUD fixture

API CRUD mínima en **PHP 8 puro** (sin Composer ni framework), dockerizada para
probarla funcionando. Cuarto ecosistema del test: JS/Python → Java → .NET → PHP.

- `GET /api/users`, `GET /api/users/{id}`, `POST /api/users`, `DELETE /api/users/{id}`
- PDO + SQLite, controller → service → repository.
- `agentkit.json` fija 6 decisiones: sin `var_dump`/`print_r`, sin `@`,
  `password_hash` (no md5/sha1), sin `eval`, controllers sin `PDO`.

## Correr la API (Docker, no requiere PHP local)

```bash
docker compose up --build -d
curl -s localhost:18080/api/users
curl -s -X POST localhost:18080/api/users \
  -H 'Content-Type: application/json' \
  -d '{"email":"ana@example.com","name":"Ana"}'
curl -s localhost:18080/api/users/1
curl -s -X DELETE localhost:18080/api/users/1
docker compose down
```

## Correr el gate

```bash
GUARDA_ROOT="$PWD" ../../guarda guard   # PASS
GUARDA_ROOT="$PWD" ../../guarda ctx     # opcional: genera AGENTS.md
```

## Qué demuestra

- Mismo motor, cuarto lenguaje, **cero cambios**: PHP se cubre con `banned`.
- La regla de arquitectura (controller sin `PDO`) se expresa con `paths` acotados.
- La API es **funcional** en Docker, así que el test no es solo estático: se puede
  golpear con curl y verla responder.
