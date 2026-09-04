---
name: kno-release
description: Cerrar una versión de KNO — revisar qué entra, verificar, decidir la versión SemVer, actualizar el CHANGELOG y preparar commit y tag locales. Usar cuando se quiera preparar o crear un release. Nunca hace push.
---

# Release de KNO

Procedimiento. Las reglas —seguridad, Conventional Commits, SemVer, tags— están
en `.claude/rules/git.md` y aquí no se repiten: **leerlo antes de empezar**.

Por defecto este skill **prepara y propone**. Solo crea el commit y el tag si el
usuario lo pide explícitamente, y **nunca hace push**.

## 1. Mirar dónde estamos

```bash
git status
git diff
git diff --cached
git branch --show-current
git tag -l
git log --oneline "$(git describe --tags --abbrev=0)"..HEAD
```

Si no hay ningún tag, el historial relevante es el repositorio entero: usar
`git log --oneline` y quedarse con lo que de verdad describe el producto.

## 2. Decidir qué entra

Separar lo que pertenece al release de lo que estaba de paso en el árbol. Si hay
cambios ajenos a la tarea, **no se incluyen y se reportan**.

## 3. Revisar riesgo de secretos

Antes de proponer nada, mirar la lista de archivos por si hay `.env`, tokens,
credenciales, volcados o cosas que no deberían estar:

```bash
git status --short
git diff --cached --name-only
git ls-files | grep -iE '\.env$|secret|token|credential|dump|\.sql\.gz$'
```

**Nombrar el archivo y el riesgo, nunca imprimir el contenido.** Un hallazgo aquí
detiene el release hasta que el usuario decida.

## 4. Verificar

Leer `.claude/rules/verificacion.md` y ejecutar **solo lo que los archivos
tocados exigen**: si el release no toca `src/`, no se corre el frontend; si no
toca un módulo Go, no se corre.

Un release no se prepara con verificaciones en rojo. Si algo falla y es un fallo
conocido y ajeno —el `services/image` por cgo, por ejemplo—, se dice como tal.

## 5. Elegir la versión

Del último tag más el tipo de cambios acumulados. Recordar que los nombres de
hito internos no son versiones del producto (ver `git.md`).

Comprobar que el tag propuesto no existe:

```bash
git tag -l vX.Y.Z
```

## 6. Escribir el CHANGELOG

`CHANGELOG.md`, formato Keep a Changelog:

```markdown
## [X.Y.Z] - AAAA-MM-DD

### Added
### Changed
### Fixed
### Removed
```

Solo las secciones con contenido. Se describe **qué cambia para quien usa KNO**,
no el detalle interno: "el cliente puede reservar desde WhatsApp diciendo el
servicio y el día en un mismo mensaje", no "se añadió fill.go".

Lo que sale de `[Unreleased]` pasa a la versión nueva.

## 7. Proponer

Versión, mensaje de commit, tag y un resumen de lo que entra.

## 8. Enseñar el resumen antes de tocar nada

```
Release:        vX.Y.Z
Commit:         feat: ...
Archivos:       ...
Verificaciones: ...
Changelog:      ...
Tag:            vX.Y.Z
Push:           NO
```

## 9. Parar aquí

Si la invocación era para **preparar o revisar**, el trabajo termina en el paso 8.

Solo si el usuario pidió explícitamente crear el release local:

```bash
git add <archivo> <archivo> ...     # explícito, nunca "git add ."
git commit -m "..."
git tag -a vX.Y.Z -m "KNO vX.Y.Z"
```

## 10. Comprobar lo que quedó

```bash
git status
git log -1 --oneline
git tag --points-at HEAD
```

## 11. Push: nunca automático

Se le dice al usuario qué ejecutar si quiere publicarlo:

```bash
git push origin main
git push origin vX.Y.Z
```

Y se para. El push es suyo.
