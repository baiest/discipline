# ── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Cache module downloads separately from source.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 is safe here — modernc.org/sqlite is pure Go.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /bot ./cmd/bot

# ── Runtime stage ─────────────────────────────────────────────────────────────
FROM alpine:3.19

# ca-certificates  → HTTPS to Telegram API
# tzdata           → time.LoadLocation support for TIMEZONE env var
RUN apk add --no-cache ca-certificates tzdata

# Create a dedicated non-root user and group.
RUN addgroup -S botgroup && adduser -S botuser -G botgroup

WORKDIR /app

COPY --from=builder /bot /app/bot

# Entrypoint script que arregla permisos antes de arrancar
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
CMD ["/app/bot"]

RUN apk add --no-cache ca-certificates tzdata su-exec