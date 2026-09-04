# KNO — Automatización inteligente para negocios

Página comercial (demo) de **KNO**: plataforma de asistencia y automatización para
negocios locales. _"Tu negocio, más fácil."_

Esta versión es **solo frontend**. Las funciones que se muestran son demostraciones visuales:
no hay backend, chatbot real, ni integración con WhatsApp, Facebook, Instagram o pagos.

## Cómo correrla

```bash
npm install
npm run dev      # http://localhost:5173
npm run build    # revisa tipos y genera dist/
npm run preview  # sirve dist/ para revisarlo antes de publicar
```

## Stack

Vite + React 18 + TypeScript + Tailwind CSS 3. Sin dependencias de UI externas: los iconos son
SVG en línea y las animaciones son CSS, así que la página carga rápido (~73 kB gzip de JS,
landing y demo incluidas).

> **Nota sobre Next.js:** el proyecto se armó con Vite porque el Node instalado es 18.16.1 y
> Next.js 14/15 exige Node ≥ 18.17. Los componentes no dependen del framework, así que migrar
> a Next.js más adelante es mover archivos y agregar `'use client'` a los que usan estado.

## Qué se edita y dónde

Todo el contenido vive en objetos, separado de la presentación:

| Archivo | Qué contiene |
| --- | --- |
| `src/lib/site.ts` | Nombre, **número de WhatsApp**, correo, enlaces de navegación |
| `src/data/plans.ts` | Planes, precios, características y tabla comparativa |
| `src/data/content.ts` | Problemas, soluciones, servicios, pasos, preguntas frecuentes |
| `src/data/demo.ts` | Conversaciones del chat, publicaciones de IA, datos de la barbería |
| `src/data/barberDemoData.ts` | Todo el contenido de la demo interactiva de barbería |

**Antes de mostrarla a un cliente:** cambia `site.whatsapp` en `src/lib/site.ts` por el número
real (formato internacional, sin espacios ni signos, p. ej. `5215512345678`).

Los precios se leen de `plans.ts` en las tres secciones que los muestran (tarjetas, tabla
comparativa y selector del formulario), así que cambiarlos en un solo lugar los actualiza en
toda la página.

## Estructura

```
src/
  components/   Header, Footer, Button, Modal, Section, tarjetas, mockups
    barber-demo/  Componentes de la demo interactiva
  sections/     Una sección de la página por archivo
  data/         Contenido editable
  hooks/        useInView, useCountUp, useChatPlayback, useScrolled, useLockBodyScroll
  routes/       LandingPage y BarberDemoPage
  lib/          Configuración del sitio, router, utilidades, puente de "Solicitar demostración"
```

## Qué es demostración y qué no

Estas partes son mockups y están marcadas como tales en la propia página:

- La conversación de WhatsApp se reproduce con un guion fijo (`src/data/demo.ts`).
- La publicación con IA está escrita de antemano; "Regenerar" alterna entre dos versiones.
- El formulario valida los campos y muestra confirmación, pero **no envía nada a ningún lado**.
- El panel de administración del hero y el mini sitio de la barbería son ilustrativos.

La página evita prometer integraciones que todavía no existen: donde aplica, indica que la
conexión con WhatsApp, Facebook o Instagram depende de la disponibilidad de cada plataforma.

## Cuando haya backend

El código está preparado para crecer sin reescribirse:

- **Formulario:** `handleSubmit` en `src/sections/Contact.tsx` tiene el `TODO` donde va la
  llamada a la API. La forma de los datos ya está en la interfaz `FormValues`.
- **Botones "Solicitar demostración":** todos pasan por `requestDemo()` en
  `src/lib/demoRequest.ts`, que además preselecciona el plan. Un solo lugar para cambiar
  el comportamiento (abrir un modal, enviar a un CRM, etc.).
- **Fotos reales:** `src/components/PhotoPlaceholder.tsx` es el único lugar con imágenes
  simuladas; se reemplaza por `<img>` sin tocar las secciones.
- **Login, dashboard, multiempresa, citas, CRM, pagos:** no están implementados. Las secciones
  son independientes entre sí, así que se pueden mover a rutas cuando se agregue un router.

## Accesibilidad y responsive

- Enlace "Ir al contenido", foco visible, encabezados jerárquicos y `aria` en menú, modal,
  acordeón y tabla comparativa (cada icono tiene su equivalente en texto).
- Los botones principales miden al menos 44 px de alto.
- La tabla comparativa se convierte en tarjetas por plan en móvil.
- Se respeta `prefers-reduced-motion`: sin animaciones para quien las desactiva.

---

## Demo interactiva de barbería

