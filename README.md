# Go URL Shortener

A recruiter-friendly URL shortener that proves you can build a production-style backend. It highlights routing, validation, hashing, persistence, REST APIs, and a tiny HTML client — all written in idiomatic Go.

## Why this project exists
- URL shorteners are instantly recognisable and scream "backend engineer." It is a clean, self-contained service that demonstrates how the web works end-to-end.
- Fintech/backend job posts constantly reference Go. Shipping a Go-based microservice shows you can work in the same stacks used by companies like Revolut, Monzo, Visa, or Barclays.
- Recruiters can land on the repo and immediately understand the scope. The code touches routing, hashing, persistence, and HTTP APIs without drowning in complexity.

## Features
- **REST + HTML**: `POST /api/shorten` for programmatic use and a polished `/` landing page that lets you shorten links directly from the browser.
- **Deterministic hashing**: salted SHA-256 + Base62 encoding with configurable length so codes stay short and URL-safe.
- **Persistence that survives restarts**: in-memory map mirrored to `data/links.json` with atomic writes.
- **Health checks & logging**: `/healthz` endpoint and server logging included so you can deploy behind load balancers.
- **Tests**: core shortener logic is unit tested for validation, reuse of existing codes, and not-found paths.

## Project structure
```
cmd/server            # wiring for flags, storage, hashing, and HTTP server
internal/hashid       # salted SHA-256 → Base62 generator
internal/httpapi      # handlers for /, /api/shorten, /healthz, and redirects
internal/shortener    # domain logic (validation, persistence orchestration)
internal/storage      # file-backed store implementation
```

## Getting started
1. Install [Go 1.21+](https://go.dev/dl/).
2. Clone the repo and run:
   ```bash
   go run ./cmd/server
   ```
3. Optional flags:
   - `-addr` (default `:8080`)
   - `-base-url` (default `http://localhost:8080`)
   - `-data` (default `data/links.json`)
   - `-hash-salt` (default `url-shortener`)

When the log prints `URL shortener listening on :8080`, you are ready.

## Using the service
### Web UI
Visit `http://localhost:8080/` for the UI. Paste a URL, click **Shorten**, and you’ll get a clickable short link. The page uses a centered card with the “dark walnut” palette so it feels like a real product demo.

### REST API
Shrink URLs via curl or any HTTP client:
```bash
curl -X POST http://localhost:8080/api/shorten \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com/docs"}'
```
Response:
```json
{
  "code": "A1b2C3d4",
  "short_url": "http://localhost:8080/A1b2C3d4",
  "original_url": "https://example.com/docs"
}
```
Follow redirects with `curl -I http://localhost:8080/A1b2C3d4` or by visiting the short URL in a browser. Health checks live at `/healthz`.

## Tests
```bash
go test ./...
```

## Roadmap ideas
1. Swap the JSON file store for PostgreSQL or Redis to support analytics and expiry.
2. Add rate limiting/user auth so you can multi-tenant the service.
3. Provide Docker/Compose manifests for one-command deployment.
