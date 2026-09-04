---
name: kno-task
description: Ciclo de trabajo para implementar o modificar algo en KNO — inspeccionar el código antes de tocarlo, proponer el plan, implementar y verificar. Usar para cualquier tarea de implementación, corrección o ajuste en el repo de KNO, salvo que sea solo un cambio de esquema (para eso, kno-migration).
---

# Ciclo de tarea en KNO

Procedimiento. El criterio técnico lo aportan los `CLAUDE.md` de cada carpeta, que se
cargan al abrir archivos de esa área; aquí no se repiten.

## 1. Encuadrar

Leer el encargo y decidir el alcance. Si dos lecturas razonables llevan a trabajos
distintos, preguntar **antes** de escribir código. Si la duda no cambia el resultado,
decidir y decirlo.

Si la tarea propone funcionalidad nueva o un cambio de arquitectura, consultar `ROADMAP.md`
antes: hay una regla explícita de no adelantarse a tecnología que el producto no necesita.

## 2. Inspeccionar antes de tocar

Exploración progresiva según el `CLAUDE.md` raíz. Buscar específicamente:

- **Si ya existe algo equivalente.** Este repo tiene tablas y paquetes creados antes de
  tener consumidor. Extender lo que hay gana a crear una estructura paralela.
- Qué patrón sigue el vecino más parecido, para no inventar uno nuevo.
- Quién consume lo que se va a cambiar (`Grep` acotado por carpeta).

## 3. Reportar el plan, luego implementar

Antes de editar, en pocas líneas:

- **Qué se reutiliza** de lo que ya existe.
- **Qué archivos** se crean o modifican.
- **Dónde el diseño se desvía del encargo** y por qué (por ejemplo: el encargo pide una
  tabla nueva y ya existe una que hay que extender).

Después implementar en el mismo turno, salvo que la tarea sea grande o arriesgada, o que
se haya pedido solo el plan. No esperar aprobación para trabajo rutinario.

## 4. Implementar

- `Edit` sobre `Write` cuando el archivo ya existe. Cambios pequeños y localizados.
- No refactorizar lo que la tarea no pide. No reformatear por preferencia de estilo.
- No añadir dependencias sin pedirlo.
- Si el cambio toca el esquema, seguir `kno-migration` para esa parte.

## 5. Verificar

Leer `.claude/rules/verificacion.md` y seguirlo, ejecutando solo lo que el cambio toca.
Si hay que levantar Docker o la base, leer antes `.claude/rules/entorno-local.md`.

Revisar `git diff` del propio cambio antes de reportar.

## 6. Reportar

- Qué cambió, por archivo. Sin resumir lo que el diff ya muestra.
- Qué se ejecutó y qué salió. Si algo no se pudo ejecutar, cuál y por qué.
- **Deuda técnica encontrada**: lo que se vio de camino y no se arregló, con el motivo.
- Qué quedó fuera del alcance, si algo quedó fuera.

No declarar terminado lo que no se verificó.
