# Eneba Marketplace

![License](https://img.shields.io/badge/License-MIT-yellow)
![Go](https://img.shields.io/badge/Go-1.22+-00ADD8)
![React](https://img.shields.io/badge/React-18+-61DAFB)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16+-4169E1)

> A digital game key marketplace web application in the style of eneba.com.
> 
> **Live:** [eneba-marketplace-production.onrender.com](https://eneba-marketplace-production.onrender.com) · **Testing:** [eneba-marketplace-testing.onrender.com](https://eneba-marketplace-testing.onrender.com)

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

The frontend matches eneba.com's visual design — dark theme, catalog filters, dynamic homepage blocks, and multi-seller product pages.

## Features

- **Product catalog** — browse, filter by platform/region/genre/price, sort by price/date/popularity/name, paginated
- **Global search** — typo-tolerant fuzzy search powered by PostgreSQL pg_trgm, accessible from any page
- **Multi-seller offers** — product detail page compares prices across sellers
- **Dynamic homepage** — landing page assembled from backend-served blocks (banner, best sellers, deals); nothing hardcoded
- **Authentication** — register, login, JWT auth with in-memory access tokens and httpOnly refresh cookies
- **Shopping cart & checkout** — add offers to cart, Stripe Checkout payment, instant digital key delivery on webhook confirmation
- **Order history** — authenticated users can view past purchases and copy their keys
- **Eneba-inspired design** — dark theme, consistent colors, typography, and spacing

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Frontend | React 19, TypeScript, Vite |
| Backend | Go 1.24+, `net/http` + `chi`-style routing |
| Database | PostgreSQL 16+ |
| Search | pg_trgm extension (trigram indexes, GIN) |
| Auth | JWT (HS256), bcrypt cost ≥ 12, rate-limited |
| Payment | Stripe Checkout (test mode) + webhook confirmation |
| CI | GitHub Actions |
| Deployment | Render (Docker, free tier) |

## Architecture

```
┌──────────────┐     ┌───────────────────┐     ┌──────────────┐
│ React SPA    │────▶│ Go REST API       │────▶│ PostgreSQL   │
│ (Vite build) │     │ net/http + chi    │     │ pg_trgm      │
│ lucide icons │     │ JWT auth, bcrypt  │     │ 7 tables     │
└──────────────┘     └───────┬───────────┘     └──────────────┘
                             │
                    ┌────────┴────────────┐
                    │ Stripe Checkout     │
                    │ Checkout Session →  │
                    │ checkout.stripe.com │
                    │ webhook → /api/...  │
                    └─────────────────────┘
```

**Payment flow:**

```
Cart → POST /api/checkout → Stripe Checkout Session → redirect to checkout.stripe.com
                                                              ↓
User pays with test card ←──────────────────────────────────────
                                                              ↓
Stripe sends webhook (checkout.session.completed) → POST /api/stripe/webhook
                                                              ↓
CompleteOrder: order status pending → paid, keys generated, cart cleared
```

- **Monorepo:** `backend/` (Go module) and `frontend/` (React+Vite) in one repository.
- **API style:** REST with JSON request/response bodies.
- **Auth strategy:** Access tokens (15min, in-memory) + Refresh tokens (7d, httpOnly cookie, rotated on use).
- **Search:** PostgreSQL `pg_trgm` extension with GIN indexes on product names.
- **Deployment:** Docker multi-stage build (frontend + Go in one image), served on Render.

## Prerequisites

- **Go** 1.24 or newer
- **Node.js** 22 or newer
- **npm**
- **Docker** (required for PostgreSQL — the app uses it at `localhost:5432`)
- **Stripe CLI** (optional, for local webhook testing)

### Quick installs

```bash
# Go (if not installed) — download from https://go.dev/dl/
# or use your package manager

# Docker — see https://docs.docker.com/engine/install/
# Docker Compose is included with Docker Desktop

# Stripe CLI (optional)
# macOS: brew install stripe/stripe-cli/stripe
# Linux: see https://stripe.com/docs/stripe-cli#install
```

## Installation (Step by Step)

### 1. Clone

```bash
git clone https://github.com/TylerRTDev/eneba-marketplace.git
cd eneba-marketplace
```

### 2. Start PostgreSQL via Docker

```bash
docker run -d --name eneba-db \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=eneba \
  -p 5432:5432 \
  postgres:16-alpine
```

Verify it's running:
```bash
docker ps --filter name=eneba-db --format "{{.Status}}"
```

### 3. Install dependencies

```bash
# Backend
cd backend
go mod download
cd ..

# Frontend
cd frontend
npm install
cd ..
```

### 4. Configure environment

Copy the example file and fill in your values:

```bash
cp .env.example .env
```

Edit `.env` with your preferred editor. Minimum required values:

| Variable | Required | Example |
|----------|----------|--------|
| `DATABASE_URL` | Yes | `postgres://postgres:postgres@localhost:5432/eneba?sslmode=disable` |
| `JWT_SECRET` | Yes | Run `python3 -c "import secrets; print(secrets.token_hex(32))"` |
| `PORT` | No | `4000` (default) |
| `STRIPE_SECRET_KEY` | No | `sk_test_...` — leave blank to skip payments |
| `STRIPE_WEBHOOK_SECRET` | No | `whsec_...` — leave blank to skip webhook verification |

Also create the frontend env file:

```bash
echo "VITE_API_URL=http://localhost:4000" > frontend/.env
```

### 5. Run database migrations

```bash
cd backend
DATABASE_URL="postgres://postgres:postgres@localhost:5432/eneba?sslmode=disable" \
  go run ./cmd/migrate up
```

### 6. Seed sample data

```bash
DATABASE_URL="postgres://postgres:postgres@localhost:5432/eneba?sslmode=disable" \
  go run ./cmd/seed
```

This creates 6 categories, 4 sellers, 12 products, and ~150 offers.

### 7. Start the backend

```bash
cd backend
DATABASE_URL="postgres://postgres:postgres@localhost:5432/eneba?sslmode=disable" \
  JWT_SECRET="your-256-bit-secret" \
  PORT=4000 \
  go run ./cmd/server
```

The server starts on `http://localhost:4000`. Health check:

```bash
curl http://localhost:4000/api/health
# → {"status":"ok"}
```

### 8. Start the frontend (dev mode)

In a separate terminal:

```bash
cd frontend
npm run dev
```

Open **http://localhost:5173** in your browser.

---

## Usage

### Browse the store

Navigate to `/store` — products load from the API. Use the filter sidebar (platform, region, type, price range) and sort dropdown.

### Search

Type in the header search bar and press Enter. The search is typo-tolerant — `minecraf` matches "Minecraft".

### Register an account

Click the user icon (👤) in the top-right → **Log in | Register** → fill in email + password.

### Purchase a product

1. Click a product card → view multi-seller offers
2. Click **Buy now** on a featured offer, or scroll to recommended offers
3. You'll see an "Added to cart" confirmation
4. Go to **Cart** (top-right cart icon)
5. Click **Proceed to checkout** → redirected to Stripe's hosted checkout
6. Pay with test card: `4242 4242 4242 4242`, any future date, any CVC
7. Redirected back to the app → order confirmation with digital keys

### View order history

Click the user icon → **Orders** → expand an order to see purchased keys.

### Stripe webhook testing (optional)

To test the full payment flow including webhook confirmation:

```bash
# In one terminal, forward Stripe events to your local server:
stripe listen --forward-to http://localhost:4000/api/stripe/webhook

# The CLI prints a signing secret (whsec_...). Add it to your .env:
STRIPE_WEBHOOK_SECRET=whsec_...

# Restart the backend and complete a purchase — the webhook will fire
# and the order will transition from "pending" to "paid"
```

### Production build

```bash
cd frontend
npm run build
# Output in frontend/dist/ — served by the Go backend via FRONTEND_DIST env var
```

## Development

### Run with hot-reload (air)

```bash
cd backend
go install github.com/air-verse/air@latest
air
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
├── docs/
│   ├── TESTING.md          # Testing reference
│   ├── css-approach.md     # CSS design tokens documentation
│   └── test-case/          # Resolved test case docs
├── tasks/                  # Task breakdown and plan
├── .env.example
├── .gitignore
├── CHANGELOG.md
├── Dockerfile
├── README.md
└── render.yaml
```

## Testing

See the full testing reference at [`docs/TESTING.md`](docs/TESTING.md).

Quick reference:

```bash
# All Go tests (unit + integration)
cd backend
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/eneba?sslmode=disable"
go test ./... -v -count=1

# Frontend tests
cd frontend
npm test

# Backend vet (static analysis)
cd backend
go vet ./...

# Frontend build check
cd frontend
npm run build
```

> Note: Backend integration tests require a running PostgreSQL instance at `DATABASE_URL`. The Docker container from step 2 satisfies this.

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
| Webhook signature | HMAC-SHA256 over `timestamp.payload`, 5-min tolerance window |

See the full [design-phase security review](specs/security/design-review.md).

## Deployment

Two environments on **Render** free tier:

| Environment | URL | Branch |
|-------------|-----|--------|
| Testing | `https://eneba-marketplace-testing.onrender.com` | `feat/cosmetic-touchups` |
| Production | `https://eneba-marketplace-production.onrender.com` | `main` |

Both auto-deploy from GitHub on push. Infrastructure defined in [`render.yaml`](render.yaml).

**Known limitation:** Render free tier spins down after 15 minutes of inactivity. First request after idle triggers a ~30-second cold start.

### Required environment variables (Render Dashboard)

| Variable | Source |
|----------|--------|
| `DATABASE_URL` | Render PostgreSQL → Connect → Internal Connection String |
| `JWT_SECRET` | Generate: `python3 -c "import secrets; print(secrets.token_hex(32))"` |
| `STRIPE_SECRET_KEY` | Stripe Dashboard → API Keys |
| `STRIPE_WEBHOOK_SECRET` | Stripe Dashboard → Webhooks → Reveal signing secret |
| `MIGRATIONS_DIR` | Set to `/migrations` |

### Stripe webhook setup

In **Stripe Dashboard → Webhooks → Add endpoint**:

```
URL: https://eneba-marketplace-production.onrender.com/api/stripe/webhook
Events: checkout.session.completed
```

Copy the signing secret → add as `STRIPE_WEBHOOK_SECRET` in Render environment.

## Contributing

1. Fork the repository.
2. Create a feature branch (`git checkout -b feature/my-thing`).
3. Commit changes (`git commit -m 'feat: add my thing'`).
4. Push (`git push origin feature/my-thing`).
5. Open a Pull Request.

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for a per-commit record of changes.

## Links

- **Repository:** https://github.com/TylerRTDev/eneba-marketplace
- **Testing:** https://eneba-marketplace-testing.onrender.com
- **Production:** https://eneba-marketplace-production.onrender.com
- **Design reference:** eneba.com
- **Stripe Dashboard:** https://dashboard.stripe.com
- **Render Dashboard:** https://dashboard.render.com

## License

MIT