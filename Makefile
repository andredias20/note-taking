.PHONY: build up down logs migrate test types clean

build:
	docker compose build

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

migrate:
	docker compose exec app /app/notecraft migrate --force

test:
	docker run --rm -v "$(PWD):/app" -v notecraft-gomod:/go/pkg/mod -v notecraft-gobuild:/root/.cache/go-build -w /app golang:alpine go test -v ./handlers/mcp/...

types:
	npm run types:check

clean:
	docker compose down -v --remove-orphans
