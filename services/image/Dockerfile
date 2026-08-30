# Build
FROM golang:1.23-alpine AS build

# gcc/musl-dev son necesarios porque el codificador WebP (chai2010/webp) trae
# libwebp en C y se compila con cgo. No hace falta ninguna librería del sistema:
# el código C viene dentro del módulo.
RUN apk add --no-cache gcc musl-dev

WORKDIR /src

# Los manifiestos primero: la capa de dependencias solo se invalida si cambian.
COPY packages/events/go.mod packages/events/
COPY services/image/go.mod services/image/go.sum services/image/
RUN cd services/image && go mod download

COPY packages/events/ packages/events/
COPY services/image/ services/image/

# Enlazado estático: aunque se compile con cgo, la imagen final no necesita
# librerías compartidas.
RUN cd services/image \
    && CGO_ENABLED=1 GOOS=linux go build -trimpath \
       -ldflags="-s -w -extldflags '-static'" -o /out/image .

# Runtime
FROM alpine:3.20

RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 kno

COPY --from=build /out/image /usr/local/bin/image

# Las imágenes procesadas viven aquí; en compose es un volumen.
RUN mkdir -p /data/images && chown -R kno:kno /data

USER kno
EXPOSE 8083

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8083/health || exit 1

ENTRYPOINT ["/usr/local/bin/image"]
