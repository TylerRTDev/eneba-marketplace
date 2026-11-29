# Eneba Marketplace — Task List

## Phase 1: Foundation

### Task 1: Project Scaffolding
**Description:** Initialize Go module, React+Vite+TypeScript app, directory structure, CHANGELOG, CI config, and development tooling.

**Acceptance criteria:**
- [ ] Go module initialized with `go.mod`
- [ ] React+Vite+TypeScript app boots with `npm run dev`
- [ ] `backend/` and `frontend/` directory structure established
- [ ] CHANGELOG.md populated with initial entries
- [ ] .gitignore created (Go binaries, node_modules, .env, dist/)
- [ ] GitHub Actions CI config runs lint + test on push
- [ ] Render config (render.yaml or Dockerfile) scaffolded

**Dependencies:** None

**Estimated scope:** Medium (3-5 files)

### Task 2: Database Schema + Migrations
**Description:** Design and implement PostgreSQL schema with migrations. Core tables: users, categories, products, sellers, offers, orders, order_items. Enable pg_trgm extension for search.

**Acceptance criteria:**
- [ ] Migration files create all core tables with constraints
- [ ] Users table with email (unique), password hash, created_at
- [ ] Products table with name, description, slug, category_id, images, metadata
- [ ] Sellers table with name, contact info
- [ ] Offers table linking product + seller with price, region, platform, stock
- [ ] Orders + order_items tables with status tracking
- [ ] pg_trgm extension enabled; GIN indexes on product name
- [ ] Seed data script populates sample products, categories, sellers, offers
- [ ] Down migrations available

**Dependencies:** Task 1

**Estimated scope:** Large (5-8 files)

### Task 3: Authentication — API + UI
**Description:** Implement user registration and login with JWT. Backend: register, login, refresh, and JWT auth middleware. Frontend: registration form, login form, auth context, protected route wrapper.

**Acceptance criteria:**
- [ ] POST /api/auth/register creates user with bcrypt-hashed password (cost ≥ 12)
- [ ] POST /api/auth/login returns JWT access token (15min expiry) + refresh token (7d expiry)
- [ ] Access token stored in React state / context only (never localStorage)
- [ ] Refresh token stored in httpOnly, Secure, SameSite=Strict cookie
- [ ] POST /api/auth/refresh rotates refresh token (old one invalidated after use)
- [ ] POST /api/auth/logout clears refresh cookie
- [ ] Password hashing uses `golang.org/x/crypto/bcrypt` — no MD5, SHA1, or plain SHA256
- [ ] Rate limiting: 5 login attempts per IP per minute, 3 registrations per IP per hour
- [ ] JWT middleware protects /api/me, /api/orders, /api/checkout, /api/cart
- [ ] Registration form validates email + password (min 8 chars) + confirmation
- [ ] Login form authenticates and stores token in memory
- [ ] Auth context provides current user state app-wide
- [ ] Protected routes redirect to login when unauthenticated
- [ ] Account enumeration prevention: login returns same error for invalid email or wrong password
- [ ] Error messages shown for invalid credentials / duplicate email (generic for login)

**Dependencies:** Task 2

**Estimated scope:** Medium (3-5 files)

### Checkpoint: Foundation
- [ ] User can register, log out, and log back in
- [ ] Database migrations run cleanly up and down
- [ ] All tests pass
- [ ] CI pipeline green

---

## Phase 2: Core Catalog

### Task 4: Product Catalog API
**Description:** REST API for browsing products with filtering, sorting, and pagination. Supports filters: platform, region, type, genre, price range. Sort: price, date, popularity, alphabet.

**Acceptance criteria:**
- [ ] GET /api/products returns paginated product list
- [ ] Query params for filter (platform, region, type, genre, min_price, max_price)
- [ ] Query params for sort (price_asc, price_desc, newest, popular, name_asc, name_desc)
- [ ] GET /api/products/:slug returns single product with all offers
- [ ] GET /api/categories returns available categories and filter options
- [ ] Response includes pagination metadata (page, per_page, total, total_pages)
- [ ] Invalid filter values return 400 with helpful error
- [ ] PostgreSQL queries use parameterised statements (no SQL injection)
- [ ] Sort and filter column names use an allowlist map — never interpolate user input into SQL identifiers
- [ ] Allowlist pattern: `?sort=price_asc` maps to `"price ASC"` via a fixed map, not string concatenation

