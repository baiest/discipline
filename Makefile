.PHONY: run run-auth run-api build tidy lint test \
        docker-build docker-build-bot docker-build-auth docker-build-api \
        docker-up docker-down docker-up-prod docker-down-prod \
        docker-save docker-load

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

# ── Docker Compose ────────────────────────────────────────────────────────────
docker-up:
	docker-compose -f docker-compose.yml -f docker-compose.dev.yml up -d

docker-down:
	docker-compose down

docker-up-prod:
	docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

docker-down-prod:
	docker-compose -f docker-compose.yml -f docker-compose.prod.yml down

# ── Save / Load images (for transferring to VPS) ─────────────────────────────
docker-save:
	docker save discipline-bot:latest discipline-auth:latest discipline-api:latest \
		| gzip > discipline-images.tar.gz

docker-load:
	docker load < discipline-images.tar.gz
