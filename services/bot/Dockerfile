# Build
FROM golang:1.23-alpine AS build

WORKDIR /src

# Los go.mod primero: la capa de dependencias solo se invalida si cambian.
COPY packages/events/go.mod packages/events/
COPY services/bot/go.mod services/bot/go.sum services/bot/
RUN cd services/bot && go mod download

COPY packages/events/ packages/events/
COPY services/bot/ services/bot/

# Binario estático: la imagen final no necesita libc ni toolchain.
RUN cd services/bot \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/bot .

# Runtime
FROM alpine:3.20

RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 kno

COPY --from=build /out/bot /usr/local/bin/bot

USER kno
EXPOSE 8082

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8082/health || exit 1

ENTRYPOINT ["/usr/local/bin/bot"]
