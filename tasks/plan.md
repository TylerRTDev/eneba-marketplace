# Implementation Plan: Eneba Marketplace

## Overview

A digital game key marketplace web application styled after eneba.com. Buyers browse a catalog of products, search with typo-tolerant fuzzy matching, compare offers from multiple sellers, purchase via simulated checkout, and receive digital keys.

## Architecture Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Frontend | React + TypeScript (Vite) | Required by spec; Vite for fast dev/build |
| Backend | Go (net/http + chi router) | Chosen by user; excellent perf, simple deploy binary |
| Database | PostgreSQL | pg_trgm extension for typo-tolerant search; well-supported on Render |
| API style | REST | Simpler to implement and test than GraphQL for this scope |
| Auth | JWT (access + refresh tokens), in-memory access token, httpOnly refresh cookie, rotation on refresh | Access token: 15min expiry. Refresh token: 7d, rotated on each use, old one invalidated |
| Password hashing | bcrypt with cost ≥ 12 | Industry standard; prevents offline cracking of stored hashes |
| Search | PostgreSQL pg_trgm + trigram indexes, allowlist-based sort/filter params | GIN indexes for perf; allowlist prevents SQL injection via dynamic column names |
| Payment | Stripe test mode | Industry standard, solid test mode |
| Deployment | Render (free tier) | Chosen by user |
| Testing | Go test + Vitest/RTL + Playwright + k6 | Unit, integration, E2E, and perf in parallel tracks |
| CI | GitHub Actions | Runs all test suites on push/PR |

## Phases and Tasks

### Phase 1: Foundation
- Task 1: Project scaffolding — Go module, React+Vite app, directory structure, CHANGELOG
- Task 2: Database schema + migrations — products, categories, sellers, offers, users, orders, order_items
- Task 3: Authentication — registration/login API + JWT middleware + login/register UI

### Phase 2: Core Catalog
- Task 4: Product catalog API — CRUD, filtering (platform, region, price), sorting, pagination
- Task 5: Catalog frontend — product grid, sidebar filters, sort controls, pagination
- Task 6: Product page — product details, multi-seller offer comparison table

### Phase 3: Search
- Task 7: Fuzzy search backend — pg_trgm indexes, search endpoint with typo tolerance
- Task 8: Global search UI — search bar in header, results overlay/page

### Phase 4: Homepage
- Task 9: Homepage API — dynamic block endpoints (banner, best sellers, deals) from separate handlers
- Task 10: Homepage frontend — block-based layout rendering API responses

### Phase 5: Commerce
- Task 11: Cart + Checkout API — add/remove items, place order, payment simulation
- Task 12: Checkout UI — cart page, checkout form, payment flow, key delivery display
- Task 13: Order history — API + UI for authenticated users

### Phase 6: Polish & Ship
- Task 14: Eneba styling pass — colors, typography, spacing, dark theme from design reference
- Task 15: Deployment to Render — Dockerfile/render.yaml, env config, seed data
- Task 16: Final testing sweep — full test suite pass, manual QA

### Phase 7: Extension & Refinement
- Task 17: Stripe checkout integration — replace simulated payment with real Stripe test-mode
- Task 18: Frontend UI redesign — comprehensive visual alignment to eneba.com design reference
- Task 19: Account page — orders view, order detail, settings, password change

### Parallel Testing Tracks
| Track | ID | Description |
|-------|----|-------------|
| Unit tests (backend) | T1 | Go `testing` package — models, handlers, middleware |
| Unit tests (frontend) | T2 | Vitest + React Testing Library — components, hooks |
| Integration tests | T3 | Go httptest — API endpoint end-to-end tests with test DB |
| E2E tests | T4 | Playwright — critical user flows (browse → view → cart → checkout) |
| Performance tests | T5 | k6 or Go benchmark — catalog search, product page, checkout throughput |

## Dependency Graph

```
Task 1 (scaffold)
   │
   ├── Task 2 (schema) ─── T1/T2/T3 (test setup)
   │       │
   │       ├── Task 3 (auth) ─── Task 13 (order history)
   │       │
   │       ├── Task 4 (catalog API) ─── Task 5 (catalog UI)
   │       │       │                        │
   │       │       ├── Task 6 (product page) │
   │       │       └── Task 7 (search API) ──┼── Task 8 (search UI)
   │       │                                 │
   │       ├── Task 9 (homepage API) ─────── Task 10 (homepage UI)
   │       │
   │       └── Task 11 (checkout API) ───── Task 12 (checkout UI)
   │
   └── Task 14 (styling) ─── Task 15 (deploy) ─── Task 16 (final sweep)
```

## Risks and Mitigations

| Risk | Mitigation |
|------|------------|
| Render free tier cold starts | Acceptable; document as known limitation |
| pg_trgm performance on large dataset | Add GIN indexes; consider pagination limits |
| Payment simulation accuracy | Stripe test mode is faithful to production |
| Eneba design match subjective | Capture reference; iterate with user feedback |
| SQL injection via dynamic sort/filter | Allowlist mapping for all column names; never interpolate user input |
| Weak password hashing | Mandate bcrypt (cost ≥ 12) in code review gate |
| Token theft from localStorage | Access tokens in-memory only; refresh tokens in httpOnly cookie |
| Brute-force auth endpoints | Rate limiting: 5/min login, 3/hour register per IP |
| Secrets committed to repo | .env in .gitignore, no hardcoded fallbacks, env var validation at startup |
| Predictable digital key enumeration | crypto/rand generation, not math/rand |