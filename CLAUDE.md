# KNO

Plataforma multi-negocio (multi-tenant) para pequeños negocios. Monorepo: frontend en la
raíz + servicios Go. Responde en español.

## Stack

- **Frontend** (raíz): React 18 · TypeScript strict · Vite 5 · Tailwind 3 · npm.
  Sin router ni state manager; datos locales y en memoria.
- **Servicios** (`services/`): Go 1.23, stdlib primero (`net/http`, `log/slog`).
  Las únicas dependencias externas son las imprescindibles y compartidas:
  `jackc/pgx/v5` en `api`, `bot` e `image`; `golang.org/x/crypto` en `api`; y los
  codecs de imagen en `image`. `packages/events` sigue siendo stdlib puro.
  Cada módulo con dependencias tiene su `go.sum`; al añadir una, se usa la
  versión que ya esté en el repo.

**No agregar dependencias** —ni npm ni Go— sin pedirlo antes.

## Comandos

| Acción | Comando |
| --- | --- |
| Frontend dev | `npm run dev` (5173) |
| Frontend typecheck | `npm run typecheck` ← validar cambios del frontend con esto |
| Servicios Go | `cd services/<svc> && go vet ./... && go test ./...` |
| Todo (como CI) | `make ci` |
| Stack completo | `make up` / `make down` (Docker) |
| Migraciones | `make migrate-up` · `make migrate-status` |

El frontend no tiene tests ni linter. Los servicios Go sí tienen tests: úsalos.

## Estructura

```
src/                    Frontend (se queda en la raíz: es lo que despliega Vercel)
  domain/business/      Multi-tenant: types, registry, resolveBusiness, BusinessContext
  data/businesses/      Un archivo por negocio (BusinessConfig completa)
  routes/ components/ sections/ hooks/ lib/
services/api|bot|image  Un módulo Go por servicio (main.go + internal/)
packages/events         Contrato de eventos (Publisher); sin broker todavía
infrastructure/postgres/migrations  Migraciones versionadas: la fuente de verdad del esquema
```

Alias frontend: `@/` → `src/`. Módulos Go: `github.com/amtc131/kno-demo/...`.

## Convenciones esenciales

- **Un negocio, una config.** Todo lo que distingue a un negocio vive en su
  `BusinessConfig` (`src/data/businesses/`). Los componentes son los mismos para todos.
- **Nunca importar datos de un negocio en un componente.** Usar `useBusiness()` para la
  config y `useBarberDemo()` para agenda/clientes/publicaciones.
- **`resolveBusiness()` es el único lugar** que convierte URL (slug/hostname) en negocio.
  No repartir esa lógica.
- Todo registro mutable lleva `businessId`. Sellar con `scope()` al crear datos semilla.
- El tema del negocio se aplica con variables CSS (`businessThemeVars`), no con clases
  ni hojas nuevas.
- **No inventar datos del negocio** (precios, reseñas, direcciones, redes). Si no existen,
  la UI muestra el estado vacío que ya está preparado.
- Los nombres `Barber*` en `components/barber-demo/` son históricos y genéricos por dentro.
  No renombrarlos sin motivo.
- Comentarios y textos de UI en español.
- **Auth**: sesión en cookie HttpOnly; en `sessions` se guarda el SHA-256 del token,
  nunca el token. Toda escritura autenticada se compone
  `RequireAuth(logger, RequireCSRF(handler))`; los endpoints públicos no se envuelven.
  Antes de una escritura por negocio, `Service.CanManage(userID, businessID)`.
  Nunca registrar en log email, contraseña ni token.
- El rate limiter del login es **en memoria y por instancia**: sustituirlo antes de
  escalar horizontalmente. La IP sale de `httpx.ClientIP`, que ignora
  `X-Forwarded-For` salvo que `TRUSTED_PROXIES` lo autorice.
- En Go: `businessId` obligatorio en toda petición y evento; sin él se responde 400.
  `events.Publisher`, `ai.Provider` y `business.Repository` son las costuras donde
  entrarán Kafka, el modelo real y PostgreSQL. No las saltes.
- **La IA interpreta, nunca responde.** `AI_ENABLED=false` por defecto. El matcher
  determinístico (`whatsapp/reply.go`, `schedule.go`) es el camino rápido y la
  única vía cuando la IA está apagada; el modelo solo entra cuando el matcher no
  entiende, devuelve JSON validado contra un enum cerrado
  (`ai.ParseInterpretation`, la frontera de confianza aunque el proveedor tenga
  esquema estricto) y su intención se mapea a las **mismas** funciones
  determinísticas. Ni un texto del modelo llega al cliente, y precios, horarios,
  ubicación y enlace de reservas salen siempre de PostgreSQL.
  El prompt no lleva catálogo, precios, horarios ni URLs. Proveedor real: Gemini
  por `net/http` en `internal/ai`; `whatsapp` no lo conoce. `AI_MAX_REQUESTS_PER_MINUTE`
  limita las llamadas reales; el fast path no consume cuota. Un 429/503 se
  reintenta una vez dentro del mismo presupuesto (`AI_TIMEOUT`, 5 s) y el
  reintento no gasta cuota extra.
  Para probarlo sin WhatsApp: `go run ./cmd/ai-test "frase"`.
- **El esquema se cambia con una migración nueva, nunca editando una existente.**
  `infrastructure/postgres/migrations/` es la única fuente de verdad; ya no hay
  `init.sql`. Se añade `00000N_nombre.up.sql`, se aplica con `make migrate-up` y
  se comprueba con `make migrate-status`. Una migración ya aplicada en cualquier
  entorno es inmutable: corregirla se hace con otra migración.
  **Borrar el volumen no es un mecanismo de migración** (`make clean` destruye
  datos: solo para empezar de cero a propósito).
- **No mover el frontend a `apps/web`** sin cambiar antes el Root Directory en el
  dashboard de Vercel: no hay `vercel.json`, el deploy depende de esa configuración.

## Cómo trabajar en este repo (ahorro de contexto)

Exploración progresiva. En este orden, deteniéndose en cuanto haya suficiente:

1. El archivo objetivo.
2. Sus imports directos.
3. Los archivos que lo consumen (`Grep` acotado por carpeta, no global).
4. La documentación específica de abajo.
5. Ampliar la búsqueda **solo si** sigue faltando información.

Reglas:

- No leer el repositorio completo ni recorrer carpetas al empezar.
- No releer un archivo ya leído en la conversación.
- Leer rangos (`offset`/`limit`) en archivos largos, no el archivo entero.
- Cambios pequeños y localizados; `Edit` sobre `Write` cuando el archivo ya existe.
- Verificar con `npm run typecheck`, no con el build completo ni levantando el navegador,
  salvo que el cambio sea visual y se pida comprobarlo.
- Respuestas breves. No explicar código evidente ni resumir lo que el diff ya muestra.
- No abrir README.md ni ROADMAP.md salvo que la tarea lo pida (ver abajo).

## Documentación bajo demanda

No leer estos archivos por defecto; son largos.

- `README.md` → dónde se edita cada contenido, sistema visual, paleta, decisiones de la
  demo. Consultar al tocar estilos, colores o textos de la landing.
- `ROADMAP.md` → alcance por versión (V1–V5), planes y precios, y la regla de no adelantarse
  a tecnología que el producto todavía no necesita. Consultar antes de proponer
  funcionalidades nuevas o cambios de arquitectura.
