# Git, versionado y releases

Ficha de referencia. No se carga sola: la leen los skills, y se consulta antes de
tocar el historial.

## Seguridad

- **Nunca `git push` sin autorización explícita del usuario.** Commit, tag y push
  son tres operaciones separadas y se autorizan por separado.
- **Nunca `push --force`.** Nunca reescribir historial ya publicado.
- **Nunca reutilizar, mover ni sobrescribir un tag existente.** Antes de crear
  uno, comprobar que no existe.
- **Nunca incluir** `.env`, tokens, credenciales, volcados de producción ni
  archivos sensibles. Si se detecta uno, se nombra el archivo y el riesgo; **no
  se imprime el contenido**.
- Antes de preparar nada, mirar `git status` y `git diff`.
- **No usar `git add .` ni `git add -A`.** El staging es explícito, archivo por
  archivo, y solo de lo que pertenece al cambio.
- Si aparecen archivos inesperados o cambios ajenos a la tarea, **detenerse y
  reportarlos** en vez de incluirlos o descartarlos por cuenta propia.

## Commits

Conventional Commits:

| Tipo | Cuándo |
| --- | --- |
| `feat` | funcionalidad nueva |
| `fix` | corrección |
| `refactor` | cambio interno sin cambio de comportamiento |
| `test` | pruebas |
| `docs` | documentación |
| `chore` | mantenimiento |
| `ci` | CI/CD |
| `build` | build o dependencias |

- El mensaje describe **el resultado del cambio**, no el proceso que llevó a él
  ni quién lo escribió.
- **No crear un commit con verificaciones requeridas en rojo.** Ver
  `.claude/rules/verificacion.md`.
- No mezclar cambios independientes en un mismo commit cuando puedan separarse
  razonablemente.

## Versionado

Semantic Versioning, `vMAJOR.MINOR.PATCH`.

| Parte | Cuándo sube |
| --- | --- |
| MAJOR | cambio incompatible |
| MINOR | funcionalidad nueva compatible |
| PATCH | corrección compatible |

Mientras KNO esté antes de `v1.0.0`, criterio pragmático: funcionalidad
importante sube MINOR, las correcciones suben PATCH, y **MAJOR no sube nunca de
forma automática** — es una decisión explícita del usuario.

**Los nombres internos no son versiones del producto.** "Booking Conversation
V1.2" es el nombre de un hito de trabajo; no implica que KNO sea `v1.2.0`. La
versión sale del último tag y del tipo de cambios acumulados desde él.

## Tags

- Un tag marca una **release verificada**, no cada commit.
- Siempre anotados: `git tag -a vX.Y.Z -m "KNO vX.Y.Z"`.
- Comprobar antes que no exista: `git tag -l vX.Y.Z`.

**Aviso sobre el historial de este repo:** el primer tag es `v0.1.0-bot`. Ese
sufijo lo convierte, en SemVer, en una *pre-release* de `v0.1.0` —es decir,
`v0.1.0-bot` precede a `v0.1.0`—, aunque no fuera esa la intención. Se queda
como está, porque un tag no se mueve. Los tags siguientes usan `vX.Y.Z` a secas
y conviene evitar `v0.1.0` para no arrastrar la ambigüedad.

## Push

`/kno-release` puede preparar commit y tag **locales**. No ejecuta nunca, por su
cuenta:

```
git push
git push --tags
git push --force
```

El push lo pide el usuario, explícitamente, y se hace en una acción aparte.

## Qué no entra en un release

- Cualquier cosa ignorada por `.gitignore` (`.env`, `node_modules`, `dist`).
- Artefactos de medición o de una sesión de trabajo: resultados de benchmarks,
  volcados, logs, archivos temporales.
- Cambios ajenos al release que estén en el árbol de trabajo.

Si un artefacto de esos **ya está en el historial**, sacarlo de `HEAD` es un
commit normal; purgarlo del historial sería reescribirlo, y eso no se hace sin
una decisión explícita del usuario.
