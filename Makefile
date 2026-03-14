.PHONY: run build tidy lint test docker-build

run:
	go run ./cmd/bot

build:
	go build -o bin/bot ./cmd/bot

tidy:
	go mod tidy

lint:
	golangci-lint run ./...

test:
	go test -race -cover ./...

docker-build:
	docker build -t discipline-bot .
