# Architecture Note — URL Shortener with Analytics

## The shape

The project is a single Go HTTP service using the standard `net/http` package, listening on port `8080` inside a Docker container.

Requests enter through `cmd/app/main.go` and are routed to:
- The four common contract endpoints (`/health`, `/version`, `/`, `/reset`).
- The URL shortener endpoints (`POST /links`, `GET /links`, `GET /links/{code}/stats`, `DELETE /links/{code}`, and `GET /{code}`).

On `GET /{code}`, the handler validates the code format (`400 validation` if malformed), looks up the short code in memory (`404 not_found` if unknown), increments its visit counter, updates `last_visit_at`, persists the change atomically, and returns a `302 Found` redirect with the `Location` header set to the original URL.

## The data

Each link is stored as a Go struct with the fields required by the specification:
- `id`: auto-incrementing integer starting at `1` (resets to `1` on `POST /reset`)
- `code`: 4–10 characters (`A-Z`, `a-z`, `0-9`, `_`), or `L = 7` characters when generated randomly via `crypto/rand`
- `url`: validated `http://` or `https://` URL
- `created_at`: ISO 8601 timestamp
- `visits`: integer counter starting at `0`
- `last_visit_at`: ISO 8601 timestamp, `null` until the first visit

While running, links are stored in a map indexed by `code` for $O(1)$ lookups (and sorted by descending `id` on `GET /links` so newest links appear first), guarded by a `sync.RWMutex`. To survive container restarts, the state (`next_id` and `links`) is saved to a JSON file on disk (`DATA_FILE`, defaulting to `/tmp/links.json`) via atomic write-and-rename (`.tmp` file + `os.Rename`) whenever links are created, visited, deleted, or reset, and loaded back at startup.

## Three decisions

1. **Go instead of Rust:**
   I chose Go because its standard library (`net/http`, `encoding/json`, `crypto/rand`, `sync`) lets me build and test an HTTP service without external dependencies and with straightforward concurrency primitives when sharing state across HTTP handlers.

2. **Updating click analytics synchronously before returning `302`:**
   I update `visits` and `last_visit_at` and persist the JSON snapshot inside the `GET /{code}` request path rather than offloading to a background goroutine/channel. A background worker would reduce redirect latency, but a crash or container stop could lose recent clicks. Updating synchronously is simpler and guarantees every served redirect is recorded.

3. **Checking and inserting codes under a single mutex lock:**
   To handle simultaneous requests for the same custom code (`POST /links`), I check if the code exists and insert it inside the same `mu.Lock()` critical section (and retry random generation up to 20 times if a 7-character code collides). The alternative was checking with a read lock first and upgrading to a write lock, which would leave a race window where two requests could pass the check at the same time.

## What is not built yet

All core functionality for Milestone 2 is now implemented and covered by tests (`internal/shortener/store_test.go` and `cmd/app/main_test.go`):
- In-memory storage in `internal/shortener` with `sync.RWMutex` synchronization and atomic JSON persistence across container restarts (`DATA_FILE`).
- All common contract routes (`/health`, `/version`, `/`, `/reset`) and URL shortener routes (`POST /links`, `GET /links`, `GET /{code}`, `GET /links/{code}/stats`, `DELETE /links/{code}`) with standardized JSON error responses.
- Unit, concurrency, restart-persistence, and end-to-end HTTP workflow tests.

What remains for the final January submission:
- Completing the final project report (`docs/report.docx`) using the supplied Word template.