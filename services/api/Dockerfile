# Build
FROM golang:1.23-alpine AS build

WORKDIR /src

# Los manifiestos primero: la capa de dependencias solo se invalida si cambian.
COPY services/api/go.mod services/api/go.sum services/api/
RUN cd services/api && go mod download

COPY services/api/ services/api/

# Binario estático: la imagen final no necesita libc ni toolchain.
RUN cd services/api \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api .

# Runtime
FROM alpine:3.20

RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 kno

COPY --from=build /out/api /usr/local/bin/api

USER kno
EXPOSE 8081

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8081/health || exit 1

ENTRYPOINT ["/usr/local/bin/api"]