**Dependencies:** Task 2

**Estimated scope:** Medium (3-5 files)

### Task 5: Catalog Frontend
**Description:** Product grid page with sidebar filters, sort dropdown, and pagination. Matches eneba.com store layout.

**Acceptance criteria:**
- [ ] Product grid displays product cards (image, name, price range, platform)
- [ ] Sidebar filters: platform, region, genre, type, price range slider
- [ ] Sort dropdown with all sort options
- [ ] Pagination controls (page numbers, prev/next)
- [ ] Filter state reflected in URL query params (shareable/bookmarkable)
- [ ] Loading skeleton shown while fetching
- [ ] Empty state shown when no results match filters
- [ ] Mobile: filters collapse into a drawer/modal

**Dependencies:** Task 4

**Estimated scope:** Medium (3-5 files)

### Task 6: Product Page
**Description:** Single product page showing details, image gallery, and multi-seller offer comparison table.

**Acceptance criteria:**
- [ ] Product title, description, images, platform, region displayed
- [ ] Offer comparison table shows: seller name, price, stock status, region
- [ ] "Add to cart" button per offer
- [ ] Related products section at bottom
- [ ] Breadcrumb navigation
- [ ] Loading state while fetching product data
- [ ] 404 state for unknown products

**Dependencies:** Task 4

**Estimated scope:** Medium (3-5 files)

### Checkpoint: Catalog
- [ ] User can browse products, apply filters, sort, paginate
- [ ] User can view product details and compare seller offers
- [ ] URL params preserved on page reload
- [ ] Integration tests pass for catalog API

---

## Phase 3: Search

### Task 7: Fuzzy Search Backend
**Description:** Search endpoint using PostgreSQL pg_trgm for typo-tolerant and partial-name matching. Returns ranked results.

**Acceptance criteria:**
- [ ] GET /api/search?q=term returns ranked product matches
- [ ] pg_trgm similarity or word_similarity used for ranking
- [ ] Handles typos: "minecraf" matches "Minecraft"
- [ ] Handles partial names: "craf" matches "Minecraft"
- [ ] Results include product name, slug, platform, price range, thumbnail
- [ ] Max 20 results per query
- [ ] Empty/absent query returns 400
- [ ] No results returns empty array (not error)
- [ ] GIN trgm index on product name for performance

**Dependencies:** Task 2

**Estimated scope:** Small (1-2 files)

### Task 8: Global Search UI
**Description:** Search bar in the header navbar. On submit, navigates to search results page showing matching products.

**Acceptance criteria:**
- [ ] Search input in header with placeholder text
- [ ] Submitting navigates to /search?q=term
- [ ] Search results page displays results in product grid format
- [ ] "No results" state with suggestion text
- [ ] Search input persists its value on results page
- [ ] Mobile: search icon expands to full input
- [ ] Debounced search suggestions (optional stretch goal)

**Dependencies:** Task 7

**Estimated scope:** Small (1-2 files)

### Checkpoint: Search
- [ ] Typo-tolerant search returns relevant results
- [ ] Search accessible from any page via header
- [ ] Search results display properly

---

## Phase 4: Homepage

### Task 9: Homepage API
**Description:** Backend endpoints serving dynamic blocks for the homepage. Each block type (banner, best sellers, deals, popular gift cards) has its own handler or query source.

**Acceptance criteria:**
- [ ] GET /api/homepage returns JSON with ordered block definitions
- [ ] Each block has type (banner, product_list, gift_card_list) and content
- [ ] Banner block contains slides with image URL, link, title
- [ ] Product list blocks return products with sort order (best_sellers, deals, upcoming)
- [ ] Gift card list block returns popular gift card products
- [ ] No hardcoded product data; all sourced from database queries
- [ ] Blocks can be independently enabled/disabled (toggle by type)

**Dependencies:** Task 2

**Estimated scope:** Medium (3-5 files)

