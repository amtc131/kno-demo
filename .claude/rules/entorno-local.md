# Trampas del entorno local

Ficha de referencia. No se carga sola: la leen los skills antes de tocar Docker o la base.

Todo lo de aquí es específico de la máquina de desarrollo (Windows + Git Bash). En CI
(Linux) nada de esto aplica.

## `make` puede no existir

No está garantizado en el PATH. Los objetivos del `Makefile` se ejecutan entonces con el
comando que envuelven:

| Objetivo | Comando equivalente |
| --- | --- |
| `make up` | `docker compose up --build -d` |
| `make down` | `docker compose down` |
| `make migrate-up` | `docker compose run --rm migrate -path /migrations -database "postgres://kno:kno@postgres:5432/kno?sslmode=disable" up` |
| `make migrate-version` | igual, terminando en `version` en lugar de `up` |

Comprobar con `which make` antes de asumir.

## Git Bash reescribe las rutas

`-path /migrations` se convierte en `C:/Program Files/Git/migrations` y el contenedor falla
con `failed to open source`. Se desactiva la conversión en la misma línea:

```bash
export MSYS_NO_PATHCONV=1
```

Afecta a cualquier argumento que empiece por `/` y vaya destinado a un contenedor.

## Docker Desktop puede estar parado

Si `docker compose ps` responde `failed to connect to the docker API`, hay que arrancarlo
y esperar a que el daemon acepte conexiones:

```bash
until docker info >/dev/null 2>&1; do sleep 5; done
```

Arrancar Docker Desktop es una acción visible en la máquina del usuario: avisar antes.

## Base de pruebas

Los tests de integración necesitan la variable; sin ella se saltan sin avisar:

```bash
TEST_DATABASE_URL="postgres://kno:kno@localhost:5432/kno?sslmode=disable" go test ./... -count=1
```

Credenciales del `docker-compose.yml` local, no son un secreto. **Ninguna credencial real
va en un archivo del repo.**

## `psql` dentro del contenedor

```bash
docker compose exec -T postgres psql -U kno -d kno -c "<consulta>"
```

`\echo` y otras metaórdenes de psql no funcionan dentro de `-c`: se usa un `-c` por
consulta.

## Destructivo

`docker compose down -v` y `make clean` borran el volumen de PostgreSQL. No se ejecutan sin
pedirlo (la regla completa está en `infrastructure/postgres/CLAUDE.md`).
