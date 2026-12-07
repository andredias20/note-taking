# syntax=docker/dockerfile:1.7

# Stage 1: Build Vite Plus + React + Tailwind frontend assets
FROM node:22-alpine AS assets
WORKDIR /app

COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund

COPY tsconfig.json vite.config.ts ./
COPY resources ./resources
COPY public ./public

RUN npm run build

# Stage 2: Build static Laravel Go binary
FROM golang:alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY main.go ./
COPY bootstrap ./bootstrap
COPY commands ./commands
COPY database ./database
COPY events ./events
COPY handlers ./handlers
COPY jobs ./jobs
COPY listeners ./listeners
COPY models ./models
COPY resources ./resources
COPY routes ./routes
COPY services ./services

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/notecraft .

# Stage 3: Minimal production runtime
FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/notecraft /app/notecraft
COPY --from=assets /app/public /app/public
COPY docker/entrypoint.sh /usr/local/bin/entrypoint.sh

RUN chmod +x /usr/local/bin/entrypoint.sh \
    && mkdir -p /app/storage/app/private /app/storage/logs \
    && chown -R app:app /app

USER app

ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    APP_ENV=production \
    APP_DEBUG=false \
    RUN_MIGRATIONS=true

EXPOSE 8000

HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=5 \
    CMD wget -qO- http://127.0.0.1:8000/up >/dev/null || exit 1

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
