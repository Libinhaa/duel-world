# syntax=docker/dockerfile:1
FROM golang:1.23-alpine AS builder
WORKDIR /src

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/duelworld-api ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata wget && adduser -D -u 10001 duelworld
WORKDIR /app

COPY --from=builder /out/duelworld-api /app/duelworld-api
COPY web/ /app/web/
COPY backend/migrations/ /app/migrations/
RUN chown -R duelworld:duelworld /app

USER duelworld
ENV SERVER_ENV=production
ENV WEB_DIR=/app/web
ENV MIGRATIONS_DIR=/app/migrations
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:${PORT:-8080}/health || exit 1

CMD ["/app/duelworld-api"]
