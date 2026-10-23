# ── Stage 1: Build ──────────────────────────────────────────────
FROM golang:1.23-alpine AS builder

WORKDIR /build

# Cache deps first
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o portal .

# ── Stage 2: Runtime ─────────────────────────────────────────────
FROM alpine:3.20

WORKDIR /app

# CA certs for HTTPS outbound (fonts, CDN)
RUN apk add --no-cache ca-certificates

COPY --from=builder /build/portal .
COPY templates/ templates/
COPY static/    static/

# Data volume for SQLite
VOLUME ["/data"]

ENV DB_PATH=/data/portal.db
ENV PORT=8080

EXPOSE 8080
CMD ["./portal"]
