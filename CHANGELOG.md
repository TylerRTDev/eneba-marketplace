# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Task 1–16 — Core Marketplace

#### Added
- Go 1.24 backend with PostgreSQL database (7 tables, pg_trgm fuzzy search)
- React + TypeScript frontend (Vite, production build)
- REST API: products (filters, sort, paginate), categories, search (typo-tolerant)
- Auth: register, login, JWT access+refresh tokens, bcrypt hashing, rate limiting
- Dynamic homepage assembled from 5 database-sourced blocks
- Product page with multi-seller offer comparison table
- Cart, checkout, digital key delivery with `crypto/rand`
- Order history with expandable cards and key copy
- Account page: profile, orders, password change
- 15 integration tests + 16 unit tests (Go + Vitest)
- Eneba-inspired dark theme with CSS design tokens
- CI pipeline (GitHub Actions) + Docker multi-stage build

### Task 17 — Stripe Checkout Integration

#### Added
- Stripe Checkout Session creation on checkout (`POST /api/checkout`)
- Order created as `pending` — stock reserved immediately
- Frontend redirects to Stripe's hosted checkout page
- Webhook endpoint `POST /api/stripe/webhook` handles `checkout.session.completed`
- `CompleteOrder` transitions order from `pending` → `paid`, generates digital keys
- Checkout success page with polling for order completion

#### Stripe Webhook Resolution (4 root causes found & fixed)

| # | Issue | Fix |
|---|-------|-----|
| 1 | Webhook secret hardcoded to `""` | `ConstructEvent` now reads `os.Getenv("STRIPE_WEBHOOK_SECRET")` |
| 2 | SDK API version `2024-06-20` vs Stripe `2025-05-28.basil` | Added `IgnoreAPIVersionMismatch: true` via `ConstructEventWithOptions` |
| 3 | `order_items.offer_id` FK violated by `offer_id = 0` | `CreatePendingOrder` inserts real order_items (no keys); `CompleteOrder` updates them |
| 4 | All webhook errors hidden behind `"invalid signature"` | Handler now returns the actual Stripe SDK error |

#### Acceptance confirmed
- [x] Test card `4242 4242 4242 4242` — purchase completes successfully
- [x] `checkout.session.completed` webhook → order `paid` → keys generated
- [x] Full flow: browse → cart → Stripe → webhook → order history → keys visible

### Task 18 — Frontend UI Redesign (Eneba Design Alignment)

#### Added
- Comprehensive CSS design system with custom properties (design tokens)
- Refined dark theme palette: `--bg-primary`, `--bg-card`, `--bg-input`, `--accent`, etc.
- Typography: system font stack with proper weights and sizes
- All components restyled: header, auth forms, product cards, filters, tables, buttons
- Product cards: hover lift effect with shadow and border transition
- Offers table, cart items, order cards: hover highlight states
- Buttons: hover, active (scale), and disabled states
- Skeleton loading: shimmer animation with proper background colors
- Footer added to all pages
- Responsive breakpoints for mobile (filter drawer, condensed tables)
- CSS architecture documented in `docs/css-approach.md`

### Task 19 — Account Page (Orders, Settings, Profile)

#### Added
- Account page with tabbed navigation: Profile, Orders, Settings
- Profile tab: email display, member since date, sign out
- Orders tab: order history with expandable cards and key copy
- Settings tab: password change form with current/new/confirm validation
- Backend: `PUT /api/auth/password` endpoint with current password verification
- Account page is fully auth-gated
- Responsive layout: sidebar navigation on desktop, horizontal tabs on mobile

### Post-MVP UI Fixes

- Stock indicator: `In Stock` label on product cards
- Placeholder images: SVG placeholder for products without `image_url`
- Account form labels: dark text (`#555`) on light account background
- Order history restyled: white cards, gray borders, light status badges for account light theme

### Security

- Password hashing: bcrypt with cost ≥ 12 mandated in architecture
- JWT access tokens (15min, in-memory only) + refresh tokens (7d, httpOnly cookie, rotation on refresh)
- Rate limiting: 5 login attempts/min/IP, 3 registrations/hour/IP
- SQL injection prevention: allowlist pattern for all sort/filter column names
- IDOR protection: ownership baked into SQL queries (`WHERE user_id = $current_user`), no post-fetch checks
- Digital keys generated with `crypto/rand` (unpredictable, no sequential patterns)
- Secrets hygiene: `.env` in `.gitignore`, no hardcoded fallbacks, env var validation at startup
- Account enumeration prevention: generic error messages on login failure
- Stripe webhook signature verification — HMAC-SHA256 over `timestamp.payload`
- Webhook event timestamp checked against 5-minute tolerance window