### Task 10: Homepage Frontend
**Description:** Landing page that fetches homepage blocks from API and renders each block type with its own component.

**Acceptance criteria:**
- [ ] Page fetches /api/homepage on load
- [ ] Banner carousel section renders hero slides
- [ ] Product row sections (Best Sellers, Deals, etc.) render with horizontal scroll
- [ ] Gift card section renders logo grid
- [ ] Loading skeleton matches page layout structure
- [ ] Error state if homepage API fails
- [ ] Each block links to relevant catalog/search page

**Dependencies:** Task 9

**Estimated scope:** Medium (3-5 files)

### Checkpoint: Homepage
- [ ] Homepage renders dynamic blocks from API
- [ ] Changing data in DB changes homepage content
- [ ] Blocks handle loading and error states

---

## Phase 5: Commerce

### Task 11: Cart + Checkout API
**Description:** Cart management and order placement API. Cart: add/remove items, view cart. Checkout: create order, simulate payment, deliver digital key.

**Acceptance criteria:**
- [ ] POST /api/cart/add — add offer to cart (creates cart if new), scoped to authenticated user
- [ ] DELETE /api/cart/items/:id — remove item from cart, verify ownership
- [ ] GET /api/cart — view current cart with total (filtered by user_id)
- [ ] POST /api/checkout — create order from cart, mark as paid (simulated), generate digital key
- [ ] GET /api/orders — list authenticated user's orders only (user_id filter in query, not post-filter)
- [ ] GET /api/orders/:id — single order with purchased keys; verifies order.user_id == current user
- [ ] All cart/checkout endpoints require authentication
- [ ] Ownership baked into SQL: `WHERE id = $1 AND user_id = $2` — never post-fetch check
- [ ] Payment simulation: mark order as paid without real charge
- [ ] Digital key generation: uses `crypto/rand`, not `math/rand` — unpredictable, no sequential patterns
- [ ] Cart clears after successful checkout
- [ ] Stock validation before order placement (within transaction)

**Dependencies:** Tasks 2, 3

**Estimated scope:** Large (5-8 files)

### Task 12: Checkout UI
**Description:** Cart page, checkout flow, payment step, and key delivery display.

**Acceptance criteria:**
- [ ] Cart page shows items with offer details, quantity, total
- [ ] Remove item button with confirmation
- [ ] "Proceed to checkout" button (disabled if cart empty)
- [ ] Checkout form: order summary, simulated payment button
- [ ] Payment step shows loading state then success/failure
- [ ] Order confirmation page displays purchased keys (visibly, with copy button)
- [ ] Order history page lists past orders with status and keys
- [ ] Empty cart state with link to browse catalog

**Dependencies:** Tasks 3, 11

**Estimated scope:** Medium (3-5 files)

### Task 13: Order History
**Description:** Authenticated users can view their past orders and purchased keys.

**Acceptance criteria:**
- [ ] /account/orders lists all past orders (date, total, status, items)
- [ ] Each order expands to show purchased digital keys with copy button
- [ ] Pagination if > 10 orders
- [ ] Empty state: "No orders yet" with link to browse

**Dependencies:** Tasks 3, 11

**Estimated scope:** Small (1-2 files)

### Checkpoint: Commerce
- [ ] Full flow: browse → view → add to cart → checkout → receive key
- [ ] Order history shows past purchases
- [ ] Auth gating works: unauthenticated users redirected from checkout

---

## Phase 6: Polish & Ship

### Task 14: Eneba Styling Pass
**Description:** Apply eneba.com-inspired dark theme. Colors, typography, spacing, and component styling to match captured design reference.

**Acceptance criteria:**
- [ ] Dark theme with eneba-inspired color palette applied globally
- [ ] Typography matches (font family, sizes, weights)
- [ ] Product cards styled like eneba.com
- [ ] Buttons, inputs, dropdowns styled consistently
- [ ] Header and footer match eneba.com layout
- [ ] Responsive: works on mobile, tablet, desktop
- [ ] CSS/styling approach documented (Tailwind, CSS Modules, styled-components, or plain CSS)

**Dependencies:** Tasks 5, 6, 8, 10, 12, 13

