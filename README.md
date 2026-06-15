<p align="center">
  <img src="src/frontend/public/logo.svg" alt="SpeedTest Web" width="96" height="96">
</p>

<h1 align="center">SpeedTest Web</h1>

<p align="center">
  <strong>Corporate network diagnostics platform</strong><br>
  Measure connection quality, manage users, and monitor infrastructure — all in one container.
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white" alt="Go 1.22"></a>
  <a href="src/frontend/package.json"><img src="https://img.shields.io/badge/Vue-3.5-4FC08D?logo=vuedotjs&logoColor=white" alt="Vue 3"></a>
  <a href="Dockerfile"><img src="https://img.shields.io/badge/Docker-ready-2496ED?logo=docker&logoColor=white" alt="Docker"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick Start</a> ·
  <a href="docs/README.md">Documentation</a> ·
  <a href="docs/api.md">API</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

---

## Overview

**SpeedTest Web** is a self-hosted platform for measuring network performance. It combines a public speed test, user accounts with test history, an admin panel with RBAC, and a REST API — packaged as a single Docker image.

```mermaid
flowchart LR
    User([User / Browser]) --> Nginx[nginx TLS]
    Nginx --> App[speedtest :8080]
    App --> PG[(PostgreSQL)]
    App --> Redis[(Redis)]
    App --> GeoIP[GeoLite2]
```

| Capability | Description |
|------------|-------------|
| **Speed test** | Download, Upload, Ping, Jitter, Packet Loss via HTTP |
| **Public access** | Run tests without signing in |
| **Authentication** | Password, email OTP / magic link, WhatsApp OTP |
| **User area** | History, CSV export, shareable result links |
| **Admin panel** | Dashboard, users, settings, networks, audit logs |
| **API** | Full REST API at `/api/v1/` |
| **i18n** | Russian, English, Turkish, Kyrgyz |

---

## Quick Start

### Development (recommended for first run)

Self-contained stack with bundled PostgreSQL — no external network required:

```bash
git clone <repository-url> speedtest && cd speedtest
cp .env.example .env
docker compose -f compose.dev.yaml up -d
```

Open **http://localhost:8080**

| | |
|---|---|
| Admin email | `admin@speedtest.local` |
| Admin password | `admin123` |

> Change default credentials before any production deployment. See [SECURITY.md](SECURITY.md).

### Production

```bash
cp .env.example .env
# Edit .env — passwords, JWT_SECRET, ALLOWED_ORIGINS
docker compose up -d
cp nginx/conf.d/speedtest.example.conf /path/to/nginx/conf.d/
```

Full guide: [docs/deployment.md](docs/deployment.md)

---

## Documentation

| Guide | Description |
|-------|-------------|
| [docs/README.md](docs/README.md) | **Documentation hub** — start here |
| [docs/architecture.md](docs/architecture.md) | System design, components, data flow |
| [docs/api.md](docs/api.md) | REST API reference |
| [docs/deployment.md](docs/deployment.md) | Development & production deployment |
| [docs/configuration.md](docs/configuration.md) | Environment variables |
| [docs/technical-specification.md](docs/technical-specification.md) | Feature specification |
| [docs/whatsapp-gateway.md](docs/whatsapp-gateway.md) | WhatsApp OTP integration |
| [nginx/README.md](nginx/README.md) | Reverse-proxy setup |
| [SECURITY.md](SECURITY.md) | Security policy |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Contribution guide |

---

## Project Structure

```
speedtest/
├── src/
│   ├── backend/          # Go + Fiber API
│   └── frontend/         # Vue 3 + Vite + TypeScript
├── docker/               # Container entrypoint
├── nginx/                # Reverse-proxy examples
├── docs/                 # Documentation
├── compose.yaml          # Production (external PostgreSQL)
├── compose.dev.yaml      # Development (bundled PostgreSQL)
└── Dockerfile
```

---

## Roles

| Role | Permissions |
|------|-------------|
| **Administrator** | Full access, settings, integrations |
| **Operator** | User management, statistics |
| **Viewer** | Read-only admin access |
| **User** | Test history, profile |

Details: [docs/technical-specification.md#6-role-model](docs/technical-specification.md#6-role-model)

---

## Local Development

**Backend** (Go 1.22+):

```bash
cd src/backend && go run ./cmd/server
```

**Frontend** (Node.js 20+):

```bash
cd src/frontend && npm install && npm run dev
```

Vite dev server proxies `/api` to the backend. See [CONTRIBUTING.md](CONTRIBUTING.md).

---

## Health Check

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

---

## License

[MIT](LICENSE) © SpeedTest Web
