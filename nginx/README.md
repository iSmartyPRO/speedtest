# nginx Configuration

> Reverse-proxy setup for SpeedTest Web.

<p align="center">
  <a href="../docs/README.md">← Documentation</a> ·
  <a href="../docs/deployment.md">Deployment</a> ·
  <a href="../docs/architecture.md">Architecture</a> ·
  <a href="../docs/api.md">API</a>
</p>

---

## Overview

The project runs as a **single container** `speedtest` on port **8080** (API + SPA + Redis inside).

```mermaid
flowchart LR
    Client[Client] --> Nginx[nginx :443]
    Nginx --> App[speedtest :8080]
```

---

## Installation

```bash
cp nginx/conf.d/speedtest.example.conf /path/to/nginx/conf.d/
# Edit server_name and SSL paths
nginx -t && nginx -s reload
```

Configuration examples:

| File | Purpose |
|------|---------|
| [`conf.d/speedtest.example.conf`](conf.d/speedtest.example.conf) | Generic example |
| [`conf.d/edge-gateway.example.conf`](conf.d/edge-gateway.example.conf) | External gateway in front of nginx |
| [`conf.d/speedtest.ismarty.pro.conf`](conf.d/speedtest.ismarty.pro.conf) | Production deployment example |

---

## Routing

| Path | Handler |
|------|---------|
| `/` | Vue SPA |
| `/admin` | Admin panel |
| `/api/` | Go REST API |
| `/health` | Health check |

The `speedtest` container must be reachable by nginx on a shared Docker network.

---

## Client IP

### Request Chain

```text
User (public IP)
  → Edge gateway (optional)
  → nginx
  → speedtest:8080
```

### nginx

`speedtest.example.conf` includes:

- `real_ip` — trust upstream proxies
- `proxy_set_header X-Real-IP` / `X-Forwarded-For`

### Backend

Middleware `clientip.go` reads:

- `X-Real-IP`
- `X-Forwarded-For`
- `CF-Connecting-IP`

More: [docs/architecture.md](../docs/architecture.md)

### Edge Gateway

If an external gateway sits in front of Docker nginx, it **must** forward the client IP:

```nginx
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

Example: [`conf.d/edge-gateway.example.conf`](conf.d/edge-gateway.example.conf)

---

## Verification

```bash
curl -s https://your-domain.example.com/api/v1/speedtest/client-info | jq .ip
```

If the proxy IP is returned instead of the client IP, headers are not being forwarded.

---

## See Also

- [docs/deployment.md → Nginx](../docs/deployment.md#nginx)
- [docs/configuration.md](../docs/configuration.md)
- [docs/api.md → client-info](../docs/api.md#get-speedtestclient-info)

<p align="center"><a href="../docs/README.md">← Documentation</a></p>
