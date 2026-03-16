.PHONY: run run-auth run-api build tidy lint test docker-build docker-build-bot docker-build-auth docker-build-api

# ── Run locally ──────────────────────────────────────────────────────────────
run:
	go run ./cmd/bot

run-auth:
	go run ./cmd/auth

run-api:
	go run ./cmd/api

# ── Build binaries ───────────────────────────────────────────────────────────
build:
	go build -o bin/bot ./cmd/bot
	go build -o bin/auth ./cmd/auth
	go build -o bin/api ./cmd/api

# ── Go tools ─────────────────────────────────────────────────────────────────
tidy:
	go mod tidy

lint:
	golangci-lint run ./...

test:
	go test -race -cover ./...

# ── Docker ───────────────────────────────────────────────────────────────────
docker-build: docker-build-bot docker-build-auth docker-build-api

docker-build-bot:
	docker build --target bot -t discipline-bot:latest .

docker-build-auth:
	docker build --target auth -t discipline-auth:latest .

docker-build-api:
	docker build --target api -t discipline-api:latest .
