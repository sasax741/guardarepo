# .NET CRUD fixture (ASP.NET Core)

Fixture mínimo para probar `guarda` en **.NET / ASP.NET Core**, sin sumar nada al
motor. Es el equivalente C# del fixture de Spring Boot.

- `GET /api/users`, `GET /api/users/{id}`, `POST /api/users`, `DELETE /api/users/{id}`
- EF Core + SQLite, DTOs con DataAnnotations, controller → service → DbContext.
- `agentkit.json` fija 6 decisiones: ILogger, `async Task`, no bloquear tasks,
  migraciones, controllers sin DbContext, sin passwords en `appsettings`.

## Correr el gate

```bash
GUARDA_ROOT="$PWD" ../../guarda guard   # PASS
GUARDA_ROOT="$PWD" ../../guarda ctx     # opcional: genera AGENTS.md
```

Los checks son **estáticos**: no requieren el SDK de .NET.

## Compilar (opcional)

Requiere .NET 8 SDK, o Docker (recomendado):

```bash
docker compose up --build -d     # API en localhost:18082
dotnet build
dotnet run
```

## Qué demuestra

- El adapter `banned` funciona igual sobre `.cs` y `appsettings.json`: cero cambios
  de motor para un tercer ecosistema (JS/Python → Java → .NET).
- Reglas idiomáticas de .NET (`async void`, `.Result`, `EnsureCreated`) se expresan
  como regex, y la de arquitectura (controller sin `AppDbContext`) con `paths` +
  patrón, como stopgap hasta tener AST/semgrep.
