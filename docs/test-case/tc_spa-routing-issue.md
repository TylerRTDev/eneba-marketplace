# TC: SPA Routing — App Not Loading on Deep Links

**Status:** Resolved  
**Date:** 2026-11-29  
**Fixed in:** feat/test-integration

## Symptoms

- Frontend was unresponsive on any page other than `/`
- Navigating to `/store`, `/auth`, etc. showed blank page or 404
- Console showed file-not-found errors for routes

## Root Cause

The production build was served using Python's `http.server` module, which is a simple static file server. It does **not** support SPA routing — it only serves files that physically exist on disk. Navigating to `/store` looked for `store/index.html` (404) instead of serving `index.html` for all routes.

## Resolution

Switched back to the **Vite dev server** (`npx vite --port 5173 --host 0.0.0.0`), which inherently handles SPA routing by serving `index.html` for all routes.

## Verification

```bash
curl -s -o /dev/null -w "%{http_code}" http://192.168.0.11:5173/store   # → 200
curl -s -o /dev/null -w "%{http_code}" http://192.168.0.11:5173/auth    # → 200
curl -s -o /dev/null -w "%{http_code}" http://192.168.0.11:5173/search  # → 200
```