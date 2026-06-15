# Architecture

> Components, data flows, and design principles of SpeedTest Web.

<p align="center">
  <a href="README.md">← Documentation</a> ·
  <a href="technical-specification.md">Specification</a> ·
  <a href="api.md">API</a> ·
  <a href="deployment.md">Deployment</a> ·
  <a href="configuration.md">Configuration</a>
</p>

---

## Overview

SpeedTest Web is a **monolithic container** with a Go backend, embedded Redis, and Vue SPA static files. PostgreSQL and nginx are external dependencies.

```mermaid
flowchart TB
    subgraph Internet
        Client[Browser / API Client]
    end

    subgraph Proxy["Reverse Proxy (optional)"]
        Nginx[nginx TLS]
    end

    subgraph Container["speedtest container :8080"]
        direction TB
        Fiber[Go Fiber API]
        Static[Vue SPA /app/web]
        Redis[(Redis 127.0.0.1)]
        Iperf[iperf3 127.0.0.1]
        GeoIP[GeoLite2 DB]
        Fiber --> Redis
        Fiber --> GeoIP
    end

    subgraph External
        PG[(PostgreSQL)]
    end

    Client --> Nginx
    Nginx --> Fiber
    Nginx --> Static
    Client -.->|dev mode| Fiber
    Fiber --> PG
```

| Layer | Technology | Purpose |
|-------|------------|---------|
| Frontend | Vue 3, Vite, TypeScript, Pinia | SPA, speed test UI, admin panel |
| Backend | Go 1.22, Fiber v2 | REST API, auth, business logic |
| Database | PostgreSQL (pgx) | Users, history, settings |
| Cache | Redis (embedded) | Sessions, OTP, rate limit, refresh tokens |
| GeoIP | MaxMind GeoLite2-Country | Country by IP |
| Proxy | nginx (external) | TLS, real IP, gzip |

More on the stack: [Technical Specification → Technology Stack](technical-specification.md#2-technology-stack)

---

## `speedtest` Container

A single Docker image includes:

| Component | Path / Port | Description |
|-----------|-------------|-------------|
| Go server | `:8080` | API + SPA serving |
| Vue build | `/app/web` | Compiled frontend |
| Redis | `127.0.0.1:6379` | Started by entrypoint script |
| iperf3 | `127.0.0.1:5201` | Started by entrypoint script |
| GeoIP DB | `/app/data/geoip/` | Downloaded at image build time |
| Icons | `/data/icons` | Volume for custom network icons |

Entrypoint: [`docker/entrypoint.sh`](../docker/entrypoint.sh)

### Speed test: HTTP, not iperf3

Speed measurement uses **HTTP endpoints**:

- `GET /api/v1/speedtest/ping` — latency
- `GET /api/v1/speedtest/download?size=N` — download
- `POST /api/v1/speedtest/upload` — upload

Jitter and packet loss are calculated on the client. iperf3 is included in the image for future extension, but **the current UI does not use it**.

See [API → SpeedTest](api.md#speedtest)

---

## Request Routing

```mermaid
flowchart LR
    REQ[HTTP Request] --> MW[Middleware]
    MW --> API["/api/v1/*"]
    MW --> Health["/health"]
    MW --> SPA["/* → Vue SPA"]

    API --> Auth[Auth]
    API --> Speed[SpeedTest]
    API --> Admin[Admin]
    API --> Share[Share]
```

| Path | Handler |
|------|---------|
| `/api/v1/*` | Go handlers |
| `/health` | Health check |
| `/`, `/admin`, `/history`… | Vue SPA (history API fallback) |

nginx configuration: [nginx/README.md](../nginx/README.md)

---

## Backend

Structure of `src/backend/internal/`:

```
internal/
├── config/       # .env / env var loading
├── database/     # PostgreSQL migrations
├── domain/       # Models, RBAC roles
├── handler/      # HTTP handlers, routes
├── middleware/   # Auth, rate limit, client IP, CORS
├── repository/   # PostgreSQL + Redis
├── service/      # Business logic
└── static/       # SPA serving
```

### Middleware Pipeline

1. **Security headers** — XSS, frame options, etc.
2. **Rate limiting** — Redis-based ([configuration.md](configuration.md#rate-limiting))
3. **CORS** — via `ALLOWED_ORIGINS`
4. **Client IP** — `X-Real-IP`, `X-Forwarded-For`, `CF-Connecting-IP`
5. **JWT auth** — for protected routes

### Authentication

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API
    participant R as Redis
    participant P as PostgreSQL

    C->>A: POST /auth/login
    A->>P: Verify credentials
    A->>R: Store refresh token
    A-->>C: access_token + refresh_token

    C->>A: API call + Bearer token
    A->>A: Validate JWT

    C->>A: POST /auth/refresh
    A->>R: Verify refresh token
    A-->>C: New access_token
```

Sign-in methods: password, email OTP / magic link, WhatsApp OTP.  
See [API → Authentication](api.md#authentication) · [WhatsApp Gateway](whatsapp-gateway.md)

---

## Frontend

`src/frontend/` — Vue 3 SPA:

| Directory | Contents |
|-----------|----------|
| `src/views/` | Pages (Home, History, Admin…) |
| `src/components/` | SpeedTest, gauges, tables |
| `src/stores/` | Pinia (auth, theme, locale) |
| `src/i18n/locales/` | ru, en, tr, ky |
| `src/api/` | HTTP client to backend |

Admin panel: `/admin` — dashboard, users, settings, networks, logs.

---

## Role Model (RBAC)

| Role | Access |
|------|--------|
| Administrator | Full access, settings, integrations |
| Operator | User management |
| Viewer | Read-only admin access |
| User | History, profile |

Details: [Technical Specification → Role Model](technical-specification.md#6-role-model)

---

## Security

| Mechanism | Implementation |
|-----------|----------------|
| Transport | TLS via nginx |
| Auth | JWT + refresh tokens in Redis |
| Authorization | RBAC middleware |
| Brute force | Rate limiting |
| Audit | Action log in PostgreSQL |
| Secrets | `.env` / admin settings only |

Policy: [SECURITY.md](../SECURITY.md)

---

## Scaling

Current architecture is **one container per instance**. Horizontal scaling is possible with:

- shared PostgreSQL;
- shared Redis (externalized from container);
- sticky sessions or stateless JWT-only;
- load balancer in front of multiple `speedtest` instances.

Target metrics: [Specification → Performance](technical-specification.md#9-performance)

---

## See Also

- [API Reference](api.md) — all endpoints
- [Deployment](deployment.md) — dev and production
- [Configuration](configuration.md) — environment variables
- [Technical Specification](technical-specification.md) — requirements and roadmap
- [Documentation](README.md) — table of contents

<p align="center"><a href="README.md">← Documentation</a></p>
