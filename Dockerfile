# ── Stage 1: Build ──────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Download dependencies first (layer-cached unless go.mod/go.sum change).
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build the binary.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/ntd ./cmd/server

# ── Stage 2: Runtime ─────────────────────────────────────────────────────────
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy the statically-linked binary.
COPY --from=builder /app/ntd .

# Static files are embedded via //go:embed in assets/assets.go — no separate copy needed.

EXPOSE 8080

CMD ["./ntd"]
