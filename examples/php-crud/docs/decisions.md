# Decisiones del fixture PHP

## ADR-1: nada de `var_dump` / `print_r` en código que se despliega
*Check:* `no-var-dump`, `no-print-r`.

## ADR-2: no suprimir errores con `@`
*Check:* `no-error-suppression`.

## ADR-3: passwords con `password_hash`, nunca `md5`/`sha1`
*Check:* `no-md5-for-passwords`.

## ADR-4: nunca `eval()`
*Check:* `no-eval`.

## ADR-5: controllers dependen de services, no de `PDO`
*Check:* `controllers-must-not-use-pdo`.
