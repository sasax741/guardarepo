# Fixture: dependency-cruiser

`guarda` delega el grafo JS/TS en `dependency-cruiser` y traduce sus
violaciones a un archivo. La regla vive en `.dependency-cruiser.js`.

```bash
npm install -g dependency-cruiser
guarda guard --root examples/depcruise-js   # PASS
```

Para ver el fallo, cambiá el import de `src/api/main.js`:

```js
import { db } from "../infra/db.js";
```

```bash
guarda guard --root examples/depcruise-js   # FAIL
```

El adapter no inventa reglas: si `dependency-cruiser` no está instalado, el
check falla ruidosamente en vez de saltearse.
