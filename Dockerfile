# Build the frontend.
FROM oven/bun:1 AS web
WORKDIR /app
COPY frontend/package.json frontend/bun.lock ./
RUN --mount=type=cache,target=/root/.bun/install/cache bun install --frozen-lockfile
COPY frontend/ ./
RUN bun run build

# Build a static Go binary.
FROM golang:1.27-alpine AS api
WORKDIR /src
COPY backend/ ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/sheep-manager ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache tzdata \
    && addgroup -S app && adduser -S app -G app \
    && mkdir -p /data/uploads /app/web \
    && chown -R app:app /data /app
COPY --from=api /out/sheep-manager /app/sheep-manager
COPY --from=web /app/dist /app/web
USER app
ENV APP_ENV=production \
    SERVER_MODE=all \
    FRONTEND_DIR=/app/web \
    DATABASE_DSN="file:/data/sheep-manager.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_txlock=immediate" \
    STORAGE_DRIVER=local \
    STORAGE_LOCAL_PATH=/data/uploads
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
ENTRYPOINT ["/app/sheep-manager"]
