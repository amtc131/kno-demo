# Servicios Go

Aplica a `services/api`, `services/bot`, `services/image` y `packages/events`.
Cada servicio es un módulo Go independiente; que `api` y `bot` tengan ambos
`internal/business` o `internal/httpx` es deliberado, no una deuda que unificar.

Stack: Go 1.23, stdlib primero. Las únicas dependencias externas son `jackc/pgx/v5`,
`golang.org/x/crypto` y los codecs de imagen. Al añadir una, se usa la versión que ya
esté en el repo.

## Anatomía de un paquete de dominio

```
<dominio>.go   tipos, errores del dominio, interfaz Repository, MemoryRepository
postgres.go    PostgresRepository
service.go     lógica de negocio (solo si la hay); no conoce HTTP
handler.go     HTTP (solo si lo expone); no lleva lógica de negocio
```

- `var _ Repository = (*PostgresRepository)(nil)` para las dos implementaciones.
- La proyección de columnas va en una `const` única por tabla (`businessColumns`,
  `appointmentColumns`): así no puede desalinearse del `Scan`.
- SQL a la vista y siempre parametrizado (`$1`), nunca concatenado. Sin ORM.
- **`pgx` no sale del repositorio**: `errors.Is(err, pgx.ErrNoRows)` se traduce al error
  del dominio. Quien llama no importa `pgx`.
- Errores del dominio como `var Err… = errors.New("<paquete>: …")`, en español.
- Si algo depende del tiempo, se inyecta el reloj (`now func() time.Time`) para poder
  probarlo sin esperar. Nada de `time.Now()` dentro de la lógica.
- Comentarios que explican **por qué**, no qué hace la línea siguiente.

## Multi-tenancy: invariantes no negociables

- Todo método de repositorio recibe `businessID`, **aunque el id del registro ya sea
  único**. Con un id suelto no se debe poder alcanzar el dato de otro negocio.
- Guarda `ErrEmptyBusinessID` al principio del método: sin negocio no se consulta nada.
- Un acceso cruzado devuelve `ErrNotFound`. No se distingue "no existe" de "es de otro".
- `businessId` obligatorio en toda petición y evento; sin él, 400.

## Costuras que no se saltan

`events.Publisher`, `ai.Provider` y `business.Repository` son los puntos de extensión del
sistema. Añadir un proveedor o un almacén es implementar la interfaz, nunca puentearla.

## Auth (`services/api/internal/auth`)

Sesión en cookie HttpOnly. En `sessions` se guarda el **SHA-256** del token, nunca el
token. Toda escritura autenticada se compone `RequireAuth(logger, RequireCSRF(handler))`;
los endpoints públicos no se envuelven. Antes de una escritura por negocio,
`Service.CanManage(userID, businessID)`. **Nunca registrar en log email, contraseña ni
token.** El rate limiter del login es en memoria y por instancia: sustituirlo antes de
escalar horizontalmente. La IP sale de `httpx.ClientIP`, que ignora `X-Forwarded-For`
salvo que `TRUSTED_PROXIES` lo autorice.

## Tests

- Unitarios contra `MemoryRepository`, sin base de datos.
- **El repositorio en memoria imita las restricciones de la base** (claves foráneas,
  exclusión de solapes). Si se relaja aquí, el test deja de probar la regla real.
- Integración: `os.Getenv("TEST_DATABASE_URL")` y `t.Skip` si no está, para que
  `go test ./...` siga siendo ejecutable sin PostgreSQL.
- Tabla de casos con subtests para las validaciones; un `Service` nuevo por caso, para que
  ninguno dependa del estado que dejó el anterior.
