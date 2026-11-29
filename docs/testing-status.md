# Testing Status — Eneba Marketplace

**Updated:** 2026-11-29
**Branch:** main (post-Task 4)

## Overview

Five parallel test tracks defined in [`docs/TESTING.md`](TESTING.md). This document tracks what has been verified at each stage and what remains to be written.

## Verified (informal, no test code)

The following have been verified manually during development:

| Check | Status | Notes |
|-------|--------|-------|
| Backend compiles | ✅ | `go build ./cmd/server/ ./cmd/migrate/ ./cmd/seed/` |
| Backend vet passes | ✅ | `go vet ./...` — no warnings |
| Health endpoint | ✅ | `curl /api/health` returns `{"status":"ok"}` |
| Frontend builds | ✅ | `npm run build` — clean, no errors |
| DB schema SQL syntax | ✅ | Parsed by `database/sql` |
| Migration runner builds | ✅ | `go build ./cmd/migrate/` |
| Seed script builds | ✅ | `go build ./cmd/seed/` |
| Auth handlers compile | ✅ | register, login, refresh, me endpoints |
| Auth frontend builds | ✅ | Login form, Register form, Auth context, Protected routes |
| Product catalog API compiles | ✅ | List, GetBySlug, Categories, FilterOptions |
| Sort allowlist prevents SQLi | ✅ | Allowlist map instead of string interpolation |
| Parameterised queries | ✅ | All filter values via $N placeholders |

## Test Track Status

### T1: Backend Unit Tests

**Target tool:** Go `testing`
**Start after:** Task 1 ✅ (scaffold done)
**Last run:** 2026-11-29

**Results:** ✅ 11 tests, 0 failures, 0 errors

| Test file | Tests | Coverage |
|-----------|-------|----------|
| `internal/service/auth_test.go` | 7 | Password hashing, JWT generation/validation, token refresh, edge cases |
| `internal/store/product_store_test.go` | 4 | Sort allowlist validity, SQL injection resistance, filter defaults |

**Still to write:**
- Middleware tests (auth.go, ratelimit.go)
- Handler tests (integration-style)
- Store tests with test database

### T2: Frontend Unit Tests

**Target tool:** Vitest + React Testing Library
**Start after:** Task 1 ✅ (scaffold done)
**Last run:** 2026-11-29

**Results:** ✅ 5 tests, 0 failures, 0 errors

| Test file | Tests | Coverage |
|-----------|-------|----------|
| `src/context/AuthContext.test.tsx` | 5 | Initial state, login sets user, logout clears user, loading state, login failure |

**Still to write:**
- Component render tests (ProductCard, FilterSidebar)
- API client tests

### T3: Integration / API Tests

**Target tool:** Go `httptest` + test database
**Start after:** Task 2 ✅ (schema done)
**Written:** ⏳ Not yet started

**Prerequisites to run:**
- PostgreSQL instance with `eneba_test` database
- Migrations applied to test database
**Blocked by:** No local PostgreSQL running. CI has Postgres service configured in `.github/workflows/ci.yml`.

**Planned coverage:**
- Each endpoint: valid request → correct response shape
- Each endpoint: invalid request → 400/404
- Auth middleware: no token, expired token, valid token, wrong signature
- Cart flow: add → view → remove → checkout → order created

### T4: E2E Tests

**Target tool:** Playwright
**Start after:** Task 13 (commerce complete), or partial flows earlier
**Written:** ❌ Not yet started

**Planned flows:**
- Registration → login
- Browse → filter → sort → paginate
- Search with typo → view results
- View product → add to cart → checkout → see key
- Auth gating (checkout without login redirects)

**Next action:** Write after Task 10+ (when full UI flows exist).

### T5: Performance Tests

**Target tool:** Go benchmarks + k6
**Start after:** Task 4 (catalog API)
**Written:** ❌ Not yet started

**Planned thresholds:**
- Catalog search < 200ms p95 (1000+ products)
- Product page < 100ms p95
- Checkout < 500ms p95

**Next action:** Write after Task 4 (catalog API).

---

## CI Pipeline Status

| Job | Status | Notes |
|-----|--------|-------|
| Go vet (`go vet ./...`) | ✅ Configured in CI | Runs on every push/PR |
| Go test (`go test ./... -v`) | ⚙️ Configured — no tests to run yet | Will pass once tests exist |
| Frontend build (`npm run build`) | ✅ Configured in CI | Verified locally |
| Frontend test (`npm test`) | ⚙️ Configured — no tests written yet | Will pass once tests exist |

## Blockers

- No test files exist yet — writing test suites is part of each task's acceptance criteria
- Integration tests need a PostgreSQL service running in CI (already configured in `.github/workflows/ci.yml`)
- Performance tests need k6 installed (manual trigger, not in CI)

---

> **Next update:** Before merging Task 3 (auth), this document should be updated with integration test results.