# ── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Cache module downloads separately from source.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 is safe — modernc.org/sqlite is pure Go.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /bot ./cmd/bot

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /auth ./cmd/auth

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /api ./cmd/api

# ── Bot runtime ──────────────────────────────────────────────────────────────
FROM alpine:3.19 AS bot

RUN apk add --no-cache ca-certificates tzdata su-exec
RUN addgroup -S botgroup && adduser -S botuser -G botgroup

WORKDIR /app
COPY --from=builder /bot /app/bot
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
CMD ["/app/bot"]

# ── Auth Service runtime ────────────────────────────────────────────────────
FROM alpine:3.19 AS auth

RUN apk add --no-cache ca-certificates tzdata su-exec
RUN addgroup -S botgroup && adduser -S botuser -G botgroup

WORKDIR /app
COPY --from=builder /auth /app/auth
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

EXPOSE 8081
ENTRYPOINT ["/entrypoint.sh"]
CMD ["/app/auth"]

# ── Task API runtime ────────────────────────────────────────────────────────
FROM alpine:3.19 AS api

RUN apk add --no-cache ca-certificates tzdata su-exec
RUN addgroup -S botgroup && adduser -S botuser -G botgroup

WORKDIR /app
COPY --from=builder /api /app/api
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

EXPOSE 8080
ENTRYPOINT ["/entrypoint.sh"]
CMD ["/app/api"]
