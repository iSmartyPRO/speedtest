# Technical Specification

> Functional requirements, technology stack, and development principles for SpeedTest Web.

<p align="center">
  <a href="README.md">← Documentation</a> ·
  <a href="architecture.md">Architecture</a> ·
  <a href="api.md">API</a> ·
  <a href="deployment.md">Deployment</a>
</p>

---

## Contents

1. [Project Goals](#1-project-goals)
2. [Technology Stack](#2-technology-stack)
3. [Architecture](#3-architecture)
4. [Project Structure](#4-project-structure)
5. [Features](#5-features)
6. [Role Model](#6-role-model)
7. [REST API](#7-rest-api)
8. [Security](#8-security)
9. [Performance](#9-performance)
10. [Development Principles](#10-development-principles)
11. [Roadmap](#11-roadmap)

---

## 1. Project Goals

Build a platform for measuring network connection performance — for corporate networks and public Internet access.

### Key Capabilities

- Measure **Download**, **Upload**, **Ping**, **Jitter**, **Packet Loss**
- Store test history
- Centralized user management
- Admin panel with RBAC
- REST API for integrations
- Docker Compose deployment

---

## 2. Technology Stack

| Layer | Technology | Rationale |
|-------|------------|-----------|
| Backend | **Go 1.22 + Fiber** | High performance, low memory, single binary |
| Frontend | **Vue 3 + Vite + TypeScript** | Component SPA, fast builds, type safety |
| Database | **PostgreSQL** | ACID, reliability, JSON, indexing |
| Cache | **Redis** | Sessions, OTP, rate limit, refresh tokens |
| Proxy | **nginx** (external) | TLS termination, real IP, gzip |
| Container | **Docker Compose** | Portability, consistent environments |

More: [Architecture](architecture.md)

### iperf3

Included in the Docker image for potential extension. **The current speed test uses HTTP**, not iperf3. See [Architecture → Speed test](architecture.md#speed-test-http-not-iperf3)

---

## 3. Architecture

```mermaid
flowchart TB
    User([User]) --> Nginx[nginx]
    Nginx --> App[speedtest :8080]
    subgraph Container
        App --> API[Go API]
        App --> SPA[Vue SPA]
        API --> Redis[(Redis)]
    end
    API --> PG[(PostgreSQL)]
```

Details: [architecture.md](architecture.md)

---

## 4. Project Structure

```
speedtest/
├── src/
│   ├── backend/          # Go API
│   └── frontend/         # Vue SPA
├── docker/               # Entrypoint
├── nginx/                # Reverse-proxy examples
├── docs/                 # Documentation
├── scripts/              # Utility scripts
├── compose.yaml          # Production
├── compose.dev.yaml      # Development
├── Dockerfile
├── .env.example
└── README.md
```

---

## 5. Features

### 5.1 Public Area

Available without authentication.

| Test | Metric |
|------|--------|
| Download | Mbps |
| Upload | Mbps |
| Ping | ms |
| Jitter | ms |
| Packet Loss | % |

**Additional client information:**

- IP / IPv6
- Browser, OS (icons)
- GeoIP (country)
- ISP, ASN

API: [API → SpeedTest](api.md#speedtest)

### 5.2 Authenticated User

- Test history
- CSV export
- Share results via link
- Profile and password change

Sign-in methods: password, email OTP / magic link, WhatsApp OTP.

### 5.3 Admin Panel

URL: `/admin`

| Section | Functions |
|---------|-----------|
| Dashboard | Metrics, statistics |
| Users | User CRUD, roles |
| History | All test history, export |
| Networks | GeoIP/ASN rules, icons |
| Settings | Integrations, languages, auth |
| Logs | Audit log, export |

API: [API → Admin](api.md#admin)

### 5.4 Integrations

| Integration | Purpose |
|-------------|---------|
| SMTP | Email OTP, magic links |
| WhatsApp Gateway | Phone OTP |
| Telegram | Admin notifications |

WhatsApp: [whatsapp-gateway.md](whatsapp-gateway.md) · Config: [configuration.md](configuration.md#integrations)

### 5.5 Internationalization

UI languages: **Russian**, **English**, **Turkish**, **Kyrgyz**.

Configured via Admin → Settings → Locales.

---

## 6. Role Model

| Role | Permissions |
|------|-------------|
| **Administrator** | Full access, settings, integrations |
| **Operator** | User management, statistics |
| **Viewer** | Read-only admin access |
| **User** | Test history, profile |

Implementation: RBAC middleware in backend. See [Architecture → RBAC](architecture.md#role-model-rbac)

---

## 7. REST API

Prefix: `/api/v1/`

| Section | Description |
|---------|-------------|
| Authentication | Register, sign in, OTP, refresh |
| SpeedTest | Public tests, save results |
| History | User history |
| Users | Profile |
| Settings | System settings |
| Admin | Dashboard, users, logs |
| Networks | GeoIP/ASN management |
| Share | Public result links |

Full reference: [api.md](api.md)

---

## 8. Security

| Requirement | Status |
|-------------|--------|
| HTTPS (via nginx) | ✓ |
| JWT + Refresh Token | ✓ |
| RBAC | ✓ |
| Rate Limiting | ✓ |
| Security Headers | ✓ |
| Audit Log | ✓ |
| CORS | ✓ |
| SQL Injection Protection | ✓ (parameterized queries) |

Policy: [SECURITY.md](../SECURITY.md)

---

## 9. Performance

Target metrics:

| Metric | Target |
|--------|--------|
| Concurrent users | ≥ 500 |
| Parallel tests | ≥ 100 |
| Horizontal scaling | Possible* |

\* Requires external Redis and load balancer setup. See [Architecture → Scaling](architecture.md#scaling)

---

## 10. Development Principles

- **Clean Architecture** — handler / service / repository separation
- **SOLID**, **DRY**, **KISS**
- Configuration via `.env` and admin settings only
- All source code in `src/`
- Docker-first deployment
- Modular backend structure

Developer guide: [CONTRIBUTING.md](../CONTRIBUTING.md)

---

## 11. Roadmap

The architecture supports extension without major rework:

| Direction | Description |
|-----------|-------------|
| Multi-server | Speed test server cluster |
| Geo-routing | Auto-select nearest server |
| SSO | LDAP, OAuth2, OpenID Connect |
| 2FA | TOTP, hardware keys |
| Monitoring | Prometheus, Grafana |
| Mobile | PWA, native apps |
| Multi-tenant | Organization isolation |

---

## See Also

- [Architecture](architecture.md)
- [API Reference](api.md)
- [Deployment](deployment.md)
- [Configuration](configuration.md)
- [Documentation](README.md)

<p align="center"><a href="README.md">← Documentation</a></p>
