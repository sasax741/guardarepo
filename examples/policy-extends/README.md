# Fixture: política compartida

`policies/company.json` simula la política de una empresa. El `agentkit.json`
del repo la hereda con `extends` y agrega una regla local.

```bash
guarda policy --root examples/policy-extends
guarda guard  --root examples/policy-extends   # PASS
```

`guarda policy` muestra que `company-no-console` viene de
`policies/company.json` y `no-local-todo` del `agentkit.json` local.

Para ver el fallo, agregá `console.log("x")` o un `TODO` en `src/app.js`.
