# Esquema y migraciones

`migrations/` es la **única** fuente de verdad del esquema. Ya no hay `init.sql`.

## Regla principal

Una migración aplicada en cualquier entorno es **inmutable**. Corregirla se hace con otra
migración, nunca editando la existente. Se añade `00000N_nombre.up.sql` con el siguiente
número libre.

Este repo es **solo `.up.sql`**: no hay archivos `.down.sql` y no se crean. Revertir se
hace con una migración nueva que deshaga.

**Borrar el volumen no es un mecanismo de migración.** `make clean` / `docker compose
down -v` destruye datos: solo para empezar de cero a propósito.

El procedimiento para aplicar y verificar está en el skill `kno-migration`.

## Convenciones del esquema

- **`business_id` primero** en toda tabla operativa, en su clave primaria y en sus índices.
  La PK típica es `(business_id, id)`.
- **Claves foráneas compuestas** `(business_id, x)` hacia la tabla destino: es lo que hace
  que una referencia cruzada entre inquilinos sea imposible en el esquema, no solo en el
  código.
- `TEXT` para identificadores, `TIMESTAMPTZ NOT NULL DEFAULT now()` para marcas de tiempo.
- `CHECK` con nombre explícito para los dominios cerrados (estados, roles, rangos). Añadir
  un valor nuevo es un `ALTER`, no un rediseño.
- Índice por la consulta que existe de verdad, no por la que podría existir.

## Dato que falta

Una columna nueva cuyo valor no se pueda derivar con certeza va **nullable**, y el código
se niega a operar sin ella en vez de suponerlo. Hay precedente doble: `businesses.timezone`
y `services.duration_minutes`.

Los datos semilla de las migraciones son reales y verificados. Si de un negocio no se
conoce un enlace o un horario, se queda sin fila.

## Cambios destructivos

Un `ALTER` que endurece una columna (`SET NOT NULL`, `ADD CONSTRAINT`) sobre una tabla con
filas debe fallar ruidosamente antes que rellenar con un valor supuesto. Si la tabla puede
tener filas en algún entorno, el comentario de la migración debe decir qué hacer entonces.
