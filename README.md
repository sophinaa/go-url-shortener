# URL Shortener in Go

A compact Go service that shows backend fundamentals that recruiters actually look for: routing, hashing, persistence, REST APIs, and deployment-ready configuration. It is the classic "backend flex" project — recognisable, engineering-focused, and proof that you can build more than toy scripts.

## Why a URL shortener?
- It is a clean, self-contained build that demonstrates how the web works end-to-end.
- Perfect for CVs and GitHub portfolios — hiring managers immediately understand the architecture.
- Lets you highlight backend maturity without spending months on boilerplate.
- Built in Go because fintech/backend job descriptions (Visa, Revolut, Monzo, Barclays, etc.) constantly ask for Go/Java stacks and Go instantly signals "production-ready" engineering skills.

**Blunt version:** it is a deliberate backend flex project that makes the CV scream "I belong in fintech/backend engineering".

## Architecture snapshot
- **Language:** Go 1.21.
- **Entry point:** `cmd/server/main.go` wires config, storage, and HTTP routing.
- **HTTP layer:** `internal/httpapi` exposes REST endpoints (`POST /api/shorten`, `GET /{code}`, `GET /healthz`).
- **Domain logic:** `internal/shortener` validates URLs, generates short IDs, and coordinates persistence.
- **Hashing:** `internal/hashid` converts salted SHA-256 digests into Base62 IDs so codes stay short and URL-safe.
- **Persistence:** `internal/storage` keeps an in-memory map and synchronizes it to `data/links.json`, so restarts do not lose links.

## Running locally
1. Install [Go 1.21+](https://go.dev/dl/).
2. From the project root run:
   ```bash
   go run ./cmd/server
   ```
3. Optional flags:
   - `-addr`: server address (default `:8080`).
   - `-base-url`: public base URL returned to clients (default `http://localhost:8080`).
   - `-data`: persistence file path (default `data/links.json`).
   - `-hash-salt`: salt string used by the hash generator.

The server logs `URL shortener listening on :8080` when it is ready.

## API
### Shorten a URL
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

### Redirect
Visit `http://localhost:8080/{code}` or use `curl -I http://localhost:8080/{code}` to verify the `307 Temporary Redirect` to the original URL.

### Health check
`GET /healthz` returns `200 OK` with `ok` body for uptime monitors.

## Tests
Unit tests live under `internal/shortener`. Run them with:
```bash
go test ./...
```

## Future enhancements
1. Add an expiry/analytics layer backed by PostgreSQL or Redis.
2. Ship Docker/Compose manifests for easy deployment to cloud platforms.
3. Frontend splash page for sharing links directly from the browser.
