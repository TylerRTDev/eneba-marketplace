# TC: Add to Cart — "server misconfigured"

**Status:** Resolved  
**Date:** 2026-11-29

**Fix:** Log out and log back in to obtain a new JWT token signed with the correct `JWT_SECRET`.

## Symptoms

- Clicking "Add to Cart" on a product page shows no response or error
- Console shows network request to `/api/cart/add` returning 500 with `{"error":"server misconfigured"}`

## Root Cause

The `JWT_SECRET` environment variable was not set when starting the backend server. The JWT auth middleware reads this value from `os.Getenv("JWT_SECRET")`. When empty, all protected endpoints return `{"error":"server misconfigured"}`.

Although the authentication (login) appeared to work, tokens were signed with an empty secret. They could not be validated by the middleware on subsequent requests.

## Resolution

1. Restart the backend server with a generated `JWT_SECRET`.
2. **User action:** Log out and log back in to obtain a new token signed with the correct secret. Old tokens are rejected.

```bash
JWT_SECRET=$(python3 -c "import secrets; print(secrets.token_hex(32))")
DATABASE_URL="postgres://postgres:postgres@localhost:5432/eneba?sslmode=disable" \
JWT_SECRET="$JWT_SECRET" \
PORT=4000 /tmp/eneba-server
```

## Verification

Full flow tested via API:

```bash
# Login
TOKEN=$(curl -s -X POST http://localhost:4000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cart-test@example.com","password":"testpass123"}' | \
  python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

# Add to cart
curl -s -X POST http://localhost:4000/api/cart/add \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"offer_id":2}'
# → {"id":3,"offer_id":2,...,"price":14}
```