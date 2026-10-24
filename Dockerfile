# ── Stage 1: Build the Go portal ──────────────────────────────────
FROM golang:1.23-alpine AS builder

WORKDIR /build

# Cache deps first
COPY fyp/go.mod fyp/go.sum ./
RUN go mod download

# Copy source
COPY fyp/ ./

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o portal .

# ── Stage 2: nginx (static sites) + portal (reverse-proxied) ──────
FROM nginx:1.27-alpine

# CA certs for HTTPS outbound (fonts, CDN) from Go/stock workloads
RUN apk add --no-cache ca-certificates

# Go portal binary + assets
WORKDIR /app
COPY --from=builder /build/portal ./portal
COPY fyp/templates/ ./templates/
COPY fyp/static/    ./static/

# Static sites served by nginx
COPY index.html     /srv/portal/
COPY projects.json  /srv/portal/
COPY building.json  /srv/portal/
COPY profile/       /srv/profile/

# nginx vhost + entrypoint
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY start.sh   /start.sh
RUN chmod +x /start.sh

# Data volume for SQLite
VOLUME ["/data"]

ENV DB_PATH=/data/portal.db
ENV PORT=8080

EXPOSE 80
CMD ["/start.sh"]
