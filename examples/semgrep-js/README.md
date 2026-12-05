# Semgrep AST fixture

Demuestra el adapter `semgrep`: AST real en vez de regex. Requiere el binario
`semgrep` en el `PATH` (`pip install semgrep`).

```bash
../../bin/guarda guard --root "$PWD"   # PASS
```

Para verlo fallar, agregá `eval("1+1")` a `src/math.js` y volvé a correrlo:

```text
x [no-eval] src/math.js:3  do not use eval()
```
