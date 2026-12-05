# Fixture: frontera TS

`src/api` no puede importar `src/infra`. El import relativo se resuelve antes
de comparar, así que `../infra/db` cuenta como `src/infra/db`.

```bash
guarda guard --root examples/ts-arch        # PASS
```

Para ver el fallo, cambiá el import de `src/api/main.ts`:

```ts
import { db } from "../infra/db";
```

```bash
guarda guard --root examples/ts-arch        # FAIL en src/api/main.ts:1
```
