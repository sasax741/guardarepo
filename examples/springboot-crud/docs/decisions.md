# Decisiones del fixture Spring Boot

## ADR-1: logging por SLF4J, nunca `System.out`
*Check:* `no-system-out`.

## ADR-2: excepciones se loguean, no se imprimen
*Check:* `no-printstacktrace`.

## ADR-3: CORS explícito, nunca `*`
*Check:* `no-wildcard-cors`.

## ADR-4: esquema por migraciones, nunca `ddl-auto: create`
*Check:* `no-ddl-auto-create`.

## ADR-5: controllers dependen de services, no de repositories
*Check:* `controllers-must-not-import-repositories`.
