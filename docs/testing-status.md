# Testing Status — Eneba Marketplace

**Updated:** 2026-11-29
**Branch:** main

## Current Test Results

| Suite | Tests | Status |
|-------|-------|--------|
| Go: auth service | 7 | ✅ All pass |
| Go: product store | 4 | ✅ All pass |
| Go: search store | 2 | ✅ All pass |
| Go: homepage store | 2 | ✅ All pass |
| Go: order/cart store | 5 | ✅ All pass |
| Go: handler (integration) | 15 | ✅ All pass |
| Frontend: auth context | 5 | ✅ All pass |
| `go vet ./...` | — | ✅ Clean |
| `npm run build` | — | ✅ Clean |

**Total: 37 tests, 0 failures, 0 errors**

## Test Track Status

### T1: Backend Unit Tests (11 tests) ✅
- Auth: bcrypt hashing, JWT gen/validation, refresh tokens, edge cases
- Store: sort allowlist validity, SQL injection resistance, filter defaults
- Search: query format, limit bounds
- Digital keys: format, uniqueness, non-sequential

### T2: Frontend Unit Tests (5 tests) ✅
- AuthContext: initial state, login, logout, loading state, error handling

### T3: Integration / API Tests (15 tests) ✅
Requires live PostgreSQL (`DATABASE_URL` env var). Tests run against the database and clean up test data between runs.

| Area | Tests | What's covered |
|------|-------|----------------|
| Auth | 6 | Register (success, duplicate, invalid), Login (success, enumeration), Auth middleware, Refresh |
| Products | 3 | List with filters (7 combos), Get by slug (found/not found/empty), Categories, FilterOptions |
| Search | 3 | Fuzzy match (6 cases), empty query, result format |
| Cart | 4 | Requires auth, add + view, empty cart checkout, remove non-existent |

### T4: E2E Tests (Playwright) ⏳ Not started
Blocked by: Full UI flow stabilization.

### T5: Performance Tests (k6) ⏳ Not started
Manual trigger.

## CI Pipeline Status

| Job | Status |
|-----|--------|
| `go vet ./...` | ✅ Configured |
| `go test ./... -v` | ✅ Configured (Postgres 16 service) |
| `npm ci` + `npm run build` | ✅ Configured |

## Blockers

- Integration tests need PostgreSQL running (Docker or local). CI has it configured.
- E2E tests need Playwright installed and full UI flow stable.
- Performance tests need k6 installed.