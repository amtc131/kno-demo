# KNO

Plataforma multi-negocio (multi-tenant) para pequeños negocios. Monorepo: frontend en la
raíz + servicios Go. Responde en español.

## Stack

- **Frontend** (raíz): React 18 · TypeScript strict · Vite 5 · Tailwind 3 · npm.
  Sin router ni state manager; datos locales y en memoria.
- **Servicios** (`services/`): Go 1.23, **solo stdlib** (`net/http`, `log/slog`).
  Cero dependencias externas: por eso no hay `go.sum` y CI compila sin descargar nada.

**No agregar dependencias** —ni npm ni Go— sin pedirlo antes.

## Comandos

| Acción | Comando |
| --- | --- |
| Frontend dev | `npm run dev` (5173) |
| Frontend typecheck | `npm run typecheck` ← validar cambios del frontend con esto |
| Servicios Go | `cd services/<svc> && go vet ./... && go test ./...` |
| Todo (como CI) | `make ci` |
| Stack completo | `make up` / `make down` (Docker) |

El frontend no tiene tests ni linter. Los servicios Go sí tienen tests: úsalos.

## Estructura

```
src/                    Frontend (se queda en la raíz: es lo que despliega Vercel)
  domain/business/      Multi-tenant: types, registry, resolveBusiness, BusinessContext
  data/businesses/      Un archivo por negocio (BusinessConfig completa)
  routes/ components/ sections/ hooks/ lib/
services/api|bot|image  Un módulo Go por servicio (main.go + internal/)
packages/events         Contrato de eventos (Publisher); sin broker todavía
infrastructure/postgres Esquema SQL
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
