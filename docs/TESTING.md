# Test Reference — Eneba Marketplace

> Five test tracks running in parallel with development. Every test must pass before a release branch is merged.

## Test Levels

| Level | Tool | Scope | Runs in CI |
|-------|------|-------|------------|
| Backend Unit | Go `testing` | Models, handlers, middleware, services | Yes |
| Frontend Unit | Vitest + React Testing Library | Components, hooks, utilities | Yes |
| Integration | Go `httptest` | API endpoints end-to-end with test database | Yes |
| E2E | Playwright | Critical user flows in headless Chromium | Planned |
| Performance | Go benchmarks + k6 | Catalog search, product page, checkout throughput | Manual |

## Backend Unit Tests (11 tests)

**Run:** `cd backend && go test ./... -v`

| Package | Tests | Coverage |
|---------|-------|----------|
| `internal/service/` | 7 | Password hashing (bcrypt), JWT generation/validation, refresh token |
| `internal/store/` | 4 | Sort allowlist validity, SQL injection resistance, filter defaults, digital key format/uniqueness |

## Frontend Unit Tests (5 tests)

**Run:** `cd frontend && npm test` (or `npx vitest run`)

| Test file | Tests | Coverage |
|-----------|-------|----------|
| `AuthContext.test.tsx` | 5 | Initial null state, login sets user, logout clears, loading state, error handling |

## Integration Tests (15 tests)

**Run:** `cd backend && go test ./internal/handler/... -v -count=1`

**Prerequisites:** A running PostgreSQL database with `DATABASE_URL` env var set.

| Area | Tests | Coverage |
|------|-------|----------|
| Auth | 6 | Register (success, duplicate, invalid input), Login (success, enumeration prevention), Auth middleware, Refresh |
| Products | 3 | List with filters (7 combos), Get by slug (found/not found/empty) |
| Categories | 1 | Returns categories from DB |
| FilterOptions | 1 | Returns platforms, regions, sorts |
| Search | 3 | Fuzzy match (6 cases), empty query, result format |
| Cart | 4 | Requires auth, add + view, empty cart, remove non-existent |

## CI Pipeline

```yaml
# .github/workflows/ci.yml
jobs:
  backend-lint:
    - run: go vet ./...
  backend-test:
    - run: go test ./... -v
    services: postgres:16 (eneba_test DB)
  frontend-lint:
    - run: npm ci
    - run: npm run build
```

## Not yet written

| Track | Blocked by |
|-------|------------|
| E2E (Playwright) | Needs full UI flows stable |
| Performance (k6) | Manual trigger |