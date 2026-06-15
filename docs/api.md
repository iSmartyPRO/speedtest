# REST API Reference

> Base URL: `/api/v1/` · Format: JSON · Auth: JWT Bearer token

<p align="center">
  <a href="README.md">← Documentation</a> ·
  <a href="architecture.md">Architecture</a> ·
  <a href="configuration.md">Configuration</a> ·
  <a href="whatsapp-gateway.md">WhatsApp</a>
</p>

---

## Contents

- [General](#general)
- [Authentication](#authentication)
- [SpeedTest](#speedtest)
- [Share](#share)
- [Locales](#locales)
- [History](#history)
- [Users](#users)
- [Statistics](#statistics)
- [Settings](#settings)
- [Admin](#admin)
- [Networks](#networks)
- [Icons](#icons)
- [Health](#health)

---

## General

### Authentication

Protected endpoints require:

```http
Authorization: Bearer <access_token>
```

Tokens are issued via `/auth/login`, `/auth/register`, or OTP methods.  
Refresh: `POST /auth/refresh` with `refresh_token` in the body.

### Response Codes

| Code | Meaning |
|------|---------|
| `200` | Success |
| `201` | Created |
| `400` | Bad request |
| `401` | Unauthorized |
| `403` | Forbidden |
| `404` | Not found |
| `429` | Rate limit exceeded |
| `500` | Server error |

### Roles

`Admin` — Administrator, Operator, or Viewer.  
`Operator+` — Administrator or Operator.  
`JWT` — any authenticated user.

See [Architecture → RBAC](architecture.md#role-model-rbac)

---

## Authentication

Prefix: `/api/v1/auth`

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `GET` | `/methods` | — | Available sign-in methods |
| `POST` | `/register` | — | Register (email + password) |
| `POST` | `/login` | — | Sign in with password |
| `POST` | `/email/request` | — | Request OTP / magic link via email |
| `POST` | `/email/verify` | — | Verify email OTP |
| `POST` | `/email/verify-link` | — | Sign in via magic link |
| `POST` | `/whatsapp/request` | — | Request WhatsApp OTP |
| `POST` | `/whatsapp/verify` | — | Verify WhatsApp OTP |
| `POST` | `/refresh` | — | Refresh access token |
| `POST` | `/logout` | JWT | Sign out (invalidate refresh token) |

### POST `/auth/login`

```json
{
  "email": "user@example.com",
  "password": "secret"
}
```

**Response:**

```json
{
  "access_token": "eyJ...",
  "refresh_token": "uuid...",
  "expires_in": 900
}
```

WhatsApp OTP: [WhatsApp Gateway](whatsapp-gateway.md)

---

## SpeedTest

Prefix: `/api/v1/speedtest` · **Public** (except share)

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `GET` | `/client-info` | — | IP, browser, OS, GeoIP, ASN |
| `GET` | `/ping` | — | Ping test |
| `GET` | `/download?size=N` | — | Download test (bytes) |
| `POST` | `/upload` | — | Upload test (raw body) |
| `POST` | `/results` | Optional | Save test result |
| `POST` | `/results/:id/share` | Optional | Create shareable result link |

### GET `/speedtest/client-info`

```json
{
  "ip": "203.0.113.1",
  "ipv6": null,
  "browser": "Chrome",
  "os": "Windows",
  "country": "US",
  "isp": "Example ISP",
  "asn": "AS12345"
}
```

> For correct client IP, configure nginx: [nginx/README.md](../nginx/README.md)

### POST `/speedtest/results`

```json
{
  "download_mbps": 95.2,
  "upload_mbps": 42.1,
  "ping_ms": 12.5,
  "jitter_ms": 1.2,
  "packet_loss": 0,
  "client_info": { }
}
```

---

## Share

Prefix: `/api/v1/share`

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `GET` | `/settings/ttl` | — | Link TTL (days) |
| `GET` | `/:token` | — | Public result view |
| `DELETE` | `/:token` | JWT | Revoke share link |

---

## Locales

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `GET` | `/locales` | — | Public UI language settings |

---

## History

Prefix: `/api/v1/history` · Auth: **JWT**

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/` | User test history |
| `GET` | `/export` | CSV export |

---

## Users

Prefix: `/api/v1/users` · Auth: **JWT**

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/me` | Profile |
| `PUT` | `/me` | Update profile |
| `PUT` | `/me/password` | Change password |

---

## Statistics

Prefix: `/api/v1/statistics` · Auth: **Admin**

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/` | Aggregated statistics |

---

## Settings

Prefix: `/api/v1/settings` · Auth: **Admin** (changes require **Administrator**)

| Method | Endpoint | Role | Description |
|--------|----------|------|-------------|
| `GET` | `/` | Admin | List settings |
| `GET` | `/integrations` | Admin | SMTP, WhatsApp, Telegram |
| `PUT` | `/integrations` | Administrator | Update integrations |
| `POST` | `/integrations/test` | Administrator | Test integration |
| `GET` | `/auth` | Admin | Auth settings |
| `PUT` | `/auth` | Administrator | Update auth settings |
| `GET` | `/locales` | Admin | Language settings |
| `PUT` | `/locales` | Administrator | Update languages |
| `PUT` | `/:key` | Administrator | Update setting by key |

Integration config: [configuration.md](configuration.md#integrations)

---

## Admin

Prefix: `/api/v1/admin` · Auth: **Admin**

| Method | Endpoint | Role | Description |
|--------|----------|------|-------------|
| `GET` | `/dashboard` | Admin | Dashboard metrics |
| `GET` | `/users` | Admin | List users |
| `POST` | `/users` | Operator+ | Create user |
| `PUT` | `/users/:id` | Operator+ | Update user |
| `DELETE` | `/users/:id` | Operator+ | Delete user |
| `GET` | `/logs` | Admin | Audit log |
| `GET` | `/logs/export` | Admin | Export audit log CSV |
| `GET` | `/history` | Admin | All test history |
| `GET` | `/history/export` | Admin | Export history CSV |

---

## Networks

Prefix: `/api/v1/admin/networks` · Auth: **Admin**

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/` | List networks (GeoIP/ASN rules) |
| `POST` | `/` | Create network |
| `PUT` | `/:id` | Update network |
| `DELETE` | `/:id` | Delete network |
| `POST` | `/icon` | Upload icon |
| `GET` | `/icons` | List icons |
| `GET` | `/geodata` | Geo data |
| `GET` | `/geostats` | Geo statistics |

---

## Icons

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `GET` | `/icons/:filename` | — | Serve custom network icon |

---

## Health

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `GET` | `/health` | — | Service status (outside `/api/v1`) |

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

---

## Examples

### Public speed test

```bash
# Client info
curl -s http://localhost:8080/api/v1/speedtest/client-info | jq

# Ping
curl -s http://localhost:8080/api/v1/speedtest/ping

# Download 1 MB
curl -s "http://localhost:8080/api/v1/speedtest/download?size=1048576" -o /dev/null -w "%{speed_download}\n"
```

### Authenticated request

```bash
TOKEN="eyJ..."
curl -s -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/history | jq
```

---

## See Also

- [Architecture](architecture.md) — backend design
- [Configuration](configuration.md) — JWT, rate limit, CORS
- [WhatsApp Gateway](whatsapp-gateway.md) — OTP authentication
- [Technical Specification](technical-specification.md) — functional requirements
- [Documentation](README.md) — table of contents

<p align="center"><a href="README.md">← Documentation</a></p>
