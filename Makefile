VPS_HOST ?= 143.110.230.104
VPS_USER ?= root
VPS_DIR  ?= ~/discipline

.PHONY: run run-auth run-api build tidy lint test \
        docker-build docker-build-bot docker-build-auth docker-build-api \
        docker-up docker-down \
        docker-save docker-load \
        release deploy deploy-restart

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

# ── Docker Compose (development) ─────────────────────────────────────────────
docker-up:
	docker-compose -f docker-compose.yml -f docker-compose.dev.yml up -d

docker-down:
	docker-compose -f docker-compose.yml -f docker-compose.dev.yml down

# ── Image transfer ────────────────────────────────────────────────────────────
docker-save:
	docker save discipline-bot:latest discipline-auth:latest discipline-api:latest \
		| gzip > discipline-images.tar.gz

docker-load:
	docker load < discipline-images.tar.gz

# ── Deploy ────────────────────────────────────────────────────────────────────
# release: build images locally, upload to VPS and deploy (run from local machine)
release: docker-build docker-save
	scp discipline-images.tar.gz $(VPS_USER)@$(VPS_HOST):$(VPS_DIR)/
	ssh $(VPS_USER)@$(VPS_HOST) "cd $(VPS_DIR) && make deploy"

# deploy: load images and start production stack (run on VPS)
deploy: docker-load
	docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

# deploy-restart: restart production stack without rebuilding (run on VPS)
deploy-restart:
	docker-compose -f docker-compose.yml -f docker-compose.prod.yml restart
