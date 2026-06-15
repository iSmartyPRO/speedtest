# WhatsApp Gateway

> OTP authentication via an external WhatsApp API.

<p align="center">
  <a href="README.md">← Documentation</a> ·
  <a href="configuration.md">Configuration</a> ·
  <a href="api.md#authentication">API → Auth</a> ·
  <a href="architecture.md">Architecture</a>
</p>

---

## Overview

SpeedTest Web can send **OTP codes via WhatsApp** for phone-based sign-in.  
The integration is optional — without gateway configuration, WhatsApp sign-in is unavailable.

```mermaid
sequenceDiagram
    participant U as User
    participant S as SpeedTest API
    participant G as WhatsApp Gateway
    participant W as WhatsApp

    U->>S: POST /auth/whatsapp/request {phone}
    S->>G: POST /api/messages/external/send
    G->>W: OTP message
    W-->>U: Code in WhatsApp
    U->>S: POST /auth/whatsapp/verify {phone, code}
    S-->>U: access_token + refresh_token
```

---

## Configuration

### Via `.env`

```env
WHATSAPP_GW_URL=https://your-gateway.example.com/api/messages/external/send
WHATSAPP_GW_API_KEY=wagw_your_api_key_here
```

Leave `WHATSAPP_GW_URL` **empty** to disable the integration.

### Via Admin Panel

**Admin → Settings → Integrations → WhatsApp**

Admin panel settings take precedence over `.env` after saving.

Full variable list: [configuration.md → Integrations](configuration.md#integrations)

---

## Gateway API Requirements

### Endpoint

```http
POST https://your-gateway.example.com/api/messages/external/send
```

### Headers

```http
Content-Type: application/json
X-API-Key: wagw_your_api_key
```

### Request Body

```json
{
  "to": "79001234567",
  "message": "Your code: 123456"
}
```

| Field | Description |
|-------|-------------|
| `to` | Phone in international format, **digits only** (no `+`) |
| `message` | Message text with OTP |

### Success Response (200)

```json
{
  "success": true,
  "messageId": "true_79001234567@c.us_...",
  "to": "79001234567",
  "numberId": "..."
}
```

---

## SpeedTest Web API

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/v1/auth/whatsapp/request` | Send OTP to phone number |
| `POST` | `/api/v1/auth/whatsapp/verify` | Verify OTP and get tokens |

### Request OTP

```bash
curl -X POST http://localhost:8080/api/v1/auth/whatsapp/request \
  -H "Content-Type: application/json" \
  -d '{"phone": "79001234567"}'
```

### Verify OTP

```bash
curl -X POST http://localhost:8080/api/v1/auth/whatsapp/verify \
  -H "Content-Type: application/json" \
  -d '{"phone": "79001234567", "code": "123456"}'
```

Full reference: [API → Authentication](api.md#authentication)

---

## Gateway Examples

### cURL

```bash
curl -X POST "https://your-gateway.example.com/api/messages/external/send" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: wagw_your_api_key" \
  -d '{"to": "79001234567", "message": "Hello from WhatsApp Gateway"}'
```

### Python

```python
import requests

response = requests.post(
    "https://your-gateway.example.com/api/messages/external/send",
    headers={
        "Content-Type": "application/json",
        "X-API-Key": "wagw_your_api_key",
    },
    json={"to": "79001234567", "message": "Hello from Python"},
    timeout=30,
)
print(response.json())
```

### Node.js

```javascript
const response = await fetch(
  "https://your-gateway.example.com/api/messages/external/send",
  {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "X-API-Key": "wagw_your_api_key",
    },
    body: JSON.stringify({ to: "79001234567", message: "Hello from Node.js" }),
  }
);
console.log(await response.json());
```

---

## Security

- Store `WHATSAPP_GW_API_KEY` as a secret — [SECURITY.md](../SECURITY.md)
- OTP codes have limited TTL (configurable in Admin → Auth settings)
- Rate limiting applies to auth endpoints

---

## See Also

- [Configuration](configuration.md) — environment variables
- [API → Authentication](api.md#authentication) — all auth methods
- [Architecture → Authentication](architecture.md#authentication)
- [Documentation](README.md) — table of contents

<p align="center"><a href="README.md">← Documentation</a></p>
