# syntax=docker/dockerfile:1
FROM golang:1.23-alpine AS builder
WORKDIR /src

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/duelworld-api ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /out/duelworld-api /app/duelworld-api
COPY web/ /app/web/
COPY backend/migrations/ /app/migrations/

ENV SERVER_ENV=production
ENV WEB_DIR=/app/web
ENV MIGRATIONS_DIR=/app/migrations
EXPOSE 8080

CMD ["/app/duelworld-api"]
