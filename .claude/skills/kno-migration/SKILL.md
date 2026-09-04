---
name: kno-migration
description: Crear y validar una migración de PostgreSQL en KNO — escribir el .up.sql, aplicarlo contra la base real y verificar el resultado en el catálogo del sistema. Usar siempre que una tarea cambie el esquema (tablas, columnas, constraints, índices o datos semilla).
---

# Migración en KNO

Procedimiento. Las convenciones del esquema están en
`infrastructure/postgres/CLAUDE.md`, que se carga al abrir esa carpeta; aquí no se repiten.

## 1. Antes de escribir

Leer el esquema vigente en `migrations/`, no de memoria. Comprobar concretamente si la
tabla o la columna **ya existen**: en este repo hay estructura creada antes que su
consumidor, y extenderla es lo correcto.

Número: el siguiente libre. Nunca editar una migración existente.

## 2. Escribir el `.up.sql`

Comentar el **porqué** de cada decisión no obvia, en español, como las migraciones que ya
están. Un `ALTER` que endurece una columna debe decir en el comentario qué hacer si la
tabla tuviera filas en algún entorno.

## 3. Preparar el entorno

Leer `.claude/rules/entorno-local.md`. Resume las tres trampas: `make` puede no existir,
Git Bash reescribe `-path /migrations`, y Docker Desktop puede estar parado.

Levantar el stack y aplicar. El contenedor `migrate` del `docker compose up` ya aplica las
pendientes; un `up` posterior debe responder `no change`.

## 4. Verificar contra la base, no contra el archivo

Que el `.sql` esté escrito no significa que se haya aplicado. Comprobar:

```sql
SELECT version, dirty FROM schema_migrations;   -- versión esperada, dirty = false
```

Y después, en el catálogo del sistema:

| Qué | Dónde mirar |
| --- | --- |
| Columnas, tipos, nullabilidad | `information_schema.columns` |
| Constraints y su definición real | `pg_constraint` con `pg_get_constraintdef(oid)` |
| Índices | `pg_indexes` |
| Extensiones | `pg_extension` |
| Backfill de datos | la propia tabla, y una consulta de las filas que quedaron en `NULL` |

Una constraint que solo existe en el archivo no existe.

## 5. Probar el comportamiento, no solo la forma

Si la migración añade una garantía (una constraint, una exclusión, un `CHECK`), ejecutar
un caso que **debe** violarla y confirmar que la base lo rechaza. Que la constraint aparezca
en `pg_constraint` no demuestra que haga lo que se cree.

Limpiar las filas de prueba después.

## 6. Tests de integración

Ejecutarlos con `TEST_DATABASE_URL` y **contar los `SKIP`**: sin la variable se saltan en
silencio y el total parece verde. Ver `.claude/rules/verificacion.md`.

## 7. Reportar

Versión aplicada y `dirty`. Constraints e índices verificados, citando lo que devolvió el
catálogo. Resultado del backfill con datos reales. Tests de integración: cuántos pasaron y
cuántos se saltaron. Problemas del entorno, separados de los del código.

## Nunca

- Editar una migración ya aplicada.
- Dar por aplicada una migración sin haber consultado `schema_migrations`.
