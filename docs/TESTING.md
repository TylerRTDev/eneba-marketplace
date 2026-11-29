# Testing Reference — Eneba Marketplace

> Five test tracks running in parallel with development. Every test must pass before a release branch is merged.

## Test Levels

| Level | Tool | Scope | Runs in CI |
|-------|------|-------|------------|
| Backend Unit | Go `testing` | Models, handlers, middleware, services | Yes |
| Frontend Unit | Vitest + React Testing Library | Components, hooks, utilities | Yes |
| Integration | Go `httptest` | API endpoints end-to-end with test database | Yes |
| E2E | Playwright | Critical user flows in headless Chromium | Yes |
| Performance | Go benchmarks + k6 | Catalog search, product page, checkout throughput | No (manual trigger) |

---

## Backend Unit Tests

**Run:** `cd backend && go test ./... -v`

**What they cover:**
- Model validation and helper methods
- Handler-level request/response parsing and error formatting
- Middleware behaviour (auth, rate limiting, CORS)
- Service-layer business logic (order placement, stock validation, cart management)
- Password hashing and JWT generation/verification

**Guidelines:**
- Test packages using `_test` suffix in the same directory as the code
- Use table-driven tests for multiple input/output cases
- Mock database calls via Go interfaces — use a `Store` interface that production and test implementations satisfy
- No external dependencies (database, network) in unit tests

```go
func TestHashPassword(t *testing.T) {
    hash, err := hashPassword("myPassword123")
    if err != nil {
        t.Fatal(err)
    }
    if !checkPassword("myPassword123", hash) {
        t.Error("expected password to match hash")
    }
    if checkPassword("wrongPassword", hash) {
        t.Error("expected wrong password to not match hash")
    }
}
```

**Acceptance:** All tests pass with `go test ./...` before every commit.

---

## Frontend Unit Tests

**Run:** `cd frontend && npm test` (or `npx vitest`)

**What they cover:**
- Component render tests (ProductCard, FilterSidebar, Cart, Checkout form)
- Hook behaviour (useAuth, useCart, useSearch)
- API client utility functions
- Auth context — token storage, login/logout state transitions
- Protected route redirect behaviour

**Guidelines:**
- Prefer React Testing Library over enzyme — test behaviour, not implementation
- Mock API calls with `msw` (Mock Service Worker) or `vitest-mock-extended`
- Each test file lives next to the component it tests: `ProductCard.tsx` → `ProductCard.test.tsx`
- Avoid snapshot tests for components with dynamic content

```tsx
import { render, screen } from '@testing-library/react';
import { ProductCard } from './ProductCard';

test('renders product name and price range', () => {
    render(<ProductCard product={mockProduct} />);
    expect(screen.getByText('Minecraft')).toBeInTheDocument();
    expect(screen.getByText('€19.99 – €29.99')).toBeInTheDocument();
});
```

**Acceptance:** `npm test` exits with code 0. No unaddressed console errors in test output.

---

## Integration Tests

**Run:** `cd backend && go test ./internal/handler/... -tags=integration -v`

Or with a helper script:

```bash
cd backend
INTEGRATION=1 go test ./... -v -run Integration
```

**What they cover:**
- Each REST endpoint tested end-to-end (request → handler → store → response)
- Auth middleware: unauthenticated, expired token, valid token, invalid signature
- Cart workflow: add item → view cart → remove item → checkout → order created
- Product catalog: filter, sort, pagination — valid and invalid params
- Search endpoint: exact match, partial match, typo, empty query
- Order placement: stock validation, insufficient stock, duplicate purchase attempt

**Setup:**
- Integration tests use a dedicated test database (`eneba_test`), created and migrated before the test run
- Each test suite truncates tables between tests (or wraps in a transaction rolled back after each test)
- Test data is seeded via a shared `testdata` package

```go
func TestIntegration_ProductList(t *testing.T) {
    db := setupTestDB(t)
    defer db.Close()

    seedProducts(db, 50)

    handler := NewProductHandler(db)
    resp := testRequest(t, handler, "GET", "/api/products?page=1&per_page=10&sort=popular", nil)

    assert.Equal(t, 200, resp.Code)
    assert.Len(t, resp.Body.Products, 10)
    assert.Equal(t, 5, resp.Body.Pagination.TotalPages)
}
```