**Estimated scope:** Medium (3-5 files)

### Task 15: Deployment to Render
**Description:** Containerize and deploy the application to Render free tier. Configure environment variables, database provisioning, and CI/CD.

**Acceptance criteria:**
- [ ] Dockerfile for Go backend (multi-stage build, minimal image)
- [ ] Static build for React frontend (served via Go or separate Render service)
- [ ] render.yaml or Render Dashboard config for PostgreSQL + web service
- [ ] Environment variables configured (DATABASE_URL, JWT_SECRET, etc.)
- [ ] .env is in .gitignore (no secrets committed)
- [ ] .env.example committed with placeholder values only
- [ ] No hardcoded secret fallbacks in code — fail at startup if required env vars missing
- [ ] Startup validation logs all missing env vars before exiting
- [ ] Seed data runs on first deploy
- [ ] App accessible at public URL
- [ ] Health check endpoint returns 200

**Dependencies:** Task 1

**Estimated scope:** Medium (3-5 files)

### Task 16: Final Testing Sweep
**Description:** Run full test suite, verify all acceptance criteria, manual QA walkthrough of critical flows.

**Acceptance criteria:**
- [ ] All Go unit tests pass
- [ ] All frontend unit tests pass
- [ ] All integration tests pass
- [ ] All E2E tests pass
- [ ] Manual QA: register → browse → filter → search → view product → add to cart → checkout → view order
- [ ] Performance tests within acceptable thresholds
- [ ] No console errors in browser
- [ ] All acceptance criteria from previous tasks verified

**Dependencies:** All Phase 1-6 tasks

**Estimated scope:** Medium (3-5 files)

---

## Phase 7 — Stripe Checkout

### Task 17a — Stripe Backend: PaymentIntent + Webhook
**Description:** Create a Stripe PaymentIntent on checkout and handle the webhook that confirms payment. Uses Stripe test mode.

**Acceptance criteria:**
- [ ] `STRIPE_SECRET_KEY` and `STRIPE_WEBHOOK_SECRET` configured as env vars
- [ ] `POST /api/checkout` creates a Stripe PaymentIntent with the cart total
- [ ] PaymentIntent ID returned to frontend along with client secret
- [ ] `POST /api/stripe/webhook` endpoint verifies Stripe signature and handles `payment_intent.succeeded` event
- [ ] Order status updated from `pending` to `paid` only on webhook confirmation
- [ ] Digital key generated only after payment is confirmed
- [ ] Webhook secret verification prevents replay and forgery
- [ ] Failed/cancelled PaymentIntent marks order as `cancelled`
- [ ] Integration test: mock Stripe API to verify full flow
- [ ] No real money — Stripe test mode keys only

**Dependencies:** Task 11, Task 12

**Estimated scope:** Medium (4-6 files)

### Task 17b — Stripe Checkout: Redirect to Stripe + Return
**Description:** Replace simulated payment with Stripe Checkout redirect flow. User clicks "Proceed to Checkout" → redirected to Stripe's hosted page → completes payment → redirected back to the app.

**Acceptance criteria:**
- [ ] `POST /api/checkout` creates a Stripe Checkout Session (not just PaymentIntent)
- [ ] Session includes `success_url` and `cancel_url` pointing to the app
- [ ] Backend returns the Checkout Session URL to the frontend
- [ ] Frontend redirects the user to `https://checkout.stripe.com/...`
- [ ] User completes payment on Stripe's hosted page (no card form in the app)
- [ ] Stripe redirects back to `success_url` on completion
- [ ] Stripe redirects back to `cancel_url` if user cancels
- [ ] Success page shows order confirmation and digital keys
- [ ] Cancel page returns to cart with items intact
- [ ] Webhook handles `checkout.session.completed` to confirm payment
- [ ] Order status transitions: `pending` → `paid` (on webhook) or `cancelled`
- [ ] Stripe Checkout auto-accepts test cards — no manual card entry needed

**Dependencies:** Task 17a

**Estimated scope:** Medium (3-5 files)

### Task 17c — Stripe Testing & Edge Cases
**Description:** Test the Stripe integration end-to-end using test card numbers and edge cases.

