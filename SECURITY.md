# Security Policy

<p align="center">
  <a href="README.md">← README</a> ·
  <a href="docs/README.md">Documentation</a> ·
  <a href="docs/configuration.md">Configuration</a> ·
  <a href="docs/deployment.md">Deployment</a>
</p>

---

## Supported Versions

| Version | Supported |
|---------|-----------|
| `main` | ✓ |

## Reporting a Vulnerability

If you discover a security vulnerability, please open a [GitHub Security Advisory](https://github.com/YOUR_ORG/speedtest/security/advisories/new) or contact the maintainers privately.

**Do not** open a public issue for security-sensitive reports.

---

## Default Credentials

On first startup, an administrator account is created from environment variables:

| Variable | Default | Safe for production? |
|----------|---------|----------------------|
| `ADMIN_EMAIL` | `admin@speedtest.local` | ✗ |
| `ADMIN_PASSWORD` | `admin123` | ✗ |

**Always change these before deploying to production.**  
See [docs/configuration.md → Administrator](docs/configuration.md#administrator)

---

## Secrets Management

Never commit to version control:

- `.env` files with real credentials
- `JWT_SECRET` values
- Database passwords
- WhatsApp Gateway API keys
- SMTP / Telegram credentials

Use [`.env.example`](.env.example) as a template. Rotate all secrets if they were ever exposed.

---

## JWT

| Setting | Default | Recommendation |
|---------|---------|----------------|
| `JWT_SECRET` | `change-me-in-production` | `openssl rand -base64 32` |
| `JWT_ACCESS_TTL` | `15m` | Keep short |
| `JWT_REFRESH_TTL` | `168h` (7 days) | Adjust per policy |

Refresh tokens are stored in Redis and invalidated on logout.

Details: [docs/configuration.md → JWT](docs/configuration.md#jwt)

---

## Network Exposure

| Environment | Exposure |
|-------------|----------|
| Production (`compose.yaml`) | Port `8080` only inside Docker network |
| Development (`compose.dev.yaml`) | Port `8080` published to host |

**Production checklist:**

- [ ] TLS termination via nginx
- [ ] `ALLOWED_ORIGINS` set to your public HTTPS URL
- [ ] Backend not directly accessible from the Internet
- [ ] Strong passwords and JWT secret

Deployment: [docs/deployment.md](docs/deployment.md) · nginx: [nginx/README.md](nginx/README.md)

---

## Rate Limiting

Enabled by default. Configure via `RATE_LIMIT_MAX` and `RATE_LIMIT_WINDOW`.

See [docs/configuration.md → Rate Limiting](docs/configuration.md#rate-limiting)

---

## GeoIP Database

The Docker image downloads MaxMind GeoLite2-Country at build time. Review [MaxMind license terms](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data).

---

## Third-Party Integrations

Optional integrations require external API credentials:

| Integration | Configuration |
|-------------|---------------|
| WhatsApp Gateway | `.env` or Admin → Settings |
| SMTP | Admin → Settings |
| Telegram | Admin → Settings |

Treat all API keys as secrets. See [docs/whatsapp-gateway.md](docs/whatsapp-gateway.md)

---

## Related

Details: [docs/technical-specification.md → Security](docs/technical-specification.md#8-security)
- [docs/architecture.md → Security](docs/architecture.md#security)
- [CONTRIBUTING.md](CONTRIBUTING.md)

<p align="center"><a href="README.md">← README</a></p>
