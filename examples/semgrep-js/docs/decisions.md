# Decisiones del fixture semgrep

## ADR-1: nunca `eval()`

El check `no-eval` usa el adapter `semgrep` con la regla `.semgrep.yml`.
A diferencia de `banned`, semgrep entiende el AST: no marca `eval` dentro de un
string o un comentario.