**Acceptance criteria:**
- [ ] Purchase completes with test card `4242 4242 4242 4242`
- [ ] Purchase requires authentication with `4000 0025 0000 3155`
- [ ] Purchase declined with `4000 0000 0000 0002`
- [ ] Insufficient funds: `4000 0000 0000 9995`
- [ ] Expired card: `4000 0000 0000 0069`
- [ ] Full cart flow → Stripe payment → webhook → order paid → keys visible
- [ ] Order shows as `pending` until webhook confirms
- [ ] Cancelled/expired PaymentIntent resets cart stock
- [ ] Duplicate webhook events are idempotent (same order not paid twice)
- [ ] Stripe test mode banner displayed in checkout footer

**Dependencies:** Task 17b

**Estimated scope:** Small (1-2 files)

---

## Phase 8 — UI & Account Refinement

### Task 18 — Frontend UI Redesign (Eneba Design Alignment)

**Description:** Comprehensive frontend UI rework to match eneba.com design reference more closely. Includes typography, spacing, component design, interactions, and responsive layout.

**Acceptance criteria:**
- [ ] Typography matches eneba.com (font family, sizes, weights, letter-spacing)
- [ ] Color palette refined against captured design reference
- [ ] Product cards redesigned to match eneba.com card style and proportions
- [ ] Header and footer redesigned to match eneba.com layout and styling
- [ ] Banner/carousel component for homepage hero
- [ ] Horizontal scrolling product rows (eneba.com style)
- [ ] Filter sidebar updated to match eneba.com store filter design
- [ ] Button, input, dropdown, and table styling aligned with eneba.com
- [ ] Mobile responsive: filter drawer, card grid, header navigation
- [ ] Loading states, empty states, error states match design language
- [ ] Micro-interactions: hover states, transitions, loading animations
- [ ] CSS architecture documented with design tokens

**Dependencies:** Task 5, 6, 8, 10, 12, 14

**Estimated scope:** Large (5-8 files)

#### Sub-tasks (Phase Post-MVP Fixes)
- [ ] **Stock indicator** — Show `In Stock` / `Out of Stock` on product cards and product page so users know availability
- [ ] **Placeholder images** — Add visual SVG placeholder for products without `image_url` (prevents empty image areas)
- [ ] **Account form label color** — Change password form labels use dark text (`#555`) on the light account background, inputs use `#fff` bg
- [ ] **Order history restyle** — Re-styled for light account theme: white cards, gray borders, light status badges, dark text throughout

### Task 19 — Account Page (Orders, Settings, Profile)
**Description:** Build a dedicated account page for authenticated users with order history view, order detail view, and account settings (email, password change).

**Acceptance criteria:**
- [ ] `/account` page shows user profile summary (email, member since date)
- [ ] `/account/orders` lists all past orders with date, total, status
- [ ] `/account/orders/:id` shows order detail with purchased items and digital keys
- [ ] `/account/settings` shows email (read-only) and password change form
- [ ] Password change: current password + new password + confirm, with validation
- [ ] Loading skeleton for all sections
- [ ] Empty state when no orders exist
- [ ] Auth-gated: unauthenticated users redirected to login
- [ ] Backend endpoint for password change (`PUT /api/auth/password`)

**Dependencies:** Task 3, Task 11, Task 13

**Estimated scope:** Medium (3-5 files)
**Description:** Comprehensive frontend UI rework to match eneba.com design reference more closely. Includes typography, spacing, component design, interactions, and responsive layout.

**Acceptance criteria:**
- [ ] Typography matches eneba.com (font family, sizes, weights, letter-spacing)
- [ ] Color palette refined against captured design reference
- [ ] Product cards redesigned to match eneba.com card style and proportions
- [ ] Header and footer redesigned to match eneba.com layout and styling
- [ ] Banner/carousel component for homepage hero
- [ ] Horizontal scrolling product rows (eneba.com style)
- [ ] Filter sidebar updated to match eneba.com store filter design
- [ ] Button, input, dropdown, and table styling aligned with eneba.com
- [ ] Mobile responsive: filter drawer, card grid, header navigation
- [ ] Loading states, empty states, error states match design language
- [ ] Micro-interactions: hover states, transitions, loading animations
- [ ] CSS architecture documented with design tokens

