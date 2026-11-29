# TC: Frontend Data Loading & Login

**Status:** Resolved  
**Date:** 2026-11-29  
**Fixed in:** feat/eneba-styling, feat/test-integration

## Symptoms

- Store page shows "No products found"
- Homepage shows "Could not load homepage"
- Sign in shows "Failed to fetch"
- Search shows "Search failed. Please try again."

## Root Cause

Three compounding issues:

### 1. Backend API URL mismatch

The Go backend runs on port `4000`, but the frontend's API client defaulted to port `8080`. All 4 API client modules (`client.ts`, `checkout.ts`, `SearchPage.tsx`, `homepage.ts`) had:

```typescript
const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080';
```

**Fix:** Changed default to port `4000` and later to the Pi's IP (`192.168.0.11:4000`).

### 2. Missing CORS headers

The Go backend had no CORS middleware. The browser blocked all cross-origin requests from `localhost:5173` → `localhost:4000`. `curl` worked because it doesn't enforce CORS.

**Fix:** Added `internal/middleware/cors.go` with `Access-Control-Allow-Origin: *` and OPTIONS preflight handling. Wired into `main.go`.

### 3. Local IP vs localhost

Accessing the app from another device via `192.168.x.x` caused API calls to fail because `localhost` in the browser resolves to the client machine, not the Pi.

**Fix:** Replaced `window.location.hostname` template literals (which Vite inlined at build time) with hardcoded Pi IP `192.168.0.11:4000`. Deleted the `.env` file that was overriding the fallback.

## Resolution

All 4 API client modules now hardcode `http://192.168.0.11:4000` as the fallback. Backend sends CORS headers on every response. Vite dev server serves the frontend with SPA routing.

## Verification

```bash
curl -s http://localhost:4000/api/health        # → {"status":"ok"}
curl -s http://localhost:4000/api/products       # → 10 products
curl -s -H "Origin: http://192.168.0.11:5173" \
  -D- http://localhost:4000/api/products | grep Access-Control  # → headers present
```