**Acceptance:** Every endpoint returns correct status codes and body shapes for both valid and invalid inputs. Auth integration tests cover all three auth middleware code paths.

---

## E2E Tests

**Run:**

```bash
cd frontend
# Start app (backend + frontend) first, then:
npx playwright test
```

**What they cover (critical user flows):**

| Flow | Steps |
|------|-------|
| Registration | Navigate → fill register form → submit → see logged-in state |
| Browse + Filter | Load catalog → apply platform filter → sort by price → paginate |
| Search | Type partial name with typo → see results → click product |
| Purchase | Browse → view product → add to cart → checkout → see digital key |
| Auth gating | Attempt checkout without login → redirected to login |
| Order history | Log in → view past orders → expand order → see keys |

**Guidelines:**
- All E2E tests are in `frontend/e2e/`
- Use Playwright's `test.describe` for user flows
- Run against a test database with predictable seed data
- Mark tests as `@smoke` for the CI smoke suite
- Use Playwright trace viewer for debugging failures (`--trace on`)

```typescript
import { test, expect } from '@playwright/test';

test('user can complete a purchase flow', async ({ page }) => {
    await page.goto('/');
    await page.click('[data-testid="search-input"]');
    await page.fill('[data-testid="search-input"]', 'minecraf');
    await page.press('[data-testid="search-input"]', 'Enter');
    await expect(page.locator('[data-testid="product-card"]')).toHaveCount(1);
    await page.click('[data-testid="product-card"]');
    await page.click('[data-testid="add-to-cart"]');
    await page.click('[data-testid="checkout-button"]');
    await expect(page.locator('[data-testid="order-confirmation"]')).toBeVisible();
    await expect(page.locator('[data-testid="digital-key"]')).toBeVisible();
});
```

**Acceptance:** All smoke tests pass on every CI run. Full suite passes before release.

---

## Performance Tests

**Run (Go benchmarks):**

```bash
cd backend
go test ./internal/handler/... -bench=Benchmark -benchmem -count=3
```

**Run (k6 load test):**

```bash
k6 run load-tests/catalog-search.js
k6 run load-tests/checkout-flow.js
```

**Thresholds:**

| Endpoint | Target (p95) | Load |
|----------|-------------|------|
| Catalog search (simple) | < 50ms | — |
| Catalog search (with filters) | < 200ms | 10 concurrent requests |
| Product page | < 100ms | — |
| Checkout (full flow) | < 500ms | 5 concurrent requests |
| Search (fuzzy) | < 300ms | 1000+ products indexed |

**Guidelines:**
- Bundle benchmarks with the code: `func BenchmarkProductList(b *testing.B)`
- Run benchmarks with `-benchmem` to track allocations
- Use `-count=3` to account for variance (report min/avg/max)
- k6 scripts live in `load-tests/` at the project root
- Performance tests run on-demand, not in CI

**Acceptance:** All p95 thresholds met with a warm database of 1000+ products and 50+ sellers. Degradation > 20% from baseline triggers investigation.

---

## Test Data

| Dataset | Purpose | Used by |
|---------|---------|---------|
| Seed data | 1000+ products, 50 sellers, 20 categories, 10 regions | Development + E2E |
| Integration fixtures | 50 products, 5 sellers, 3 categories | Integration tests |
| Unit test mocks | 1-2 products per test | Unit tests |

Seed data script: `backend/cmd/seed/main.go` — run with `go run cmd/seed/main.go`.

---

## CI Pipeline

```yaml
# .github/workflows/ci.yml (simplified)
jobs:
  backend:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_DB: eneba_test
    steps:
      - run: go test ./... -tags=integration
  frontend:
    runs-on: ubuntu-latest
    steps:
      - run: npm ci
      - run: npm test
  e2e:
    runs-on: ubuntu-latest
    steps:
      - run: npx playwright test --grep @smoke
```

**CI gating rules:**
1. Backend unit + integration tests must pass
2. Frontend unit tests must pass
3. E2E smoke tests must pass
4. Code review required before merge
5. Security diff scan — no unaddressed HIGH findings

---

## Related

- [Security review](../specs/security/design-review.md)
- [Implementation plan](../tasks/plan.md)
- [Task list](../tasks/todo.md)
- [CHANGELOG](../CHANGELOG.md)

---

> **Verify:** `grep -c "^## " docs/TESTING.md` — should be ≥ 6.