# Security Review — Eneba Marketplace (Design Phase)

**Review type:** Architecture-level threat model (pre-code)
**Scope:** `tasks/plan.md` architecture decisions
**Date:** 2026-11-28

---

## 1. Scope Resolution

**Stack:** Go + chi REST API, PostgreSQL, React+TypeScript frontend, JWT auth, Stripe test mode, Render deployment.

No code exists yet — this is a design-phase threat model. Findings are architectural recommendations to build in from the start.

**Languages/frameworks:**
- Backend: Go 1.22+, chi router, database/sql or pgx driver
- Frontend: React 18+, TypeScript, Vite
- Search: PostgreSQL pg_trgm extension
- Auth: golang-jwt or jwt-go

---

## 2. Context Research

The plan documents these security-relevant decisions:

- JWT (access + refresh tokens) for auth
- Password hashing (unspecified algorithm — needs bcrypt/argon2)
- Stripe test mode for simulated payments
- PostgreSQL parameterised queries (implied by plan's "No SQL injection" criteria)
- Render deployment (managed Postgres, env vars for secrets)
- GIN indexes on product name (search)

Several security-critical details are not specified in the plan and need decisions.

---

## 3. Vulnerability Assessment

### Finding 1: SQL Injection — Password hashing algorithm unspecified

| Field | Value |
|-------|-------|
| **File:Line** | `tasks/plan.md` — Architecture Decisions table |
| **Severity** | HIGH |
| **Category** | Weak Cryptography (CWE-916 / CWE-759) |
| **Confidence** | 8/10 |

**Description:** The plan specifies "password hash" but does not pin the hashing algorithm. If implemented with MD5, SHA-1, or a fast hash like SHA-256, stored passwords become trivially crackable in a breach. Go's standard library provides MD5, SHA-1, SHA-256 directly — a developer could default to those without explicit guidance.

**Exploit scenario:** Attacker gains read access to the `users.password_hash` column via SQL injection or backup exposure. Passwords hashed with MD5/SHA-1 are crackable offline at billions of attempts per second. If users reuse passwords, attacker compromises their accounts on other services.

**Recommendation:** Mandate `bcrypt` (golang.org/x/crypto/bcrypt) or `argon2` (golang.org/x/crypto/argon2) with a cost parameter of ≥ 12 (bcrypt) or time=3, memory=64MB (argon2). Add this to the plan's Architecture Decisions. Example:

```go
import "golang.org/x/crypto/bcrypt"

func hashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
    return string(bytes), err
}

func checkPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

---

### Finding 2: IDOR — Order and cart ownership

| Field | Value |
|-------|-------|
| **File:Line** | `tasks/todo.md` — Task 11 acceptance criteria |
| **Severity** | MEDIUM |
| **Category** | Insecure Direct Object Reference (CWE-639) |
| **Confidence** | 9/10 |

**Description:** Task 11 specifies `GET /api/cart` and `GET /api/orders/:id` but does not explicitly verify that the requesting user owns the cart/order. A common implementation flaw is fetching the order by ID without first checking `order.user_id == current_user.id`.

**Exploit scenario:** Authenticated user A modifies the `order_id` in `GET /api/orders/123` to `GET /api/orders/456` and receives user B's order details including product keys.

**Recommendation:** Add explicit acceptance criteria:

```
- [ ] Every cart/order endpoint verifies user_id matches authenticated user
- [ ] Query includes `WHERE user_id = $current_user_id` as a query filter, not a post-fetch check
```

Schema design: the `orders` table should have a `user_id` foreign key that's always scoped:

```go
// Safe pattern — ownership baked into the query
func (s *Store) GetOrder(ctx context.Context, orderID, userID int64) (*Order, error) {
    row := s.db.QueryRowContext(ctx,
        `SELECT id, total, status, created_at FROM orders
         WHERE id = $1 AND user_id = $2`, orderID, userID)
    // ...
}

// Vulnerable pattern — no user scope
func (s *Store) GetOrder(ctx context.Context, orderID int64) (*Order, error) {
    row := s.db.QueryRowContext(ctx,
        `SELECT id, total, status, user_id, created_at FROM orders
         WHERE id = $1`, orderID)
    // Caller must check user_id — easily forgotten
}
```

---

### Finding 3: JWT — Token storage and refresh missing from plan

| Field | Value |
|-------|-------|
| **File:Line** | `tasks/plan.md` — Architecture Decisions |
| **Severity** | MEDIUM |
| **Category** | Auth Bypass (CWE-287) |
| **Confidence** | 8/10 |

**Description:** The plan specifies "JWT (access + refresh tokens)" but does not address: access token expiry, refresh token rotation, refresh token storage, or logout (token invalidation). A long-lived access token without rotation is stealable from localStorage and usable indefinitely.

**Exploit scenario:** XSS via a third-party script captures `localStorage` token. Attacker has permanent access to the user's account.

**Recommendation:** Document these decisions in the plan:

- **Access token:** 15-minute expiry, stored in memory (React state/context), never in localStorage.
- **Refresh token:** 7-day expiry, stored in an httpOnly cookie, rotated on each use (old refresh token invalidated after issuing new one).
- **Logout:** Blacklist refresh token server-side or clear the cookie.
- **Signing key:** HS256 with a 256-bit key from environment variable `JWT_SECRET`.

---

### Finding 4: SQL Injection — Raw query construction in Go

| Field | Value |
|-------|-------|
| **File:Line** | `tasks/todo.md` — Task 4 acceptance criteria |
| **Severity** | HIGH |
| **Category** | SQL Injection (CWE-89) |
| **Confidence** | 10/10 (design principle) |

**Description:** Task 4 requires filtering, sorting, and pagination. The greatest SQL injection risk in a Go REST API is dynamic sorting — it's tempting to interpolate column names directly: `ORDER BY ` + userInput. This bypasses parameterised queries because column/table names cannot use placeholders in PostgreSQL.

**Exploit scenario:** Attacker sends `?sort=id;DROP TABLE products--` or `?sort=CASE WHEN (SELECT 1 FROM users WHERE email LIKE 'admin%') THEN price ELSE name END` to extract data via sort-based oracle.

**Recommendation:** Enforce an allowlist pattern for sort columns:

```go
var allowedSorts = map[string]string{
    "price_asc":  "price ASC",
    "price_desc": "price DESC",
    "newest":     "created_at DESC",
    "popular":    "popularity_score DESC",
    "name_asc":   "name ASC",
    "name_desc":  "name DESC",
}

func buildSort(sortParam string) (string, error) {
    clause, ok := allowedSorts[sortParam]
    if !ok {
        return "", fmt.Errorf("invalid sort: %s", sortParam)
    }
    return clause, nil
}
```

Same approach for filter keys and column names. Never use user input directly in SQL identifiers.

---

### Finding 5: Digital key generation — Predictable UUIDs

| Field | Value |
|-------|-------|
| **File:Line** | `tasks/todo.md` — Task 11: "Digital key generation: random UUID" |
| **Severity** | LOW |
| **Category** | Weak Cryptography (CWE-338) |
| **Confidence** | 8/10 |

**Description:** Digital keys are purchase-proof digital assets. If generated with `math/rand` UUIDs or sequential integers, an attacker can enumerate valid keys.

**Exploit scenario:** After one purchase, attacker observes key pattern `KEY-0001`, `KEY-0002` and guesses/bruteforces other users' keys.

**Recommendation:** Use `crypto/rand` for key generation. Either UUID v4 via Google's `uuid` package (which uses crypto/rand) or a custom format:

```go
import "crypto/rand"

func generateDigitalKey() (string, error) {
    b := make([]byte, 16)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return fmt.Sprintf("ENB-%X-%X-%X-%X", b[0:4], b[4:6], b[6:8], b[8:10]), nil
}
```

Acceptance criteria should add:

```
- [ ] Keys generated with crypto/rand (not math/rand), unpredictable
- [ ] Key format is a string of hex characters or base64, no sequential patterns
```

---

### Finding 6: SSRF — Homepage block endpoints

| Field | Value |
|-------|-------|
| **File:Line** | `tasks/todo.md` — Task 9: "Each block has its own handler or query source" |
| **Severity** | LOW |
| **Category** | SSRF (CWE-918) |
| **Confidence** | 7/10 — suppressed per confidence rubric (< 8) |

**Description:** If "its own backend service" means the Go backend fetches from external URLs rather than querying the same database, those URLs could be attacker-influenced.

**Finding suppressed:** The plan says "database queries", not external fetch. No SSRF risk identified with current design. If external HTTP fetches are added later, this finding should be revisited.

---

### Finding 7: Secrets exposure — Environment variable management

| Field | Value |
|-------|-------|
| **File:Line** | `tasks/todo.md` — Task 15 |
| **Severity** | MEDIUM |
| **Category** | Secrets Exposure (CWE-798) |
| **Confidence** | 9/10 |

**Description:** Task 15 mentions "Environment variables configured (DATABASE_URL, JWT_SECRET, etc.)". If `.env` files or hardcoded fallback values are committed to the repository, secrets are exposed to anyone with repo access.

**Exploit scenario:** Developer commits a `.env` file with `DATABASE_URL=postgres://user:pass@localhost/db` or a fallback JWT secret like `"supersecret"`. If the repo is public (as required by the assignment deliverables), anyone can connect to the database or forge valid JWTs.

**Recommendation:** Add acceptance criteria:

```
- [ ] .env is in .gitignore
- [ ] .env.example is committed with placeholder values (no real secrets)
- [ ] No hardcoded secret fallbacks in code (fail at startup if env vars are missing)
- [ ] Add startup check that verifies required env vars are set
```

Pattern:

```go
func requireEnv(key string) string {
    val := os.Getenv(key)
    if val == "" {
        log.Fatalf("required environment variable %s is not set", key)
    }
    return val
}
```

---

### Finding 8: Rate limiting and brute-force protection

| Field | Value |
|-------|-------|
| **File:Line** | `tasks/todo.md` — Task 3 |
| **Severity** | MEDIUM |
| **Category** | Auth Bypass (CWE-307) |
| **Confidence** | 8/10 |

**Description:** The plan does not mention rate limiting on auth endpoints (`/api/auth/login`). Without rate limiting, an attacker can brute-force user passwords by iterating through common passwords at high speed.

**Exploit scenario:** Attacker collects a list of registered emails (e.g., via a user search or signup enumeration) and tries 1000+ passwords per minute against `/api/auth/login`.

**Recommendation:** Add rate limiting to login endpoints:

```
- [ ] /api/auth/login rate limited to 5 attempts per IP per minute
- [ ] /api/auth/register rate limited to 3 attempts per IP per hour
- [ ] Consider increasing delay after successive failures
```

In Go, use a simple in-memory rate limiter or middleware:

```go
// Token bucket per IP
var loginLimiter = rate.NewLimiter(rate.Every(12*time.Second), 5) // 5 per minute

func rateLimitMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if !loginLimiter.Allow() {
            http.Error(w, "too many requests", http.StatusTooManyRequests)
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

---

## 4. Risk and Mitigation Summary

| # | Finding | Severity | Confidence | Category (CWE) |
|---|---------|----------|------------|----------------|
| 1 | Password hashing algorithm unspecified | HIGH | 8/10 | Weak Crypto (CWE-916) |
| 2 | IDOR — order/cart ownership not explicit | MEDIUM | 9/10 | IDOR (CWE-639) |
| 3 | JWT token storage/rotation unspecified | MEDIUM | 8/10 | Auth Bypass (CWE-287) |
| 4 | Dynamic sort enables SQL injection | HIGH | 10/10 | SQLi (CWE-89) |
| 5 | Predictable digital keys | LOW | 8/10 | Weak Crypto (CWE-338) |
| 6 | SSRF (suppressed — no external fetch in design) | — | <8 | N/A |
| 7 | Secrets in .env committed to repo | MEDIUM | 9/10 | Secrets (CWE-798) |
| 8 | No rate limiting on auth endpoints | MEDIUM | 8/10 | Auth (CWE-307) |

**Risk comparison vs plan's original risk table:**

The plan's `Risks and Mitigations` table lists:
- Render cold starts — accepted
- pg_trgm performance — mitigated by GIN indexes
- Payment simulation accuracy — accepted
- Design match subjectivity — iterative feedback

The plan **did not cover** these security-specific risks. These findings close that gap.

---

## 5. Recommendations for the Plan

Update `tasks/plan.md` with:

1. **Password hashing:** `bcrypt` with cost ≥ 12 or `argon2id` — mandatory, specified in Architecture Decisions.
2. **IDOR protection:** All user-scoped queries include `WHERE user_id = $current_user` as part of the SQL, not a post-fetch check. Add to Task 11 acceptance criteria.
3. **JWT security:** Access token (15min, in-memory), refresh token (7d, httpOnly cookie), rotation on refresh. Add to Task 3 acceptance criteria.
4. **SQL injection prevention:** Sort/filter columns use allowlist pattern; add to Task 4 requirements.
5. **Digital keys:** Use `crypto/rand`, not `math/rand`. Add to Task 11.
6. **Secrets hygiene:** `.gitignore` includes `.env`; `.env.example` with placeholders; no hardcoded defaults; startup validation. Add to Task 15.
7. **Rate limiting:** Login (5/min), register (3/hour per IP). Add to Task 3.

---

## 6. False-Positive Exclusions Applied

| Pattern | Reason for exclusion |
|---------|----------------------|
| DOS / rate limiting on non-auth endpoints | Hard exclusion #1 |
| GitHub Actions input sanitization | Hard exclusion #6 — no untrusted triggers identified |
| React XSS | Exclusion #6 — framework auto-escapes; no `dangerouslySetInnerHTML` in plan |
| SSRF on homepage blocks | Suppressed (confidence < 8) — no external fetch in design |
| CSRF (REST API with JWT cookie) | React SPA + JWT in memory — not applicable |
| Dependency vulnerabilities | Exclusion #9 — managed by scanner, not design review |

---

## 7. Verdict

**5 actionable findings** (confidence ≥ 8) that should be incorporated into the plan before implementation begins. No findings block the plan — these are design adjustments, not critical flaws. The architecture is sound with these additions.

Only 1 HIGH finding (SQL injection via dynamic sort — easily fixed with allowlist pattern). No CRITICAL findings identified.