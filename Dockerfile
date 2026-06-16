# syntax=docker/dockerfile:1

FROM node:20-alpine AS frontend-builder

WORKDIR /app
COPY src/frontend/package.json src/frontend/package-lock.json* ./
RUN npm install --ignore-scripts
COPY src/frontend/ .
RUN npm run build

FROM golang:1.22-alpine AS backend-builder

WORKDIR /app
RUN apk add --no-cache git ca-certificates wget

COPY src/backend/go.mod src/backend/go.sum* ./
RUN go mod download 2>/dev/null || true

COPY src/backend/ .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata redis iperf3 wget

WORKDIR /app
COPY --from=backend-builder /server .
COPY --from=frontend-builder /app/dist ./web
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh \
    && mkdir -p /data/redis /data/icons /app/data/geoip \
    && wget -q -O /app/data/geoip/GeoLite2-Country.mmdb \
       "https://github.com/P3TERX/GeoLite.mmdb/raw/download/GeoLite2-Country.mmdb" \
    || echo "GeoIP database download skipped"

VOLUME /data/redis /data/icons

# Listening port is set at runtime via SERVER_PORT (see compose / .env).

ENTRYPOINT ["/entrypoint.sh"]
