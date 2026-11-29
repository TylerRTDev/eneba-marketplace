# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Integration Tests (handler tests)

#### Added
- 15 new integration tests against live PostgreSQL database
- Auth: register success, duplicate email, invalid input (4 cases), login with enumeration prevention, auth middleware (valid/no token/invalid), refresh token
- Products: list with filters (7 cases), get by slug (found, not found, empty), categories, filter options
- Search: fuzzy match (6 cases: exact, typo, partial, lowercase, no match), empty query, results format
- Cart/checkout: requires auth, add and view, empty cart, remove item
- Test helper with automatic test data cleanup between runs
- Fixed migration 002 (removed duplicate schema_tracking INSERT) — cart_items table now created correctly

### Task 17 — Stripe Checkout Integration
### Task 18 — Frontend UI Redesign (Eneba Design Alignment)
### Task 19 — Account Page (Orders, Settings, Profile)

#### Added (Task 17)
- Stripe test-mode payment integration replacing simulated payment
- PaymentIntent creation on checkout
- Stripe Elements/Checkout payment form in frontend
- Webhook endpoint for payment confirmation (optional)

#### Added (Task 18)
- Comprehensive frontend UI redesign aligning with eneba.com design reference
- Refined typography, color palette, spacing, and component design
- Horizontal scrolling product rows, redesigned cards, header, and footer
- Micro-interactions, loading animations, responsive layout
- Full mobile responsive support with filter drawer

#### Added (Task 19)
- Account page with profile summary and password change form
- Order history list and order detail view with digital keys
- Backend password change endpoint
- Loading skeletons, empty states, auth gating

### Stripe Webhook Resolution

#### Root Causes (in order of discovery)
1. **Hardcoded empty webhook secret** — `webhook.ConstructEvent(payload, sigHeader, "")` always rejected every webhook regardless of the env var. Fixed by reading `os.Getenv("STRIPE_WEBHOOK_SECRET")`.
2. **API version mismatch** — SDK v79.12.0 pins API version `2024-06-20`, but Stripe sends events with `2025-05-28.basil`. `ConstructEvent` rejected events even with valid signatures. Fixed by using `ConstructEventWithOptions` with `IgnoreAPIVersionMismatch: true`.
3. **Foreign key violation in CompleteOrder** — `order_items.offer_id REFERENCES offers(id)` rejected `offer_id = 0` placeholder. Fixed by creating order_items in `CreatePendingOrder` (no keys), then updating them with generated keys in `CompleteOrder`.
4. **Error hiding** — All webhook errors were reported as `"invalid signature"`, masking the real cause. Now the handler returns the actual error.

### Task 17a — feat/stripe-checkout

#### Added
- Stripe Checkout Session creation on checkout (`POST /api/checkout`)
- Stripe webhook endpoint (`POST /api/stripe/webhook`) handling `checkout.session.completed`
- `CreatePendingOrder` — order created as `pending`, stock reserved
- `CompleteOrder` — marks order `paid`, generates digital keys (on webhook)
- Frontend redirects to Stripe hosted checkout page
- Updated Dockerfile (multi-stage: frontend build + Go build)
- Production static file serving via Go backend with SPA fallback
- `.env.example` updated with `STRIPE_WEBHOOK_SECRET`
- `.env` recreated with Stripe test keys (gitignored)

### Task 14 - feat/eneba-styling

#### Changed
- Comprehensive design system with CSS custom properties (design tokens)
- Refined dark theme palette: `--bg-primary`, `--bg-card`, `--bg-input`, `--accent`, etc.
- Typography: system font stack with proper weights and sizes
- All components restyled: header, auth forms, product cards, filters, tables, buttons
- Product cards: hover lift effect with shadow and border transition
- Offers table: row hover highlight
- Cart items: hover border highlight
- Order cards: expandable accordion with status badges
- Buttons: hover, active (scale), and disabled states
- Skeleton loading: shimmer animation with proper background colors
- Footer added to all pages
- Responsive breakpoints for mobile (filter drawer, condensed tables)
- Input and select focus states with accent border
- Documented via CSS variables at the top of App.css

### Task 12 & 13 - feat/checkout-ui

#### Added
- Cart page: view items, remove items, total display
- Add to Cart button wired on product page (redirects to auth if not logged in)
- Checkout flow: place order → order confirmation with order ID
- Order history page: list orders, expand to view digital keys with copy button
- Loading skeletons, empty states, error handling for all commerce pages
- Header links: Cart and Account for authenticated users

### Task 11 - feat/cart-checkout-api

#### Added
- Cart: add/remove items, view cart with total (protected, user-scoped)
- Checkout: creates order, decrements stock, clears cart (transactional)
- Digital keys: generated with `crypto/rand`, format `ENB-XXXX-XX-XX-XX`
- Order history: list orders, view single order with keys
- Ownership enforced in SQL (`WHERE user_id = $1` — not post-fetch)
- Migration `002_cart_and_orders`: cart_items table with unique constraint
- 4 new tests: key format, uniqueness, non-sequential, empty cart path

