# Decisiones del fixture .NET

## ADR-1: logging por ILogger, nunca `Console.WriteLine`
*Check:* `no-console-writeline`.

## ADR-2: `async Task`, nunca `async void`
*Check:* `no-async-void`.

## ADR-3: nunca bloquear con `.Result` / `.Wait()`
*Check:* `no-sync-over-async`.

## ADR-4: esquema por migraciones de EF Core, nunca `EnsureCreated()`
*Check:* `no-ensure-created`.

## ADR-5: controllers dependen de services, no de `DbContext`
*Check:* `controllers-must-not-use-dbcontext`.

## ADR-6: sin credenciales en `appsettings`
*Check:* `no-hardcoded-db-password`.
