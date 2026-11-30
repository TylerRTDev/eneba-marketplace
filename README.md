# Eneba Marketplace

A digital game key marketplace web application in the style of [eneba.com](https://eneba.com). Built as an internship assignment for Eneba.

**Live (testing):** [`https://eneba-marketplace-testing.onrender.com`](https://eneba-marketplace-testing.onrender.com)
**Live (production):** [`https://eneba-marketplace-production.onrender.com`](https://eneba-marketplace-production.onrender.com)
**GitHub:** [`https://github.com/TylerRTDev/eneba-marketplace`](https://github.com/TylerRTDev/eneba-marketplace)

> **Test card:** `4242 4242 4242 4242` — any future date, any CVC. Stripe test mode, no real money.

---

## Table of Contents

- [Assignment Requirements](#assignment-requirements)
- [Scope Decisions & Trade-offs](#scope-decisions--trade-offs)
- [AI Usage](#ai-usage)
- [Design](#design)
- [Tech Stack](#tech-stack)
- [Architecture](#architecture)
- [Local Setup](#local-setup)
- [Build & Deploy](#build--deploy)
- [Testing](#testing)
- [Security](#security)

---

## Assignment Requirements

| Requirement | How it's met | Status |
|-------------|--------------|--------|
| **Store** — browse products with filters, sort, search | `GET /api/products` with platform, region, type, price range filters; sort by price/date/popularity/name; paginated grid at `/store` | ✅ **Done** |
| **Homepage** — dynamic blocks from backend/database | `GET /api/homepage` returns 5 block types (banner, best sellers, deals, gift cards, upcoming). Frontend renders each with its own component. Nothing hardcoded. | ✅ **Done** |
| **Search** — name search with typo tolerance | `GET /api/search?q=` — PostgreSQL `pg_trgm` with `similarity()` and `word_similarity()`. Accessible from header. | ✅ **Done** |
| **Product page** — product details + multi-seller offers | `GET /api/products/{slug}` — cover image, info list, featured offer panel, recommended offers table with stock counts | ✅ **Done** |
| **Checkout** — cart, payment, digital key delivery | Stripe Checkout Session → Stripe hosted page → webhook → order `paid` → keys generated with `crypto/rand`. Cart at `/cart`, success at `/checkout/success`. | ✅ **Done** |
| **Authentication** — register, login, protected routes | bcrypt password hashing, JWT access + refresh tokens, rate limiting (5/min login, 3/hour register). Protected: cart, checkout, orders, account. | ✅ **Done** |
| **Eneba styling** — match eneba.com look | Purple/yellow palette extracted from reference screenshots. Inter font (geometric sans-serif). Square corners. Dark theme with light account area. | ✅ **Done** |
| **Frontend: React + TypeScript** | Vite + React 19 + TypeScript | ✅ **Done** |
| **Backend: Go** | Go 1.24 with chi-style `net/http` routing | ✅ **Done** |
| **Database: PostgreSQL** | PostgreSQL 16 with `pg_trgm` extension | ✅ **Done** |
| **Architecture, data model, scope — mine to decide** | 7 tables, REST API, Stripe Checkout, horizontal homepage carousels, account pages | ✅ **Done** |
| **GitHub link** | [TylerRTDev/eneba-marketplace](https://github.com/TylerRTDev/eneba-marketplace) | ✅ **Done** |
| **Public URL** | [eneba-marketplace-testing.onrender.com](https://eneba-marketplace-testing.onrender.com) | ✅ **Done** |
| **Agent chat history** | `CHAT_HISTORY.md` (384 messages) | ✅ **Done** |

---

## Scope Decisions & Trade-offs

*DRAFT — edit to match your own rationale.*

### Done in depth

- **Stripe Checkout over simulated payment.** Real payment flow with webhook confirmation, idempotent order processing, and test card support. More complex but production-ready.
- **Multi-seller offers.** Product page compares prices, stock, and seller details — not just a single buy button.
- **Typo-tolerant search.** PostgreSQL `pg_trgm` instead of a separate search service — keeps infrastructure simple while handling typos and partial matches.
- **Account management.** Full account page with profile, order history (with digital key display), and password change.
- **Eneba visual alignment.** Color palette extracted from screenshots using Pillow, correct Inter font, square corners, dark purple theme with yellow accents.

### Left out (or simplified)

- **No gift card / top-up specific flows.** The store treats all products generically. Eneba has dedicated gift card purchase flows and top-up mechanics.
- **No user reviews or ratings.** Products don't have review or rating systems.
- **No wishlist.** Users can't save products for later.
- **No multi-language / multi-currency.** The app is English-only with EUR pricing.
- **No admin panel.** Products, sellers, and offers are seeded via code, not a management UI.
- **No OAuth / social login.** Only email/password registration.
- **No mobile app.** Responsive web only.

---

## AI Usage

This project was built collaboratively with **pi** (the coding agent harness). The full conversation history is available at:

[`CHAT_HISTORY.md`](CHAT_HISTORY.md) — 384 messages covering all phases (planning, implementation, debugging, UI refinement).

The agent was used for:
- Writing application code (Go backend, React frontend)
- Debugging issues (Stripe webhook, CORS, API version mismatch, database FK violations)
- UI design and refinement (color palette extraction, layout adjustments, component styling)
- Infrastructure setup (Render deployment, GitHub Actions, Docker)
- Documentation (including this README)

---

## Design

### Color Palette

Extracted from 13 reference screenshots in `resources/` using Python Pillow color analysis. See [`docs/css-approach.md`](docs/css-approach.md) for the full token set.

| Role | Hex | Usage |
|------|-----|-------|
| Page background | `#4618ac` | Page, top header |
| Card background | `#1f0a4d` | Product cards |
| Accent | `#fad318` | Buttons, links — yellow |
| Primary text | `#ffffff` | Body text |
| Region badge | `#23c299` | Global / Europe labels |

### Font

**Inter** (geometric sans-serif, SIL Open Font License) — self-hosted via `@font-face`. Closest open-licensed match to eneba.com's geometric sans-serif.

### Layout (measured at ~1263px width)

- Content container: 1200px, centred
- Header: ~95px (logo, search, account/cart icons right-aligned)
- Category nav: 50px bar with hamburger drawer
- Catalog: 220px filter sidebar + 4-column product grid
- Product page: 260px cover image + info on left, 320px offer panel on right
- Cart: item rows + 260px summary panel
- Account: 200px purple sidebar + light content area

### Key Components

All cards, buttons, and inputs use **square corners** (`border-radius: 0`). Icons use **lucide-react** SVG components. See screenshots in `resources/` for reference.

---

## Tech Stack

| Layer | Technology | Version | Why |
|-------|-----------|---------|-----|
| Frontend | React + TypeScript | 19.3.1 | Required by spec |
| Build tool | Vite | 8.4 | Fast HMR, production builds |
| Icons | lucide-react | 1.84 | SVG icon components, tree-shakeable |
| Backend | Go | 1.24.0 | Chosen — simple deployment, single binary |
| API style | REST (net/http) | — | Simpler than GraphQL for this scope |
| Database | PostgreSQL | 16 (Render) | `pg_trgm` for fuzzy search |
| Search | pg_trgm | — | Typo-tolerant trigram matching |
| Auth | JWT (HS256) + bcrypt | — | Stateless auth |
| Payments | Stripe Checkout (test) | v79.12.0 | Industry standard, hosted payment page |
| CI | GitHub Actions | — | Lint, test, build on push/PR |
| Deployment | Render | — | Chosen — Docker web service + Postgres |

---

## Architecture

### Request Flow

```
Browser ──GET /──→ Go server ──serves index.html──→ React SPA loads
Browser ──GET /api/products──→ Go ──SQL──→ PostgreSQL
Browser ──POST /api/checkout──→ Go ──Stripe API──→ Checkout Session URL
Browser ──redirect──→ checkout.stripe.com ──user pays──→ redirect back
Stripe ──POST webhook──→ /api/stripe/webhook ──verifies signature──→
    CompleteOrder: order pending → paid, keys generated
```

### Homepage Blocks (not hardcoded)

`GET /api/homepage` returns 5 block types, each sourced from its own database query:

| Block | Source query |
|-------|-------------|
| Banner (featured) | Newest 5 products |
| Best Sellers | Products sorted by offer count DESC |
| Deals | Products with min price < 15 |
| Popular Gift Cards | Products in category "gift-cards" |
| Upcoming Games | Newest 8 products |

Frontend renders each block type (`banner` or `product_list`) with its own React component.

### Data Model

```
users (id, email, password_hash, created_at, updated_at)
categories (id, name, slug, parent_id)
products (id, name, slug, description, category_id, image_url)
sellers (id, name, slug, image_url)
offers (id, product_id, seller_id, price, region, platform, stock)
orders (id, user_id, total, status [pending|paid|cancelled])
order_items (id, order_id, offer_id, price_at_purchase, digital_key)
cart_items (id, user_id, offer_id)
schema_migrations (filename, applied_at)
```

- `products.name` has a GIN trigram index (`idx_products_name_trgm`) for fuzzy search
- Cart/orders scoped to `user_id` — IDOR protection baked into SQL queries

### API Routes

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| GET | `/api/health` | — | Health check |
| POST | `/api/auth/register` | — | Create account (bcrypt hash) |
| POST | `/api/auth/login` | — | Return JWT tokens |
| POST | `/api/auth/refresh` | — | Rotate refresh token |
| GET | `/api/auth/me` | JWT | Current user profile |
| PUT | `/api/auth/password` | JWT | Change password |
| GET | `/api/products` | — | Paginated catalog with filters |
| GET | `/api/products/{slug}` | — | Single product with offers |
| GET | `/api/categories` | — | Category list |
| GET | `/api/filter-options` | — | Available platforms, regions, sorts |
| GET | `/api/search?q=` | — | Fuzzy product search |
| GET | `/api/homepage` | — | Dynamic homepage blocks |
| POST | `/api/cart/add` | JWT | Add offer to cart |
| DELETE | `/api/cart/items/{id}` | JWT | Remove cart item |
| GET | `/api/cart` | JWT | View cart |
| POST | `/api/checkout` | JWT | Create Stripe Checkout Session |
| GET | `/api/orders` | JWT | List user's orders |
| GET | `/api/orders/{id}` | JWT | Single order with keys |
| POST | `/api/stripe/webhook` | Signed | Stripe payment confirmation |

---

## Local Setup

### Prerequisites

| Tool | Min version |
|------|-------------|
| Go | 1.22 |
| Node.js | 20 |
| PostgreSQL | 16 |
| Stripe CLI | (optional, for webhook testing) |

### Quick Start

```bash
git clone https://github.com/TylerRTDev/eneba-marketplace.git
cd eneba-marketplace

# Backend
cd backend
go mod download
cd ..

# Frontend
cd frontend
npm install
cd ..
```

### Environment Variables

```bash
cp .env.example .env
```

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | — | PostgreSQL connection string |
| `JWT_SECRET` | Yes | — | 256-bit key for token signing |
| `STRIPE_SECRET_KEY` | Yes | — | Stripe secret key (test mode `sk_test_...`) |
| `STRIPE_WEBHOOK_SECRET` | Conditional | — | Stripe webhook signing secret (`whsec_...`) |
| `PORT` | No | `8080` | Backend server port |
| `MIGRATIONS_DIR` | No | `migrations` | Path to SQL migration files |
| `JWT_ACCESS_EXPIRY` | No | `15m` | Access token lifetime |
| `JWT_REFRESH_EXPIRY` | No | `168h` | Refresh token lifetime |
| `RATE_LIMIT_LOGIN` | No | `5` | Login attempts/min/IP |
| `RATE_LIMIT_REGISTER` | No | `3` | Registrations/hour/IP |
| `VITE_API_URL` | No | `(relative)` | Frontend API base URL (set for local dev) |

### Database

```bash
# Create database
createdb eneba

# Run migrations (creates tables, pg_trgm extension)
cd backend
DATABASE_URL="postgres://..." go run ./cmd/migrate up

# Seed sample data (10 products, 4 sellers, 6 categories)
DATABASE_URL="postgres://..." go run ./cmd/seed

# Start backend (port 4000)
DATABASE_URL="postgres://..." PORT=4000 go run ./cmd/server
```

### Frontend

```bash
cd frontend
VITE_API_URL=http://localhost:4000 npm run dev
# Opens at http://localhost:5173
```

### Stripe Webhook (local testing)

```bash
# Terminal 1 — stripe listener
stripe listen --forward-to http://localhost:4000/api/stripe/webhook

# This prints a whsec_... secret. Set it as STRIPE_WEBHOOK_SECRET in .env
# Note: this is the LOCAL listener's secret, different from the Dashboard's.
```

---

## Build & Deploy

### Build

```bash
# Frontend
cd frontend && npm run build  # Output: frontend/dist/

# Backend
cd backend && go build -o server ./cmd/server/

# Docker (both in one image)
docker build -t eneba-marketplace .
```

### Docker Multi-stage Build

| Stage | Image | Purpose |
|-------|-------|---------|
| `frontend-builder` | `node:22-alpine` | `npm ci` + `npm run build` |
| `backend-builder` | `golang:1.24-alpine` | `go build` for server, migrate, seed |
| Runtime | `alpine:3.20` | Copies binaries + `frontend/dist` + `migrations/` |

### Render Deployment

The project uses a single Docker web service (`render.yaml`):

```
Type: web_service
Runtime: docker
Plan: free (Frankfurt)
Dockerfile: ./Dockerfile
```

**Env vars to set manually in Render Dashboard:**

| Variable | Source |
|----------|--------|
| `DATABASE_URL` | From attached Postgres DB (Connect → internal string) |
| `JWT_SECRET` | Generate: `python3 -c "import secrets; print(secrets.token_hex(32))"` |
| `STRIPE_SECRET_KEY` | From Stripe Dashboard (`sk_test_...`) |
| `STRIPE_WEBHOOK_SECRET` | From Stripe webhook endpoint settings |
| `MIGRATIONS_DIR` | `/migrations` |

**Stripe webhook:** In Stripe Dashboard → Webhooks → Add endpoint:
```
URL: https://<your-app>.onrender.com/api/stripe/webhook
Events: checkout.session.completed
```

---

## Testing

```bash
# Backend (all levels)
cd backend
go test ./... -v               # Unit + integration (needs DATABASE_URL)

# Frontend
cd frontend
npm test                       # Vitest, 5 tests
npm run build                  # TypeScript check + production build

# CI
# .github/workflows/ci.yml runs Go vet, Go tests with Postgres service, frontend build
```

### Current test counts

| Suite | Tests | Status |
|-------|-------|--------|
| Backend service | 7 | ✅ |
| Backend store | 10 | ✅ |
| Backend handler (integration) | 15 | ✅ |
| Frontend | 5 | ✅ |
| `go vet ./...` | — | ✅ |
| `npm run build` | — | ✅ |

---

## Security

| Control | Implementation |
|---------|---------------|
| Password hashing | bcrypt with cost ≥ 12 (`golang.org/x/crypto`) |
| JWT auth | HS256, 15min access tokens (in-memory), 7d refresh tokens (httpOnly cookie) |
| Rate limiting | 5 login attempts/min/IP, 3 registrations/hour/IP |
| SQL injection | Allowlist pattern for sort/filter columns; parameterised queries |
| IDOR protection | Ownership scoped in SQL (`WHERE user_id = $current_user`) |
| Digital keys | `crypto/rand` — unpredictable, non-sequential |
| Secrets hygiene | `.env` in `.gitignore`, no hardcoded fallbacks, startup validation |
| Account enumeration | Generic "invalid email or password" on login failure |
| Webhook verification | Stripe signature verified via HMAC-SHA256 over `timestamp.payload` |
| Timestamp tolerance | Webhook events older than 5 minutes rejected |