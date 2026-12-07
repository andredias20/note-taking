#!/bin/sh
set -eu

if [ -z "${APP_KEY:-}" ]; then
    echo "[entrypoint] WARNING: APP_KEY is not set; generating ephemeral key for this container."
    APP_KEY="$(/app/notecraft key:generate --show)"
    export APP_KEY
fi

if [ "${RUN_MIGRATIONS:-true}" = "true" ]; then
    echo "[entrypoint] Running database migrations..."
    attempt=1
    until /app/notecraft migrate --force; do
        if [ "$attempt" -ge 10 ]; then
            echo "[entrypoint] Migrations failed after $attempt attempts."
            exit 1
        fi
        attempt=$((attempt + 1))
        echo "[entrypoint] Database not ready yet, retrying ($attempt/10)..."
        sleep 2
    done
fi

echo "[entrypoint] Starting Notecraft (Laravel Go) on ${SERVER_HOST:-0.0.0.0}:${SERVER_PORT:-8000}..."
exec /app/notecraft
