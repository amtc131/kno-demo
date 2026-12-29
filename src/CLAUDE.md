# Frontend

React 18 · TypeScript strict · Vite 5 · Tailwind 3 · npm. Sin router ni state manager;
datos locales y en memoria.

Validar con `npm run typecheck` **y** `npm test` (vitest). No hace falta el build completo
ni levantar el navegador, salvo que el cambio sea visual y se pida comprobarlo.

## Un negocio, una config

Todo lo que distingue a un negocio vive en su `BusinessConfig` (`data/businesses/`, un
archivo por negocio). Los componentes son los mismos para todos.

- **Nunca importar datos de un negocio dentro de un componente.** Se usa `useBusiness()`
  para la config y `useBarberDemo()` para agenda, clientes y publicaciones.
- **`resolveBusiness()` es el único lugar** que convierte URL (slug o hostname) en negocio.
  Esa lógica no se reparte.
- Todo registro mutable lleva `businessId`. Al crear datos semilla se sella con `scope()`.
- El tema del negocio se aplica con variables CSS (`businessThemeVars`), nunca con clases
  nuevas ni hojas de estilo aparte.

## Detalles que se olvidan

- Los nombres `Barber*` en `components/barber-demo/` son históricos y genéricos por dentro.
  No renombrarlos sin motivo.
- **No mover el frontend a `apps/web`** sin cambiar antes el Root Directory en el dashboard
  de Vercel: no hay `vercel.json` y el deploy depende de esa configuración.
- Paleta, sistema visual y qué contenido se edita dónde: `docs/guia-tecnica.md`, bajo demanda.