**Dependencies:** Task 5, 6, 8, 10, 12, 14

**Estimated scope:** Large (5-8 files)

---

## Parallel Testing Tracks

These tracks run alongside development (not sequential). Each should be integrated starting at the indicated dependency point.

### T1: Backend Unit Tests
**Description:** Go unit tests for models, handlers, middleware, and utilities.

**Start after:** Task 1

**Acceptance criteria:**
- [ ] Test suite runs with `go test ./...`
- [ ] Coverage on core business logic (models, handlers)
- [ ] Tests for password hashing and JWT generation
- [ ] Tests for product filtering and sorting logic
- [ ] Tests for order creation and stock validation

### T2: Frontend Unit Tests
**Description:** Vitest + React Testing Library tests for components, hooks, and utilities.

**Start after:** Task 1

**Acceptance criteria:**
- [ ] Test suite runs with `npm test`
- [ ] Component render tests for key components
- [ ] Hook tests for auth context and cart state
- [ ] Utility function tests

### T3: Integration / API Tests
**Description:** Go httptest-based integration tests against a test database. Cover all API endpoints end-to-end.

**Start after:** Task 2

**Acceptance criteria:**
- [ ] Tests spin up test DB with migrations
- [ ] Each endpoint tested with valid and invalid inputs
- [ ] Auth middleware tested (unauthorized, expired token, valid token)
- [ ] Cart workflow tested end-to-end via API

### T4: E2E Tests
**Description:** Playwright tests for critical user flows in a headless browser.

**Start after:** Task 13 (but can be scoped earlier for partial flows)

**Acceptance criteria:**
- [ ] Register flow: fill form, submit, see dashboard
- [ ] Browse flow: load catalog, apply filter, paginate
- [ ] Search flow: search with typos, see results
- [ ] Purchase flow: browse → view → cart → checkout → see key
- [ ] Auth gating: try checkout without login, get redirected

### T5: Performance Benchmarks
**Description:** Go benchmark tests and/or k6 scripts for endpoint performance under load.

**Start after:** Task 4

**Acceptance criteria:**
- [ ] Catalog search < 200ms p95 with 1000 products
- [ ] Product page < 100ms p95
- [ ] Checkout < 500ms p95
- [ ] k6 script for sustained load test (10 RPS for 60s)

---

## Milestone Checkpoints

### Checkpoint 1: After Tasks 1-3 (Foundation)
- [ ] User can register, log in, log out
- [ ] Database is created and migrations run
- [ ] CI pipeline passes
- [ ] Review with human before proceeding

### Checkpoint 2: After Tasks 4-6 (Catalog)
- [ ] Products browsable with filters, sorting, pagination
- [ ] Product page with multi-seller offers
- [ ] Integration tests for catalog API pass

### Checkpoint 3: After Tasks 7-10 (Search + Homepage)
- [ ] Typo-tolerant search works
- [ ] Homepage shows dynamic blocks from database
- [ ] Review with human before proceeding

### Checkpoint 4: After Tasks 11-13 (Commerce)
- [ ] Full purchase flow works end-to-end
- [ ] Order history accessible
- [ ] Auth gating works correctly

### Checkpoint 5: After Tasks 14-16 (Polish + Deploy)
- [ ] Design matches eneba.com look and feel
- [ ] App deployed and accessible at public URL
- [ ] All tests pass
- [ ] Agent chat history exported and included in deliverables
- [ ] Final review with human

## Phase 9 — Production Setup (Future)

### Task 20 — Production Environment Setup
**Description:** Push `main` branch to GitHub, create production environment, configure production secrets and domain.

**Acceptance criteria:**
- [ ] `main` branch pushed to GitHub
- [ ] Production Render service created from `main` branch
- [ ] Production Postgres database created
- [ ] All environment secrets set in Render dashboard (JWT_SECRET, STRIPE_KEYS, DATABASE_URL)
- [ ] Stripe webhook configured for production URL
- [ ] Health check endpoint verified on production
- [ ] Custom domain configured (optional)