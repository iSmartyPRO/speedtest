# Contributing

<p align="center">
  <a href="README.md">← README</a> ·
  <a href="docs/README.md">Documentation</a> ·
  <a href="docs/deployment.md">Deployment</a> ·
  <a href="SECURITY.md">Security</a>
</p>

Thank you for contributing to SpeedTest Web!

---

## Getting Started

```bash
git clone <your-fork-url> speedtest && cd speedtest
cp .env.example .env
docker compose -f compose.dev.yaml up -d
```

Open **http://localhost:8080**

Full guide: [docs/deployment.md → Development](docs/deployment.md#development)

---

## Prerequisites

| Tool | Version |
|------|---------|
| Docker | 24+ |
| Docker Compose | v2 |
| Go | 1.22+ (local backend dev) |
| Node.js | 20+ (local frontend dev) |

---

## Local Development

### Backend

```bash
cd src/backend
go mod download
go run ./cmd/server
```

Architecture: [docs/architecture.md](docs/architecture.md)

### Frontend

```bash
cd src/frontend
npm install
npm run dev
```

Vite proxies `/api` to the backend at `http://localhost:8080`.

---

## Code Style

| Area | Guidelines |
|------|------------|
| **Go** | Standard conventions, run `go vet ./...` |
| **TypeScript/Vue** | Match existing patterns, strict mode |
| **Commits** | Describe the *why*, not just the *what* |

---

## Pull Requests

1. Create a feature branch from `main`
2. Make your changes
3. Ensure CI passes (Go build, frontend build, Docker build)
4. Update docs if you change API, config, or deployment
5. Open a PR with a clear description

---

## Translations

UI languages: Russian, English, Turkish, Kyrgyz.

When adding strings, update **all** locale files:

```
src/frontend/src/i18n/locales/
├── ru.ts
├── en.ts
├── tr.ts
└── ky.ts
```

---

## Documentation

Update relevant docs when changing:

| Change | Update |
|--------|--------|
| API endpoints | [docs/api.md](docs/api.md) |
| Environment variables | [docs/configuration.md](docs/configuration.md) |
| Deployment steps | [docs/deployment.md](docs/deployment.md) |
| Architecture | [docs/architecture.md](docs/architecture.md) |

Documentation hub: [docs/README.md](docs/README.md)

---

## Related

- [docs/technical-specification.md → Principles](docs/technical-specification.md#10-development-principles)
- [SECURITY.md](SECURITY.md)
- [LICENSE](LICENSE)

<p align="center"><a href="README.md">← README</a></p>
