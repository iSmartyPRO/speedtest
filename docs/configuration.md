# Configuration

> Environment variables and settings for SpeedTest Web.

<p align="center">
  <a href="README.md">← Documentation</a> ·
  <a href="deployment.md">Deployment</a> ·
  <a href="architecture.md">Architecture</a> ·
  <a href="whatsapp-gateway.md">WhatsApp</a>
</p>

---

## Quick Start

```bash
cp .env.example .env
```

Template: [`.env.example`](../.env.example)

> Never commit `.env` with real secrets. See [SECURITY.md](../SECURITY.md)

---

## Contents

- [Database](#database)
- [Server](#server)
- [JWT](#jwt)
- [Administrator](#administrator)
- [Rate Limiting](#rate-limiting)
- [Integrations](#integrations)
- [GeoIP and Icons](#geoip-and-icons)
- [Production Recommendations](#production-recommendations)

---

## Database

Used in `compose.yaml` / `compose.dev.yaml` to build `DATABASE_URL`.

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_HOST` | `postgres` | PostgreSQL hostname |
| `DATABASE_PORT` | `5432` | PostgreSQL port |
| `POSTGRES_USER` | `speedtest` | Database user |
| `POSTGRES_PASSWORD` | `change-me` | Database password |
| `POSTGRES_DB` | `speedtest` | Database name |

Inside the container:

```
DATABASE_URL=postgres://USER:PASS@HOST:PORT/DB?sslmode=disable
```

See [Deployment → Database](deployment.md#database)

---

## Server

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | Port inside container |
| `ALLOWED_ORIGINS` | `http://localhost:8080` | CORS — public app URL |

**Production example:**

```env
ALLOWED_ORIGINS=https://speedtest.example.com
```

---

## JWT

| Variable | Default | Description |
|----------|---------|-------------|
| `JWT_SECRET` | `change-me-in-production` | Token signing secret |
| `JWT_ACCESS_TTL` | `15m` | Access token lifetime |
| `JWT_REFRESH_TTL` | `168h` | Refresh token lifetime (7 days) |

Generate a secret:

```bash
openssl rand -base64 32
```

---

## Administrator

Created automatically on **first startup** if no admin exists yet.

| Variable | Default | Description |
|----------|---------|-------------|
| `ADMIN_EMAIL` | `admin@speedtest.local` | Administrator email |
| `ADMIN_PASSWORD` | `admin123` | Administrator password |

> Development only. Use strong values in production.

---

## Rate Limiting

| Variable | Default | Description |
|----------|---------|-------------|
| `RATE_LIMIT_MAX` | `100` | Max requests per window |
| `RATE_LIMIT_WINDOW` | `1m` | Window duration |

When exceeded: HTTP `429 Too Many Requests`.

---

## Integrations

### WhatsApp Gateway

| Variable | Default | Description |
|----------|---------|-------------|
| `WHATSAPP_GW_URL` | *(empty)* | Gateway API URL |
| `WHATSAPP_GW_API_KEY` | *(empty)* | API key |

Leave `WHATSAPP_GW_URL` empty to disable WhatsApp OTP.

Also configurable via Admin → Settings → Integrations.

More: [WhatsApp Gateway](whatsapp-gateway.md)

### SMTP, Telegram

Configured **only via admin panel** (Settings → Integrations), not via `.env`.

---

## GeoIP and Icons

| Variable | Default | Description |
|----------|---------|-------------|
| `GEOIP_DB_PATH` | `/app/data/geoip/GeoLite2-Country.mmdb` | GeoLite2 database path |
| `ICONS_DIR` | `/data/icons` | Volume for custom network icons |

GeoIP DB is downloaded when building the Docker image.  
MaxMind license: [GeoLite2 terms](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data)

---

## Internal Variables (Docker)

Set in `compose.yaml`, usually no changes needed:

| Variable | Value | Description |
|----------|-------|-------------|
| `STATIC_DIR` | `/app/web` | Vue build path |
| `REDIS_URL` | `redis://127.0.0.1:6379/0` | Embedded Redis |
| `IPERF_HOST` | `127.0.0.1` | iperf3 host |
| `IPERF_PORT` | `5201` | iperf3 port |

---

## Production Recommendations

| Parameter | Recommendation |
|-----------|----------------|
| `JWT_SECRET` | `openssl rand -base64 32` |
| `POSTGRES_PASSWORD` | ≥ 20 random characters |
| `ADMIN_PASSWORD` | Unique, not default |
| `ALLOWED_ORIGINS` | Exact HTTPS URL, no trailing slash |
| Secrets | Store in secrets manager, not in git |

Checklist: [SECURITY.md](../SECURITY.md) · [Deployment → Production](deployment.md#production)

---

## Compose Files

| File | Purpose |
|------|---------|
| [`compose.dev.yaml`](../compose.dev.yaml) | Dev: PostgreSQL + app, port `8080` exposed |
| [`compose.yaml`](../compose.yaml) | Prod: external PostgreSQL, `docker-lan` network |

---

## See Also

- [Deployment](deployment.md) — how to apply configuration
- [API → Settings](api.md#settings) — settings via API
- [Architecture](architecture.md) — how components use config
- [Documentation](README.md) — table of contents

<p align="center"><a href="README.md">← Documentation</a></p>
