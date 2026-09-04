# Secuencia de validación

Ficha de referencia. No se carga sola: la leen los skills cuando toca verificar.
**Los comandos están en la tabla del `CLAUDE.md` raíz**, que siempre está cargado; aquí va
el orden y, sobre todo, cómo leer lo que devuelven.

## Orden

1. Frontend, solo si se tocó `src/`: typecheck y tests.
2. Cada módulo Go tocado: `gofmt`, `vet`, `test`.
3. Barrido de los cuatro módulos solo si el cambio cruza varios.
4. `git diff` del propio cambio antes de reportar.

Ejecutar solo lo que el cambio toca. Un cambio de SQL no necesita los tests del frontend.

Módulos Go: `packages/events`, `services/api`, `services/bot`, `services/image`.
`gofmt -l` sin salida = todo formateado. Si lista archivos, `gofmt -w` sobre ellos.

## Cómo leer los resultados

- **`services/image` puede fallar al compilar en local** por `cgo`/`webp` sin compilador C.
  Es del entorno, no del código: no se intenta arreglar y no se reporta como fallo propio.
  En CI (Linux) compila bien.
- **`ok … (cached)` no es una ejecución.** Para verificar de verdad tras un cambio de
  entorno o de base, añadir `-count=1`.
- **Los tests de integración se saltan en silencio** sin `TEST_DATABASE_URL`. Un total de
  "N PASS" puede esconder varios `SKIP`. Si el trabajo dependía de la base, contar los
  `--- SKIP` explícitamente antes de dar algo por validado.

## Al reportar

Decir qué se ejecutó y qué salió, sin adornos. Si algo no se pudo ejecutar, decir cuál y
por qué, en vez de omitirlo. Un fallo preexistente y ajeno se nombra como tal: no se
esconde ni se arregla de paso.

No declarar terminado lo que no se verificó.
