# Eneba Marketplace

![License](https://img.shields.io/badge/License-MIT-yellow)
![Go](https://img.shields.io/badge/Go-1.22+-00ADD8)
![React](https://img.shields.io/badge/React-18+-61DAFB)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16+-4169E1)

> A digital game key marketplace web application in the style of eneba.com.

## Table of Contents

- [Description](#description)
- [Features](#features)
- [Tech Stack](#tech-stack)
- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Usage](#usage)
- [Development](#development)
- [Testing](#testing)
- [Security](#security)
- [Deployment](#deployment)
- [Contributing](#contributing)
- [Changelog](#changelog)
- [Links](#links)
- [License](#license)

---

## Description

Eneba Marketplace is a full-stack web application that lets buyers browse a digital game key catalog, search products with typo-tolerant fuzzy matching, compare offers from multiple sellers, purchase via simulated checkout, and receive digital keys.

Built as an internship assignment for Eneba. The frontend matches eneba.com's visual design — dark theme, catalog filters, dynamic homepage blocks, and multi-seller product pages.

## Features

- **Product catalog** — browse, filter by platform/region/genre/price, sort by price/date/popularity/name, paginated
- **Global search** — typo-tolerant fuzzy search powered by PostgreSQL pg_trgm, accessible from any page
- **Multi-seller offers** — product detail page compares prices across sellers
- **Dynamic homepage** — landing page assembled from backend-served blocks (banner, best sellers, deals); nothing hardcoded
- **Authentication** — register, login, JWT auth with in-memory access tokens and httpOnly refresh cookies
- **Shopping cart & checkout** — add offers to cart, simulated payment, instant digital key delivery
- **Order history** — authenticated users can view past purchases and copy their keys
- **Eneba-inspired design** — dark theme, consistent colors, typography, and spacing

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Frontend | React 18, TypeScript, Vite |
| Backend | Go 1.22+, chi router |
| Database | PostgreSQL 16+ |
| Search | pg_trgm extension (trigram indexes) |
| Auth | JWT (HS256), bcrypt password hashing |
| Payment | Stripe test mode (simulated) |
| CI | GitHub Actions |
| Deployment | Render |

## Architecture

```
┌─────────────┐     ┌──────────────────┐     ┌────────────┐
│ React SPA   │────▶│ Go REST API      │────▶│ PostgreSQL │
│ (Vite build)│     │ (chi router)     │     │ (pg_trgm)  │
└─────────────┘     └──────────────────┘     └────────────┘
                           │
                    ┌──────┴──────┐
                    │ Auth        │
                    │ JWT (HS256) │
                    │ bcrypt ≥12  │
                    └─────────────┘
```

- **Monorepo:** `backend/` (Go module) and `frontend/` (React+Vite) in one repository.
- **API style:** REST with JSON request/response bodies.
- **Auth strategy:** Access tokens (15min, in-memory) + Refresh tokens (7d, httpOnly cookie, rotated on use).

## Prerequisites

- **Go** 1.22 or newer
- **Node.js** 20 or newer
- **PostgreSQL** 16 or newer (or use Docker)
- **npm** or **pnpm**
- **Docker** (optional, for local PostgreSQL)

## Installation

```bash
# Clone the repository
git clone https://github.com/your-username/eneba-marketplace.git
cd eneba-marketplace

# Install backend dependencies
cd backend
go mod download
cd ..

# Install frontend dependencies
cd frontend
npm install
cd ..
```

## Configuration

Environment variables — copy the example file and fill in your values:

```bash
cp .env.example .env
```

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `DATABASE_URL` | — | Yes | PostgreSQL connection string |
| `JWT_SECRET` | — | Yes | 256-bit key for token signing |
| `JWT_ACCESS_EXPIRY` | `15m` | No | Access token lifetime |
| `JWT_REFRESH_EXPIRY` | `168h` | No | Refresh token lifetime (7 days) |
| `PORT` | `8080` | No | Backend server port |
| `RATE_LIMIT_LOGIN` | `5` | No | Login attempts per minute per IP |
| `RATE_LIMIT_REGISTER` | `3` | No | Registrations per hour per IP |
| `STRIPE_SECRET_KEY` | — | No | Stripe secret key (test mode) |
| `CLIENT_URL` | `http://localhost:5173` | No | Frontend URL for CORS |

**Secrets rules:**
- Never commit `.env` to version control (it's in `.gitignore`)
- Commit `.env.example` with placeholder values only
- The application fails at startup if any required variable is missing

## Usage

### Start the backend

```bash
cd backend
DATABASE_URL="postgres://user:pass@localhost:5432/eneba" JWT_SECRET="your-256-bit-secret" go run .
```

### Start the frontend (development)

```bash
cd frontend
npm run dev
```

Open `http://localhost:5173` in your browser.

### Production build

```bash
cd frontend
npm run build
# Output goes to frontend/dist/ — can be served by the Go backend or a static host
```

### Verify the app

```bash
# Health check
curl http://localhost:8080/api/health

# Register a user
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"securepass123"}'

# Browse products
curl http://localhost:8080/api/products?sort=popular&platform=steam&page=1
```

## Development

```bash
# Run database migrations
cd backend
go run cmd/migrate/main.go up

# Seed sample data
go run cmd/seed/main.go

# Run backend in watch mode (requires air)
air

# Run frontend in watch mode
cd frontend
npm run dev
```

### Directory structure

```
eneba-marketplace/
├── backend/
│   ├── cmd/
│   │   ├── server/         # HTTP server entrypoint
│   │   ├── migrate/        # Database migrations runner
│   │   └── seed/           # Seed data loader
│   ├── internal/
│   │   ├── handler/        # HTTP handlers
│   │   ├── middleware/     # Auth, rate limiting, CORS
│   │   ├── model/          # Data models
│   │   ├── store/          # Database queries
│   │   └── service/        # Business logic
│   ├── migrations/         # SQL migration files
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   │   ├── components/     # Reusable UI components
│   │   ├── pages/          # Route page components
│   │   ├── hooks/          # Custom React hooks
│   │   ├── context/        # Auth context
│   │   ├── api/            # API client
│   │   └── App.tsx
│   ├── package.json
│   └── vite.config.ts
├── specs/
│   ├── security/
│   │   └── design-review.md
│   ├── ...                 # Future specs
├── tasks/
│   ├── plan.md             # Implementation plan
│   └── todo.md             # Task list
├── docs/
│   └── TESTING.md          # Testing reference (separate)
├── .env.example
├── .gitignore
├── CHANGELOG.md
├── README.md
└── render.yaml
```

## Testing

See the full testing reference at [`docs/TESTING.md`](docs/TESTING.md).

Quick reference:

```bash
# Backend tests (all levels)
cd backend
go test ./... -v

# Backend benchmarks
go test ./... -bench=. -benchmem

# Frontend tests
cd frontend
npm test

# E2E tests (requires app running)
cd frontend
npx playwright test

# All tests
cd backend && go test ./... && cd ../frontend && npm test
```

## Security

Security controls baked into the design:

| Control | Implementation |
|---------|---------------|
| Password hashing | bcrypt with cost ≥ 12 |
| SQL injection prevention | Allowlist for sort/filter columns; parameterised queries |
| JWT storage | Access tokens in memory; refresh tokens in httpOnly cookies |
| Rate limiting | 5 login attempts/min; 3 registrations/hour per IP |
| IDOR protection | Ownership scoped in SQL (`WHERE user_id = $current_user`) |
| Digital keys | Generated with `crypto/rand` (unpredictable, no sequential patterns) |
| Secrets hygiene | `.env` in `.gitignore`; no hardcoded fallbacks; startup validation |
| Account enumeration | Generic error messages on login failure |

See the full [design-phase security review](specs/security/design-review.md).

## Deployment

Deployed on **Render** free tier.

```bash
# Backend: Dockerfile multi-stage build
# Frontend: Static build served via Render Static Site or embedded in Go binary

# Preview deployment config
cat render.yaml
```

**Known limitation:** Render free tier spins down after 15 minutes of inactivity. First request after idle triggers a ~30-second cold start.

## Contributing

1. Fork the repository.
2. Create a feature branch (`git checkout -b feature/my-thing`).
3. Commit changes (`git commit -m 'feat: add my thing'`).
4. Push (`git push origin feature/my-thing`).
5. Open a Pull Request.

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for a per-commit record of changes.

## Links

- Repository: https://github.com/your-username/eneba-marketplace
- Eneba: https://eneba.com
- Assignment spec: [Eneba Internship Assignment.pdf](Eneba%20Internship%20Assignment.pdf)
- Issue tracker: https://github.com/your-username/eneba-marketplace/issues

## License

MIT — see [LICENSE](LICENSE) for details (LICENSE file to be created on first commit).

---

> **Verify:** `grep -c "^## " README.md` — should be ≥ 12.