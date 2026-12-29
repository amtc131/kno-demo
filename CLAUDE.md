# KNO

Plataforma multi-negocio (multi-tenant) para pequeños negocios. Monorepo: frontend en la
raíz + servicios Go. **Responde en español**; comentarios y textos de UI, también.

## Mapa

```
src/                                Frontend React (en la raíz: es lo que despliega Vercel)
services/api|bot|image              Un módulo Go por servicio (main.go + internal/)
packages/events                     Contrato de eventos (Publisher); sin broker todavía
infrastructure/postgres/migrations  Migraciones versionadas: fuente de verdad del esquema
```

Alias frontend: `@/` → `src/`. Módulos Go: `github.com/amtc131/kno-demo/...`.
**Las reglas de cada área viven en el `CLAUDE.md` de su carpeta** y se cargan al entrar.

## Comandos

| Acción | Comando |
| --- | --- |
| Frontend dev | `npm run dev` (5173) |
| Validar frontend | `npm run typecheck` **y** `npm test` (vitest) — CI ejecuta los dos |
| Validar un módulo Go | `cd <módulo> && gofmt -l . && go vet ./... && go test ./...` |
| Todo, como CI | `make ci` |
| Stack Docker | `make up` / `make down` |

Fichas de referencia, para leer solo cuando toque: `.claude/rules/verificacion.md` (cómo
leer los resultados), `.claude/rules/entorno-local.md` (trampas de esta máquina: `make`
puede no existir, Git Bash reescribe rutas, Docker puede estar parado) y
`.claude/rules/git.md` (commits, versionado y tags; **nunca `push` sin pedirlo**).

Para cerrar una versión: `/kno-release`.

**No agregar dependencias** —ni npm ni Go— sin pedirlo antes.
**No inventar datos del negocio** (precios, horarios, direcciones, duraciones): si no
existen, se usa el estado vacío que ya está preparado.

## Cómo trabajar aquí (ahorro de contexto)

Exploración progresiva, parando en cuanto haya suficiente: el archivo objetivo → sus
imports directos → quién lo consume (`Grep` acotado por carpeta, nunca global) → la
documentación de abajo. Ampliar la búsqueda **solo si** sigue faltando información.

- No leer el repositorio completo ni recorrer carpetas al empezar.
- No releer un archivo ya leído en la conversación.
- Leer rangos (`offset`/`limit`) en archivos largos, no el archivo entero.
- Cambios pequeños y localizados; `Edit` sobre `Write` cuando el archivo ya existe.
- Respuestas breves: no explicar código evidente ni resumir lo que el diff ya muestra.

## Documentación bajo demanda

No abrir por defecto; son largos.

- `docs/guia-tecnica.md` → sistema visual, paleta, qué se edita dónde, runbook. Al tocar estilos o textos.
- `ROADMAP.md` → alcance por versión y la regla de no adelantarse a tecnología. Antes de
  proponer funcionalidad nueva o cambios de arquitectura.
- `docs/booking.md` → motor de citas: disponibilidad, doble reserva, pendientes.