### Task 10 - feat/homepage-ui

#### Added
- Dynamic homepage fetching blocks from `/api/homepage`
- Banner block with hero section from featured products
- Product list blocks for Best Sellers, Deals, Gift Cards, Upcoming
- Each block renders its own component based on `type`
- Loading skeleton matching page layout
- Error state with fallback prompt
- Empty state when no blocks returned

### Task 9 - feat/homepage-api

#### Added
- `GET /api/homepage` returns 5 dynamic blocks: Featured (banner), Best Sellers, Deals, Popular Gift Cards, Upcoming Games
- Each block sourced from its own database query — nothing hardcoded
- Banner slides from featured products with image, link, title
- Best sellers sorted by offer count
- Deals filtered by min price < 15
- Gift cards by category
- All blocks have type, title, content, and enabled flag

### Task 8 - feat/search-ui

#### Added
- Search results page at `/search?q=term`
- Header search bar submits on Enter → navigates to search results
- Search results displayed in product grid format
- Uses raw fetch for search API (avoids type mismatch)
- No results state and error state handled

### Task 7 - feat/search-backend

#### Added
- `GET /api/search?q=term` — ranked product search with pg_trgm
- Three similarity functions combined: `similarity()`, `word_similarity()`, `strict_word_similarity()`
- ILIKE fallback for exact/prefix matching
- Results ordered by similarity descending
- Max 20 results per query
- Empty/missing `q` param returns 400
- Empty results returns empty array (not error)

### Task 6 - feat/product-page

#### Added
- Product detail page with image, title, description, price summary
- Breadcrumb navigation (Home > Store > Product)
- Multi-seller offer comparison table with prices, region, platform, stock
- Add to Cart button per offer (placeholder for Task 11)
- Loading skeleton state
- 404 state for unknown products

### Task 5 - feat/catalog-frontend

#### Added
- Product grid with card layout and loading skeletons
- Filter sidebar: platform, region, type, sort, price range
- Pagination controls with page numbers and prev/next
- URL sync — filter state reflected in query params (shareable/bookmarkable)
- Mobile filter drawer with overlay
- Empty state when no products match filters
- Client-side routing for catalog page

### Task 4 - feat/product-catalog-api

#### Added
- GET /api/products — paginated product list with filters (platform, region, type, price range)
- GET /api/products/{slug} — single product with all seller offers
- GET /api/categories — category listing
- GET /api/filter-options — available platforms, regions, sorts
- Allowlist-based sort columns (prevents SQL injection in ORDER BY)
- Parameterised queries for all filter values
- Pagination metadata (page, per_page, total, total_pages)
- 400/404 error responses for invalid inputs or missing products

### Task 3 - feat/auth-api-ui

#### Added
- Backend auth endpoints: register, login, refresh, logout, me
- bcrypt password hashing (cost ≥ 12 via `golang.org/x/crypto`)
- JWT token generation: access token (15min) + refresh token (7d)
- JWT auth middleware for protected routes
- Rate limiting: 5 login/min, 3 registrations/hour per IP
- Frontend auth context (in-memory token, sessionStorage for persistence)
- Login and registration forms with validation
- Protected route wrapper component
- Account enumeration prevention (generic error on login)

### Task 2 - feat/database-schema

#### Added
- PostgreSQL schema: users, categories, products, sellers, offers, orders, order_items
- `pg_trgm` extension with GIN index on product name for fuzzy search
- Up/down migration files in `backend/migrations/`
- Migration runner (`backend/cmd/migrate/`) with tracking table
- Seed data script (`backend/cmd/seed/`) — 10 products, 4 sellers, 6 categories
- Database connection wired into server with health check integration
- `github.com/lib/pq` PostgreSQL driver dependency

### Initial Added

- Initial project scaffold: React+TypeScript frontend, Go backend, PostgreSQL
- Marketplace catalog with filtering, sorting, and pagination
- Global search with typo-tolerant fuzzy matching
- Dynamic homepage assembled from backend service blocks
- Product detail page with multi-seller offer comparison
- Authentication (registration, login, JWT session)
- Shopping cart, simulated checkout, and digital key delivery
- Order history for authenticated users
- Eneba-inspired dark theme styling
- Unit, integration, E2E, and performance test suites
- CI pipeline via GitHub Actions
- Render deployment configuration

### Task 1 - feat/scaffold-project

- Go 1.24 module with health check endpoint at `/api/health`
- React+Vite+TypeScript frontend scaffold (Vite template, build tooling)
- Backend directory structure: `cmd/server/`, `internal/` (handler, middleware, model, store, service)
- GitHub Actions CI workflow (Go vet + test, frontend lint + build)
- Dockerfile for multi-stage Go backend build (alpine runtime)
- Render deployment configuration (render.yaml with web service + PostgreSQL)
- `.gitignore` with project-specific exclusions (Go binaries, node_modules, .env, dist)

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