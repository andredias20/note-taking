# 06 — Optimized Dockerfile & Compose Specification

## Multi-Stage `Dockerfile` (`syntax=docker/dockerfile:1.7`)
1. **Stage 1 (`assets`)**: `node:22-alpine`
   - Copies `package.json`, `package-lock.json`
   - `--mount=type=cache,target=/root/.npm npm ci`
   - Copies `resources/`, `public/`, `vite.config.ts`, `tsconfig.json`
   - Runs `npm run build` (Vite Plus -> `public/build/`)
2. **Stage 2 (`builder`)**: `golang:alpine` (Go 1.27)
   - Copies `go.mod`, `go.sum`
   - `--mount=type=cache,target=/go/pkg/mod go mod download`
   - Copies Go source (`main.go`, `bootstrap/`, `commands/`, `database/`, `events/`, `handlers/`, `jobs/`, `listeners/`, `models/`, `resources/`, `routes/`, `services/`)
   - `--mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/notecraft .`
3. **Stage 3 (`runtime`)**: `alpine:3.21`
   - Installs `ca-certificates`, `tzdata`, `wget`
   - Creates non-root user `app`
   - Copies `/out/notecraft`, `public/` (including `--from=assets /app/public/build`), and creates writable `storage/`
   - Entrypoint script (`docker/entrypoint.sh`): runs `./notecraft migrate --force` (when `RUN_MIGRATIONS=true`), then `exec ./notecraft`
   - Runs as `USER app`, exposes `8000`, `HEALTHCHECK` on `GET http://127.0.0.1:8000/up`

## `compose.yaml`
- `db`: `postgres:17-alpine`, named volume `pgdata`, `pg_isready` healthcheck.
- `app`: builds `.`, depends on `db` (`service_healthy`), port `${APP_PORT:-8000}:8000`, env vars (`APP_NAME=Notecraft`, `APP_ENV=production`, `APP_DEBUG=false`, `APP_KEY`, `APP_URL`, `SERVER_HOST=0.0.0.0`, `SERVER_PORT=8000`, `DATABASE_URL`, `SESSION_DRIVER=database`, `CACHE_STORE=database`, `RUN_MIGRATIONS=true`), healthcheck on `/up`.

## `Makefile`
- `up`, `down`, `build`, `logs`, `migrate`, `test`, `types`, `clean`.