Ruta: **`/demo/barberia`** (`npm run dev` → http://localhost:5173/demo/barberia)

Se llega desde la landing por tres lados: el enlace **Ver demo** del header, el botón
**Ver demo** de la sección "Mira cómo funcionaría para una barbería", y el footer.

### Qué contiene (V1)

Seis secciones, con pestañas para recorrerlas:

1. **🌐 Negocio** — la página pública: hero, servicios con precio, galería, horarios, ubicación,
   WhatsApp y CTA. Cada servicio abre la reserva con ese servicio ya elegido.
2. **📅 Agenda** — el día completo, no solo reservas online: citas y clientes que llegaron sin
   cita, con estados `PROGRAMADA`, `ESPERANDO`, `EN ATENCIÓN`, `ATENDIDA` y `CANCELADA`.
   Los botones avanzan el estado (Ya llegó → Pasar a la silla → Terminar) y hay filtros por estado.
   **+ Registrar atención** da de alta a quien está en el negocio ahora mismo.
3. **👥 Clientes** — historial básico: teléfono, visitas, última visita y servicio habitual, con
   **Ver historial** para las visitas anteriores.
4. **🤖 Asistente** — chat con entrada de texto libre. Responde solo con datos del negocio.
5. **📸 Publicaciones** — subes una foto y dices qué promocionar. Editar / Generar otra / Aprobar.
6. **📊 Dashboard** — atendidos hoy, con cita, sin cita y ventas, más próximas citas y actividad
   reciente.

### Todo está conectado

Agenda, Clientes y Dashboard comparten estado (`components/barber-demo/DemoState.tsx`). Registrar
una atención —o reservar desde la página pública, o agendar desde el chat— añade la fila a la
agenda, da de alta o suma una visita al cliente, escribe en la actividad reciente y mueve las
cifras del dashboard. Nada está escrito a mano: los números salen de la agenda.

El día de ejemplo cuadra a propósito: 14 atendidos (8 con cita + 6 sin cita) = 9 cortes + barba
($150) y 5 cortes ($100) = **$1,850**.

### El asistente no inventa

`src/lib/assistantBrain.ts` reconoce la intención por palabras clave y responde **solo** con lo
que hay en `barberDemoData.ts`: servicios, precios, horarios, ubicación y disponibilidad. Si no
reconoce la pregunta contesta *«No tengo esa información disponible. Puedes contactar directamente
con la barbería.»* en lugar de inventar. No hay ninguna API de IA conectada.

### El teléfono nunca es obligatorio

Ni al registrar una atención, ni al reservar, ni al agendar por el chat. Los clientes sin teléfono
se muestran como «Sin teléfono registrado», sin errores.

### Enrutamiento

No se agregó `react-router`: dos rutas se resuelven con `src/lib/router.tsx` (~90 líneas sobre
la History API, con `<Link>` accesible que respeta Ctrl/Cmd + clic). Si el proyecto crece a
muchas rutas, ese archivo es el único punto a reemplazar.

> **Al publicar:** las rutas son reales, así que el hosting debe devolver `index.html` para
> cualquier ruta. Ya está incluido `public/_redirects` (Netlify y Cloudflare Pages). En Vercel
> agrega un `vercel.json` con un rewrite `/(.*) → /index.html`; en Apache, un `.htaccess`.
> Sin eso, entrar directo a `/demo/barberia` da 404.

### Datos de la demo

Todo sale de `src/data/barberDemoData.ts`: nombre del negocio, servicios, precios, horarios,
ubicación, galería, clientes, agenda del día, historial, promoción y las variantes de
publicación. Cambiar el nombre o los precios ahí los actualiza en las seis secciones.

### Qué sigue siendo demostración

Nada se guarda ni se envía: agenda, reservas, clientes, conversación y publicaciones viven
en estado local de React y se pierden al recargar. No hay WhatsApp, Facebook, Instagram, IA,
base de datos, login ni pagos conectados.

### Publicaciones: del panel a la página pública

Una publicación tiene `id`, imagen, título, contenido, fecha y estado:

`BORRADOR` → `APROBADA` → `PUBLICADA`

Se crea en **📸 Publicaciones** (subir foto → describir → generar → editar/regenerar → aprobar)
y solo aparece en **📢 Promociones y novedades** de la página pública cuando se pulsa
**📢 Publicar**. Las publicaciones viven en el mismo estado compartido que la agenda
(`DemoState.tsx`), por eso el cambio se ve al instante al cambiar de pestaña.

La demo arranca con 3 publicaciones publicadas y 1 en borrador, para que la página no salga
vacía y se pueda enseñar el flujo completo desde el borrador.

> En V1 **«Publicar» significa publicar en la página web del negocio**, no en Facebook ni
> Instagram. Esas integraciones son trabajo futuro.

### Plan Pro

El Plan Pro sigue visible en la landing pero marcado como **Próximamente**: sin precio, sin
configuración inicial y sin opción de contratar. Su botón solo abre un modal informativo con las
funciones en desarrollo. El selector de plan del formulario de contacto usa `availablePlans`
(`src/data/plans.ts`), así que el Pro no se puede elegir.

---

## Sistema visual

Tema **oscuro** de producto SaaS técnico, con identidad propia. Todo sale de los primitivos
compartidos, así que cambiarlos redecora la aplicación entera:

| Dónde | Qué define |
| --- | --- |
| `tailwind.config.js` | Paleta, sombras discretas, retícula, animaciones de 150–250 ms |
| `src/index.css` | `.card`, `.panel`, `.badge`, `.eyebrow`, `.canvas`, `.aurora` |
| `src/components/ui/` | `Badge`, `KpiCard`, `EmptyState`, `NodeFlow` |

### Paleta

```
fondo app      #0d0d0d   surface
secundario     #141414   surface-soft
tarjeta/panel  #1a1a1a   surface-panel
hover/activo   #202020   surface-sunken
burbuja user   #242424   surface-raised
sidebar        #111111   surface-sidebar

borde          #2a2a2a   line
borde hover    #3a3a3a   line-strong

texto          #f5f5f5   ink
secundario     #a3a3a3   ink-soft
apagado        #808080   ink-muted

acento         #ff6d5a   brand-500     (hover #ff806f = brand-600)
éxito          #7ee787   mint-500
aviso          #ffb86b   warn-500
error          #ff6b6b   danger-500
```

`ink` conserva el nombre pero ahora es texto claro sobre fondo oscuro.

> **El acento lleva texto oscuro.** `#ff6d5a` con texto blanco da 2.8:1 y no cumple AA; con
> `#0d0d0d` sube a 7.0:1. Por eso `Button` variante `primary` usa `text-surface`. Si añades un
> botón de acento, no le pongas texto blanco.

> **`ink-muted` es `#808080`, no `#737373`.** El valor de la paleta original daba 4.1:1 sobre el
> fondo y se quedaba corto para AA; `#808080` llega a 4.85:1 con el mismo papel visual.

`NodeFlow` dibuja los flujos de nodos conectados (hero, "Cómo funciona", CTA de demo). Es
**decorativo**: no hay motor de workflows detrás.

### Panel de la demo

`/demo/barberia` usa `components/barber-demo/AppShell.tsx`: barra superior, sidebar `#111111`
con el elemento activo en `#202020` y barra de acento a la izquierda, y contenido sobre `#0d0d0d`.
En móvil el sidebar se convierte en menú desplegable.

Las secciones son: Inicio (KPIs, próximas citas, actividad), Agenda, Clientes, Asistente,
Publicaciones, Reportes, Página pública y Configuración.

### Marca

Todo el nombre visible sale de `site.name` en `src/lib/site.ts` (`KNO`), junto con `tagline`
(«Automatización inteligente para negocios.») y `headline` («Tu negocio, más fácil.»).
`src/components/Logo.tsx` es el wordmark: texto, sin icono, con la última letra en el acento.

### Carrusel de promociones

`src/components/ui/Carousel.tsx` — sin dependencias, construido sobre **scroll-snap nativo**.
Apoyarse en el scroll del navegador da gratis el deslizamiento con el dedo y la inercia en móvil;
las flechas y los puntos solo llaman a `scrollTo`.

- Solo aparecen las publicaciones en estado `PUBLICADA`, más recientes primero.
- Con **una sola** publicación no se muestran flechas, puntos ni autoplay.
- Con **dos o más**: flechas (ocultas en móvil), puntos, deslizamiento y avance automático
  cada 5,5 s que se pausa al interactuar y se reanuda 9 s después.
- Sin publicaciones, un estado vacío en lugar de un carrusel vacío.
- Respeta `prefers-reduced-motion`: sin autoplay ni desplazamiento animado.

Al público no se le muestra el estado de la publicación: si la ve, es que está publicada.
El panel de administración conserva su lista con estados y acciones (Ver, Editar, Aprobar,
Publicar) sin cambios.

---

## Monorepo

El frontend sigue en la raíz (es lo que Vercel despliega). Los servicios de backend
viven junto a él:

```
services/api      Go · resuelve negocios (tenants)
services/bot      Go · responde mensajes con un proveedor de IA
services/image    Go · recibe imágenes y las encola
packages/events   Go · contrato de eventos (Publisher, sin broker todavía)
infrastructure/postgres/migrations   Migraciones versionadas de PostgreSQL
```

### Levantar todo

```bash
make up          # Postgres + migraciones + los tres servicios
make logs
make down
```

### Migraciones de PostgreSQL

`infrastructure/postgres/migrations/` es **la única fuente de verdad del
esquema**. Ya no existe `init.sql`: no hay dos sitios que mantener.

Las aplica [golang-migrate](https://github.com/golang-migrate/migrate), usado
solo como imagen de Docker (`migrate/migrate`), así que no hay nada que
instalar ni ninguna dependencia de Go nueva. En `docker-compose.yml` es un job
de un solo uso: corre al levantar el stack, y `api`, `bot` e `image` esperan a
que termine bien. Ningún servicio migra por su cuenta al arrancar.

```bash
make migrate-up        # aplica lo pendiente
make migrate-status    # versión aplicada + migraciones del repo
make migrate-version   # solo la versión
```

Para añadir un cambio de esquema se crea el siguiente archivo
`00000N_lo_que_hace.up.sql` y se ejecuta `make migrate-up`. **Una migración ya
aplicada no se edita**: se corrige con otra nueva. Son forward-only a propósito;
un `down` automático sobre datos reales es más peligroso que útil.

Si una migración falla, `migrate` marca la versión como `dirty` y se detiene:
hay que arreglar el SQL y luego `make migrate-baseline VERSION=<la anterior>`
antes de reintentar.

Para una base que **ya tiene el esquema** pero no la tabla de versiones (el caso
de un entorno migrado a mano), `make migrate-baseline VERSION=n` registra la
versión **sin ejecutar SQL**.

> Borrar el volumen nunca es el mecanismo para migrar. `make clean` destruye los
> datos y solo sirve para empezar de cero a propósito.

| Servicio | Puerto | Endpoints |
| --- | --- | --- |
| api | 8081 | `GET /health`, `GET /api/v1/businesses/{slug}`, `GET /api/v1/businesses/{slug}/gallery`, `POST /api/v1/auth/login`, `POST /api/v1/auth/logout`, `GET /api/v1/me` |
| bot | 8082 | `GET /health`, `POST /api/v1/messages/test`, `GET/POST /webhooks/whatsapp` (solo con `WHATSAPP_ENABLED=true`) |
| image | 8083 | `GET /health`, `POST /api/v1/images` (multipart: `businessId`, `image`), `GET /api/v1/businesses/{businessId}/images`, `GET /api/v1/images/{businessId}/{imageId}/{archivo}` |
| postgres | 5432 | usuario/clave/base: `kno` |

### El frontend contra la API

`VITE_API_URL` decide de dónde sale la identidad del negocio:

| Valor | Comportamiento |
| --- | --- |
| `http://localhost:8081` (`.env.development`) | El slug se resuelve contra `GET /api/v1/businesses/{slug}` (PostgreSQL). Servicios, galería, promociones, horarios y tema siguen siendo locales. |
| vacía o sin definir (Vercel hoy) | No se hace ninguna petición: todo se resuelve con el registro local. |

Si la API está configurada pero no responde, se usa el registro local como
respaldo **temporal** y se avisa por consola (ver `useResolvedBusiness`).

La API solo acepta los orígenes de `CORS_ALLOWED_ORIGINS` (exactos, sin comodín).

### Sin Docker

```bash
# api exige DATABASE_URL y hace ping al arrancar: no levanta sin base.
cd services/api
DATABASE_URL="postgres://kno:kno@localhost:5432/kno?sslmode=disable" go run .

cd services/bot && go run .     # bot e image no necesitan base
```

`make ci` corre lo mismo que GitHub Actions: build del frontend, `go vet`, `go test`
y `go build` de los cuatro módulos.

### WhatsApp (Cloud API de Meta)

El bot puede recibir y responder mensajes reales por **WhatsApp Business Platform
Cloud API**, la API oficial. No hay automatización de WhatsApp Web ni
intermediarios: solo HTTP contra Graph API.

Está **desactivado por defecto**. Para encenderlo, en un `.env` local (que ya está
en `.gitignore`; nunca en el repositorio):

```bash
WHATSAPP_ENABLED=true
WHATSAPP_VERIFY_TOKEN=...   # lo inventas tú; se repite en el panel de Meta
WHATSAPP_ACCESS_TOKEN=...   # token del número de prueba (caduca cada 24 h)
META_APP_SECRET=...         # App Secret de la app de Meta
# Opcionales:
WHATSAPP_GRAPH_API_VERSION=v21.0
WHATSAPP_HTTP_TIMEOUT=5s
```

Con `WHATSAPP_ENABLED=true` los tres secretos son obligatorios: si falta alguno el
servicio **no arranca**, en vez de exponer un webhook que no puede comprobar quién
lo llama.

**Meta solo entrega webhooks a un endpoint HTTPS público**, y el bot en desarrollo
escucha en `http://localhost:8082`. Hace falta exponerlo temporalmente con un túnel
HTTPS (cualquiera sirve: el código no depende de ninguno y el servicio no tiene
dependencias de túnel). El flujo, una vez levantado el túnel:

1. Arranca el túnel apuntando al puerto **8082** y copia su URL `https://…`.
2. En el panel de Meta → WhatsApp → Configuración, pon como *Callback URL*
   `https://…/webhooks/whatsapp` y como *Verify token* el mismo
   `WHATSAPP_VERIFY_TOKEN`. Meta hará un `GET` y debe recibir el challenge.
3. Suscribe el campo **messages**.
4. Añade tu teléfono como destinatario de prueba en el número de prueba de Meta.
5. Escribe al número de prueba desde WhatsApp: el bot contesta.

En esta versión la respuesta es fija (`ping` → `pong`; cualquier otra cosa recibe un
saludo). No hay IA todavía: el proveedor de `internal/ai` entra en una iteración
posterior sustituyendo `whatsapp.Reply`.

Sobre seguridad y reintentos:

- Cada `POST` se valida con `X-Hub-Signature-256` (HMAC-SHA256 con el App Secret)
  sobre los **bytes crudos** del cuerpo, en tiempo constante. Sin firma → 401; con
  firma que no cuadra → 403.
- Todo lo demás se responde **200**, incluidos los eventos que aún no se atienden,
  los duplicados y los fallos al enviar la respuesta: Meta reintenta ante cualquier
  no-2xx y acaba desactivando la suscripción si el endpoint falla de forma
  sostenida.
- Los reenvíos de Meta se descartan por `message_id` (en memoria, por instancia).

### Autenticación

Sesión con cookie **HttpOnly**; el token es opaco y en `sessions` solo se guarda
su SHA-256. Sin JWT y sin Redis.

```bash
# 1. Crear el dueño (imprime la contraseña UNA vez; no queda escrita en ningún sitio)
docker compose exec api /usr/local/bin/seeduser \
    -email=dueno@yin-barber.mx -business=yin-barber

# 2. Iniciar sesión y consultar la identidad
curl -c cookies.txt -X POST -H "Content-Type: application/json" \
     -d '{"email":"dueno@yin-barber.mx","password":"..."}' \
     http://localhost:8081/api/v1/auth/login
curl -b cookies.txt http://localhost:8081/api/v1/me
curl -b cookies.txt -X POST http://localhost:8081/api/v1/auth/logout
```

Para fijar la contraseña en vez de generarla: `SEED_PASSWORD=... docker compose exec -e SEED_PASSWORD api ...`.

**CSRF**: el login emite además `kno_csrf`, una cookie *legible* por JavaScript.
Toda escritura autenticada debe repetir su valor en `X-CSRF-Token`; el servidor
lo compara con el token guardado junto a la sesión. `GET`/`HEAD`/`OPTIONS` no lo
necesitan.

```bash
curl -b cookies.txt -X POST -H "X-CSRF-Token: $(grep kno_csrf cookies.txt | awk '{print $NF}')" \
     http://localhost:8081/api/v1/auth/logout
```

**Rate limiting**: el login se limita por IP y por email. Al agotarse, `429` con
un cuerpo idéntico en ambos casos. Es **en memoria y por instancia**: con varias
réplicas habrá que sustituirlo por un contador compartido.

| Variable | Defecto | Nota |
| --- | --- | --- |
| `SESSION_TTL` | `24h` | |
| `SESSION_COOKIE_SECURE` | `false` | **`true` en producción** |
| `LOGIN_RATE_WINDOW` | `15m` | |
| `LOGIN_RATE_IP_ATTEMPTS` | `20` | fallos por IP |
| `LOGIN_RATE_EMAIL_ATTEMPTS` | `5` | fallos por cuenta |
| `TRUSTED_PROXIES` | `0` | `0` ignora `X-Forwarded-For`. Detrás de un balanceador o CDN, cuántos proxies hay delante |

Los endpoints públicos —negocio, galería e imágenes— **no** requieren sesión.

### Galería

`gallery_items` es la capa editorial sobre `images`: qué enseña el negocio, con
qué título y en qué orden. La API la sirve ya unida a sus imágenes, así que la
sección "Trabajos" se resuelve con una sola petición:

```bash
curl http://localhost:8081/api/v1/businesses/yin-barber/gallery
```

Solo devuelve `published = true`, ordenado por `position`.

**Administración** (sesión + `CanManage`; las escrituras además con CSRF):

```
GET    /api/v1/admin/businesses/{businessId}/gallery                  publicados y borradores
POST   /api/v1/admin/businesses/{businessId}/gallery                  201
PATCH  /api/v1/admin/businesses/{businessId}/gallery/{galleryItemId}  200
DELETE /api/v1/admin/businesses/{businessId}/gallery/{galleryItemId}  204
```

`PATCH` acepta `title`, `altText`, `position` y `published`; lo que no se envía
no se toca. `DELETE` quita el elemento de la galería pero **no** borra la imagen
ni su fila en `images`.

Para sembrar una galería de desarrollo con imágenes reales:

```bash
./infrastructure/seed-gallery.sh yin-barber foto1.jpg foto2.jpg
```

`images` guarda **rutas** (`yin-barber/abc123/image.webp`), no URLs. La dirección
pública se compone al responder con `IMAGE_PUBLIC_BASE_URL`, de modo que pasar de
localhost a un CDN no obliga a reescribir ninguna fila.

### Imágenes

```bash
curl -F "businessId=yin-barber" -F "image=@foto.jpg" http://localhost:8083/api/v1/images
```

Devuelve `imageUrl` y `thumbnailUrl`. Cada imagen se guarda en
`{IMAGE_STORAGE_DIR}/{businessId}/{imageId}/` con el original, `image.webp` y
`thumbnail.webp`, y su metadata técnica (dimensiones, pesos, tipo) en la tabla
`images` de PostgreSQL. Configurable con `IMAGE_MAX_WIDTH`, `IMAGE_MAX_HEIGHT`,
`IMAGE_THUMB_MAX`, `IMAGE_WEBP_QUALITY` y `MAX_UPLOAD_BYTES`.

```bash
curl http://localhost:8083/api/v1/businesses/yin-barber/images
```

Lista las imágenes de un negocio, las más recientes primero.

### Tests de integración

Los tests que tocan PostgreSQL se saltan si no hay base: se activan con
`TEST_DATABASE_URL`.

```bash
make up
cd services/api
TEST_DATABASE_URL="postgres://kno:kno@localhost:5432/kno?sslmode=disable" go test ./... -run Postgres
```

### La capa de interpretación (IA)

El bot usa un LLM **solo para entender**, nunca para responder. Apagada por
defecto (`AI_ENABLED=false`), y con ella apagada el comportamiento es idéntico
al de siempre.

```
mensaje → matcher determinístico (camino rápido)
        → si no lo entiende: el modelo clasifica la intención
        → Go valida el JSON contra un enum cerrado
        → Go responde con Business / Services / Hours de PostgreSQL
```

Lo que el modelo **puede** devolver es un objeto pequeño y validado: una
intención de una lista cerrada, dos pistas de texto acotadas y una confianza.
Lo que **no** puede hacer: escribir la respuesta al cliente, inventar un precio,
un horario, una ubicación o un enlace, ver el catálogo, decidir el negocio o
ejecutar nada. Las pistas se resuelven contra los datos reales: si el modelo
sugiere un servicio que no existe, el bot responde con el catálogo, no con el
invento.

Todo lo que el matcher entiende (`ping`, `servicios`, `precios`, `quiero una
cita`, `ubicación`, `horarios`, `abren hoy`, `están abiertos ahora`…) se responde
**sin llamar al modelo**.

Ante un 429 o un 503 se reintenta **una sola vez**, con ~200 ms de espera, dentro
del mismo presupuesto. Cualquier otro fallo —4xx, JSON inválido, cancelación— no
se reintenta. Un reintento del mismo mensaje **no** consume una segunda unidad de
`AI_MAX_REQUESTS_PER_MINUTE`.

Si el proveedor falla, tarda más de `AI_TIMEOUT`, devuelve JSON inválido, una
intención fuera del enum, una confianza por debajo de `AI_MIN_CONFIDENCE` o se
agota `AI_MAX_REQUESTS_PER_MINUTE`, el bot responde como si la IA no existiera.
A Meta siempre se le contesta 200.

El proveedor real es **Gemini** por `net/http`, con `responseSchema` para que la
salida venga ya estructurada. Aun así, `ai.ParseInterpretation` en Go sigue
siendo la frontera de confianza: valida el enum, el rango de `confidence` y la
longitud de las pistas aunque el esquema del proveedor ya lo prometa.

Para probar el clasificador sin WhatsApp:

```bash
GEMINI_API_KEY=... go run ./cmd/ai-test "quiero quedar fresh, qué manejan?"
GEMINI_API_KEY=... go run ./cmd/ai-test -probe "hola"   # aísla qué capa falla
```

Imprime el modelo y el timeout que está usando, y por frase: `intent`, las
pistas, `confidence`, `latency_ms`, `usable_by_go` y los tokens. Ante un fallo
distingue `error=provider status=... provider_message=...` de
`error=timeout timeout_source=context|http_client`. Nunca la clave, el prompt ni
la respuesta cruda.

`-probe` envía la petición por capas y se detiene en la primera que incumple lo
que se le exige. Lo exigido sube con lo enviado: A `contents`, B
`+systemInstruction` y C `+temperature/maxOutputTokens` solo piden que llegue
texto —una respuesta libre ahí es un éxito de la API, no un fallo—; D
`+responseMimeType` informa si el texto es JSON sin exigirlo; E `+responseSchema`
y F `+thinkingLevel` ya exigen JSON válido y que pase `ParseInterpretation`.

Cada capa reporta por separado `transport`, `http_status`, `text_received`,
`json_valid`, `interpretation_valid`, `finish_reason`, `latency_ms` y los
tokens. El texto generado nunca se imprime.

| Variable | Por defecto | Qué hace |
| --- | --- | --- |
| `AI_ENABLED` | `false` | Enciende la capa |
| `AI_INTERPRETER` | `gemini` | `gemini` o `mock` (reglas locales, sin red ni clave) |
| `GEMINI_API_KEY` | — | Obligatoria solo con `gemini` y `AI_ENABLED=true` |
| `AI_MODEL` | `gemini-3.5-flash-lite` | Modelo del proveedor (p50 728 ms medido; cualquier otro se prueba sin tocar código) |
| `AI_THINKING_LEVEL` | vacío (= `minimal`) | Razonamiento del modelo; `none` omite el campo |
| `AI_TIMEOUT` | `5s` | Presupuesto TOTAL de una interpretación: primer intento + espera + reintento |
| `AI_MIN_CONFIDENCE` | `0.75` | Umbral por debajo del cual se ignora |
| `AI_MAX_REQUESTS_PER_MINUTE` | `20` | Techo de llamadas al modelo, por instancia |

`AI_INTERPRETER` es distinta de `AI_PROVIDER`, que sigue configurando el
proveedor de la ruta de prueba `/api/v1/messages/test`.

Los logs registran `ai_used`, `intent`, `confidence`, `provider`, `latency_ms` y
la categoría del error. Nunca el mensaje del cliente, el prompt ni la respuesta
cruda del modelo.

## Pilot Runbook

Cómo operar el bot durante un piloto pequeño. Ningún valor real aparece aquí:
solo nombres de variables.

### 1. Base de datos y migraciones

```bash
docker compose up -d postgres
make migrate-up        # aplica lo pendiente
make migrate-status    # versión aplicada
```

Las migraciones corren solas al levantar el stack: el job `migrate` va antes que
`api`, `bot` e `image`, y si falla los servicios no arrancan.

### 2. Arrancar el bot

```bash
docker compose up -d bot
docker compose logs -f bot
```

### 3. Variables requeridas

Solo los nombres; los valores van en `.env`, que está en `.gitignore`.

| Cuándo | Variables |
| --- | --- |
| Siempre | `DATABASE_URL` (obligatoria con WhatsApp activo) |
| `WHATSAPP_ENABLED=true` | `WHATSAPP_VERIFY_TOKEN`, `WHATSAPP_ACCESS_TOKEN`, `META_APP_SECRET`, `WHATSAPP_GRAPH_API_VERSION` |
| `AI_ENABLED=true` | `AI_INTERPRETER`, `GEMINI_API_KEY` (solo con `gemini`), `AI_MODEL`, `AI_TIMEOUT`, `AI_MIN_CONFIDENCE`, `AI_MAX_REQUESTS_PER_MINUTE`, `AI_THINKING_LEVEL` |

Ambos interruptores están en `false` por defecto. Si activas uno y le falta una
variable, el servicio **no arranca** y dice cuál falta: es preferible a
descubrirlo con el primer mensaje de un cliente.

### 4. Comprobar que está vivo

```bash
curl -s localhost:8082/health   # el proceso responde
curl -s localhost:8082/ready    # además, PostgreSQL contesta
```

`/ready` solo existe con WhatsApp activo y devuelve **503** si la base no
responde. Es el que hay que mirar antes de dar por bueno el piloto: sin base no
se puede resolver el negocio de un `phone_number_id` y no se contestaría a
nadie.

### 5. Leer los logs

Cada mensaje deja una línea `respuesta resuelta` con el camino que tomó:

| `path` | Qué pasó |
| --- | --- |
| `matcher` | Lo resolvió el matcher determinístico. Sin IA, sin coste. |
| `ia` | El matcher no lo entendió y la interpretación del modelo se usó. |
| `fallback` | Nadie lo entendió: el cliente recibió el saludo genérico. |
| `confianza_baja` / `intencion_no_accionable` | El modelo contestó, pero no lo bastante bien. |
| `booking_conversation_start` | Arrancó una reserva dentro de WhatsApp. |
| `booking_conversation` | Un paso de una reserva en curso. |
| `booking_conversation_giveup` | La reserva se abandonó y el cliente recibió el enlace externo. |

Campos útiles: `business_id`, `message_id`, `phone_number_id`, `from`
(enmascarado), `ai_used`, `interpreter`, `model`, `intent`, `confidence`,
`attempts`, `latency_ms`, `error_category`, `provider_status`.

En los caminos de reserva, además: `step` (el paso que respondía el mensaje) y
`next` (dónde quedó el cliente; vacío = la conversación terminó). Con esos dos
se ve **en qué paso abandona la gente**, que es el dato que un piloto necesita:

```bash
# Embudo: cuántos mensajes atendió cada paso
docker compose logs bot | grep -o '"step":"[a-z]*"' | sort | uniq -c

# Reservas completadas
docker compose logs bot | grep '"msg":"cita creada"'

# Abandonos
docker compose logs bot | grep '"path":"booking_conversation_giveup"'
```

Cada reserva completada deja una línea `cita creada` con `appointment_id`,
`business_id`, `service_id`, `starts_at` y `duration_min`. **Sin el nombre ni el
teléfono de quien reservó**: para eso está la base.

Los `path=fallback` son la lista de trabajo: son los mensajes que hoy no se
saben contestar.

```bash
docker compose logs bot | grep '"path":"fallback"'
docker compose logs bot | grep '"ai_used":true'
docker compose logs bot | grep '"level":"ERROR"'
```

Lo que **nunca** aparece en el log: el texto del cliente (solo su longitud), el
prompt, la respuesta cruda del modelo, ninguna clave y el teléfono completo.

### 6. Detenerlo

```bash
docker compose stop bot     # solo el bot
docker compose down         # todo, conservando los datos
```

`make clean` borra el volumen de PostgreSQL. No es una forma de reiniciar: es
una forma de perder los datos del piloto.

### 7. Qué sobrevive a un reinicio

| Estado | Dónde vive | Al reiniciar |
| --- | --- | --- |
| Citas | tabla `appointments` | se conservan |
| Mensajes ya contestados | tabla `processed_messages` | se conservan: un reenvío de Meta se sigue descartando |
| Conversaciones a medias | memoria del proceso | **se pierden**: el cliente tiene que escribir "quiero una cita" otra vez |
| Cuota de llamadas a la IA | memoria del proceso | se reinicia |

Los servicios llevan `restart: unless-stopped`: un crash se recupera solo. El
`healthcheck` marca el contenedor como `unhealthy`, pero **Docker no lo reinicia
por eso**; el reinicio automático cubre la caída del proceso, que es el fallo
real que se ha visto.

```bash
docker compose ps           # STATUS dice healthy / unhealthy
curl -s localhost:8082/ready
```

### 8. Desplegar

```bash
# 1. Verificar antes de tocar nada
gofmt -l services packages          # sin salida
cd services/bot && go vet ./... && go test ./... && cd -
npm run typecheck && npm test

# 2. Respaldar lo que no se puede reconstruir
cp .env .env.backup                 # fuera de la máquina, cifrado
docker compose exec -T postgres pg_dump -U kno kno > backup-$(date +%F).sql

# 3. Etiquetar lo que se despliega
git tag piloto-$(date +%Y%m%d) && git push --tags

# 4. Desplegar
docker compose build bot
docker compose up -d bot            # migrate corre antes, solo
docker compose run --rm migrate -path /migrations \
  -database "postgres://kno:kno@postgres:5432/kno?sslmode=disable" version
```

### 9. Smoke test

Sin esto, un despliegue no está terminado.

```bash
curl -s localhost:8082/ready        # {"status":"ready","database":"ok"}
docker compose ps                   # bot: healthy
```

Y desde WhatsApp, con un teléfono real:

1. `hola` → responde el saludo.
2. `donde estan` → responde el enlace de Maps.
3. `quiero una cita` → abre el menú de servicios.
4. `cancelar` → cierra la reserva sin crear nada.

Comprobar en el log que apareció `booking_conversation_start` y que
`appointments` no creció:

```bash
docker compose logs --tail 50 bot | grep booking_conversation
docker compose exec -T postgres psql -U kno -d kno -c "SELECT count(*) FROM appointments;"
```

### 10. Rollback

```bash
git checkout <tag anterior>
docker compose build bot
docker compose up -d bot
```

Y repetir el smoke test.

**Las migraciones no se revierten**: este repo solo tiene `.up.sql`. Por eso
toda migración debe ser **compatible hacia atrás** —tablas nuevas, columnas
nuevas nullable— de modo que el binario anterior siga funcionando con el esquema
nuevo. `000006_processed_messages` cumple: si se vuelve a una versión que no
conoce la tabla, el bot deduplica en memoria y la tabla se queda ahí sin
molestar. Si alguna vez hace falta una migración que rompa eso, el rollback deja
de ser un `git checkout` y hay que planearlo aparte.

### 11. Troubleshooting

**El bot no arranca y menciona `DATABASE_URL`** — falta la variable con
`WHATSAPP_ENABLED=true`, o PostgreSQL no está levantado. Comprueba
`docker compose ps postgres` y que esté `healthy`.

**Los mensajes entran pero nadie recibe respuesta** — busca
`"status":"send_failed"` en el log. Un `Graph API respondió 401 (code=190)` es
el access token de Meta caducado: los tokens temporales del panel duran ~24 h.
Renuévalo en `.env` y `docker compose up -d bot`. `code=131030` significa que el
destinatario no está en la lista de permitidos del número de prueba.

**Meta no entrega nada** — no hay POST en el log. Comprueba, en este orden: que
el túnel siga vivo y `GET <url>/health` dé 200; que la Callback URL en Meta sea
la de ahora (un Quick Tunnel cambia de URL en cada arranque); y que la app esté
suscrita a la WABA, no solo al campo `messages`.

**La IA no responde** — busca `error_category`. `provider_503` o `provider_429`
son saturación del proveedor: se reintenta una vez sola y luego cae al fallback.
`timeout` significa que se pasó de `AI_TIMEOUT`. `rate_limited` es el tope local
de `AI_MAX_REQUESTS_PER_MINUTE`, no del proveedor. En todos los casos el cliente
recibe respuesta: la determinística.

### 8. Límites conocidos del piloto

No son bugs: son decisiones tomadas para no sobreconstruir antes de tiempo.

- **Deduplicación en memoria y por instancia.** Cubre el reenvío de Meta, no un
  reinicio del proceso ni un segundo contenedor. Con dos réplicas, un mensaje
  podría contestarse dos veces.
- **Límite de IA en memoria y por instancia.** `AI_MAX_REQUESTS_PER_MINUTE` es
  por proceso; con varias réplicas el tope real se multiplica.
- **Sin memoria conversacional.** Cada mensaje se atiende solo: no se recuerda lo
  anterior ni se encadenan preguntas.
- **Sin disponibilidad real de Setmore.** El bot da el enlace de reservas; no
  sabe qué huecos hay ni confirma citas.
- **Sin festivos ni excepciones por fecha.** El horario es el semanal publicado;
  un día cerrado por fiesta se anunciaría como abierto.
- **Sin horario partido.** Un tramo por día: no se puede modelar 8–13 y 16–20.
- **Sin comprensión de horas concretas.** "¿Mañana a las 4 alcanzo?" responde el
  horario del día, no si a esa hora hay hueco.
- **Túnel temporal.** Con Cloudflare Quick Tunnel la URL cambia en cada
  arranque y hay que actualizar la Callback URL en Meta.
- **Token de Meta temporal.** Si se usa el del panel, caduca en ~24 h. Para el
  piloto conviene un token de Usuario del Sistema, sin caducidad.

### Qué NO está conectado todavía

Kafka y el procesamiento real de imágenes. Las interfaces (`events.Publisher`,
`ai.Provider`) ya están puestas para que entren sin reescribir los servicios. El
frontend todavía no consume la API: sigue con sus datos locales.
