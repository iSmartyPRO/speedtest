# SpeedTest Web Documentation

> Complete guide to architecture, deployment, API, and integrations.

<p align="center">
  <a href="../README.md">← README</a> ·
  <a href="architecture.md">Architecture</a> ·
  <a href="api.md">API</a> ·
  <a href="deployment.md">Deployment</a> ·
  <a href="configuration.md">Configuration</a> ·
  <a href="technical-specification.md">Specification</a> ·
  <a href="whatsapp-gateway.md">WhatsApp</a>
</p>

---

## Where to Start

| You want to… | Go to |
|--------------|-------|
| Run the project in 2 minutes | [Deployment → Development](deployment.md#development) |
| Deploy to production | [Deployment → Production](deployment.md#production) |
| Understand how the system works | [Architecture](architecture.md) |
| Integrate via API | [API Reference](api.md) |
| Configure environment variables | [Configuration](configuration.md) |
| Enable WhatsApp OTP | [WhatsApp Gateway](whatsapp-gateway.md) |
| See the full feature set | [Technical Specification](technical-specification.md) |

---

## Documentation Map

```mermaid
flowchart TD
    README[../README.md] --> DOCS[docs/README.md]
    DOCS --> ARCH[architecture.md]
    DOCS --> API[api.md]
    DOCS --> DEPLOY[deployment.md]
    DOCS --> CONF[configuration.md]
    DOCS --> SPEC[technical-specification.md]
    DOCS --> WA[whatsapp-gateway.md]
    DEPLOY --> NGINX[../nginx/README.md]
    DEPLOY --> CONF
    API --> SPEC
    ARCH --> SPEC
    WA --> CONF
    DOCS --> SEC[../SECURITY.md]
    DOCS --> CONTRIB[../CONTRIBUTING.md]
```

---

## Sections

### [Architecture](architecture.md)

System components, data flows, technology stack, security, and scaling.

### [API Reference](api.md)

Full REST API `/api/v1/` reference: authentication, speed test, history, admin, networks, sharing.

### [Deployment](deployment.md)

Step-by-step guides for development and production, nginx, backups, updates, monitoring.

### [Configuration](configuration.md)

All environment variables, defaults, and production recommendations.

### [Technical Specification](technical-specification.md)

Project goals, functional requirements, role model, development principles, roadmap.

### [WhatsApp Gateway](whatsapp-gateway.md)

OTP authentication via an external WhatsApp API.

---

## Related

| Document | Description |
|----------|-------------|
| [../README.md](../README.md) | Repository homepage |
| [../nginx/README.md](../nginx/README.md) | Reverse-proxy setup |
| [../SECURITY.md](../SECURITY.md) | Security policy |
| [../CONTRIBUTING.md](../CONTRIBUTING.md) | Contribution guide |
| [../LICENSE](../LICENSE) | MIT License |

---

## Quick Commands

```bash
# Development
docker compose -f compose.dev.yaml up -d

# Health check
curl http://localhost:8080/health

# Client info (public API)
curl http://localhost:8080/api/v1/speedtest/client-info
```

---

<p align="center">
  <a href="../README.md">← Back to README</a>
</p>
