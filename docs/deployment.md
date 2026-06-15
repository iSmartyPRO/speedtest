# Deployment

> Step-by-step guides for development and production environments.

<p align="center">
  <a href="README.md">← Documentation</a> ·
  <a href="configuration.md">Configuration</a> ·
  <a href="architecture.md">Architecture</a> ·
  <a href="../nginx/README.md">nginx</a>
</p>

---

## Contents

- [Requirements](#requirements)
- [Development](#development)
- [Production](#production)
- [Nginx](#nginx)
- [Database](#database)
- [Verification](#verification)
- [Backup](#backup)
- [Updates](#updates)
- [Monitoring](#monitoring)
- [Troubleshooting](#troubleshooting)

---

## Requirements

| Component | Version | Required |
|-----------|---------|----------|
| Docker | 24+ | ✓ |
| Docker Compose | v2 | ✓ |
| PostgreSQL | 14+ | ✓ |
| nginx | any | Production (TLS) |
| Go | 1.22+ | Local backend dev |
| Node.js | 20+ | Local frontend dev |

---

## Development

Self-contained stack: PostgreSQL + app in one Docker network.  
**Does not require** external `docker-lan` network.

### Step 1 — Clone and configure

```bash
git clone <repository-url> speedtest
cd speedtest
cp .env.example .env
```

Optionally edit `.env`. Defaults are sufficient for dev.  
See [Configuration](configuration.md)

### Step 2 — Start

```bash
docker compose -f compose.dev.yaml up -d
```

### Step 3 — Verify

```bash
docker compose -f compose.dev.yaml ps
curl http://localhost:8080/health
```

Open **http://localhost:8080**

| | |
|---|---|
| Admin | `admin@speedtest.local` / `admin123` |
| Admin panel | http://localhost:8080/admin |

> **Important:** change the password before any public access. [SECURITY.md](../SECURITY.md)

### Local development without Docker

See [CONTRIBUTING.md](../CONTRIBUTING.md)

---

## Production

Production uses `compose.yaml` with **external PostgreSQL** on the `docker-lan` Docker network.

```mermaid
flowchart LR
    Internet --> Nginx[nginx TLS]
    Nginx --> App[speedtest:8080]
    App --> PG[(postgres)]
    App --- Redis[(Redis embedded)]
```

### Step 1 — Prepare network

```bash
docker network create docker-lan  # if not already created
```

PostgreSQL must be on `docker-lan` with hostname `postgres` (or change `DATABASE_HOST` in `.env`).

### Step 2 — Database

```sql
CREATE USER speedtest WITH PASSWORD 'strong-password-here';
CREATE DATABASE speedtest OWNER speedtest;
```

More: [Database](#database)

### Step 3 — Configuration

```bash
cp .env.example .env
```

Required changes:

| Variable | Action |
|----------|--------|
| `POSTGRES_PASSWORD` | Strong password |
| `JWT_SECRET` | Random string ≥ 32 bytes |
| `ADMIN_PASSWORD` | Strong password |
| `ALLOWED_ORIGINS` | `https://your-domain.example.com` |

Full list: [configuration.md](configuration.md)

### Step 4 — Start application

```bash
docker compose up -d --build
```

The container listens on port `8080` **inside** `docker-lan` only (not published to host).

### Step 5 — Nginx

```bash
cp nginx/conf.d/speedtest.example.conf /path/to/nginx/conf.d/
# Edit server_name and SSL paths
nginx -t && nginx -s reload
```

More: [Nginx](#nginx) · [nginx/README.md](../nginx/README.md)

---

## Nginx

Example config: [`nginx/conf.d/speedtest.example.conf`](../nginx/conf.d/speedtest.example.conf)

| Path | Purpose |
|------|---------|
| `/` | Vue SPA |
| `/admin` | Admin panel |
| `/api/` | REST API |
| `/health` | Health check |

The `speedtest` container must be reachable by nginx as `speedtest` on a shared Docker network.

For real client IP, set headers:

```nginx
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

Verify:

```bash
curl -s https://your-domain.example.com/api/v1/speedtest/client-info | jq .ip
```

---

## Database

### Development (`compose.dev.yaml`)

PostgreSQL is created automatically. Data is stored in `data/postgres/pgdata/` (in `.gitignore`).

### Production (external PostgreSQL)

Connection parameters in `.env`:

```env
DATABASE_HOST=postgres
DATABASE_PORT=5432
POSTGRES_USER=speedtest
POSTGRES_PASSWORD=change-me
POSTGRES_DB=speedtest
```

Migrations run automatically on backend startup.

---

## Verification

```bash
# Container status
docker compose ps

# Health
curl https://your-domain.example.com/health

# API
curl https://your-domain.example.com/api/v1/speedtest/client-info

# Logs
docker compose logs -f speedtest
```

---

## Backup

### PostgreSQL

```bash
pg_dump -U speedtest -h postgres speedtest > backup_$(date +%Y%m%d).sql
```

### Redis

```bash
docker compose exec speedtest redis-cli BGSAVE
# Data in volume ./data/redis
```

### Restore

```bash
psql -U speedtest -h postgres speedtest < backup_20260101.sql
```

---

## Updates

```bash
git pull
docker compose up -d --build
# Reload nginx if needed
nginx -s reload
```

---

## Monitoring

| Endpoint | Description |
|----------|-------------|
| `GET /health` | `{"status":"ok"}` |
| `docker compose logs speedtest` | Application logs |
| nginx access/error logs | HTTP traffic |

---

## Troubleshooting

| Issue | Solution |
|-------|----------|
| `network docker-lan not found` | `docker network create docker-lan` or use `compose.dev.yaml` |
| CORS errors | Check `ALLOWED_ORIGINS` in `.env` |
| All users share one IP | Configure `X-Forwarded-For` in nginx |
| DB connection refused | Ensure PostgreSQL is on `docker-lan` |
| 401 on API | Check JWT / token expiry |

---

## See Also

- [Configuration](configuration.md) — all environment variables
- [Architecture](architecture.md) — system components
- [API](api.md) — endpoints
- [SECURITY.md](../SECURITY.md) — security
- [Documentation](README.md) — table of contents

<p align="center"><a href="README.md">← Documentation</a></p>
