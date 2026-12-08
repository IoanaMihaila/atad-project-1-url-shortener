# URL Shortener with Analytics

A lightweight HTTP web service written in Go that turns long `http`/`https` URLs into short codes, redirects visitors to the original address, and tracks visit counts and timestamps per link. It is built for anyone who needs shareable short links with basic usage analytics and persistent storage across service restarts.

- **Student:** Mihaila Ioana, group DMWD
- **Project:** Project 1 - URL Shortener with Analytics
- **Language:** Go

## What it does

The service exposes a REST-like JSON API for creating, listing, inspecting, and deleting short links, along with a redirect endpoint (`GET /{code}`) that forwards visitors via HTTP `302 Found`. Users can either request a custom short code (4 to 10 characters from `A-Z`, `a-z`, `0-9`, `_`) or let the server generate a unique 7-character code ($L=7$) automatically. Concurrent requests for the same custom code are synchronized so only the first succeeds (`201 Created`) while duplicates receive `409 Conflict`.

Every redirect increments the link's visit counter and updates `last_visit_at`, while reading the statistics endpoint does not affect the count. State is atomically persisted to disk as JSON (`DATA_FILE`, defaulting to `/tmp/links.json`) so links and analytics survive container restarts, and `POST /reset` clears both in-memory and persisted state.

To keep the service focused, it does not implement user authentication, link expiration dates, custom domains, or a frontend dashboard—it acts purely as a containerized backend service behind HTTP on port `8080`.

## Endpoints

### Common Contract
- `GET /health` — Service health and uptime in seconds (`200 OK`)
- `GET /version` — Application name, semantic version, commit SHA, and build timestamp (`200 OK`)
- `GET /` — HTML identity page (`200 OK`)
- `POST /reset` — Discards all in-memory and persisted data and resets ID numbering (`204 No Content`)

### Project Routes
- `POST /links` — Create a short link (`{"url": "...", "code": "..."}` optional) -> `201 Created` or `409 Conflict`
- `GET /links` — List all links ordered newest first (`200 OK`)
- `GET /{code}` — Redirect to original URL (`302 Found` with `Location` header, `400` if malformed, `404` if unknown)
- `GET /links/{code}/stats` — Retrieve `code`, `visits`, and `last_visit_at` (`200 OK` or `404`)
- `DELETE /links/{code}` — Delete a link (`204 No Content` or `404`)

## How to run it

    docker run --rm -p 8080:8080 ghcr.io/ioanamihaila/atad-project-1-url-shortener:latest

To build, test, and run locally without Docker:

    go test -v ./...
    go run ./cmd/app
    go run ./cmd/app --version

## What you should see

Once the service is running on `http://localhost:8080`, checking `/health` returns HTTP `200 OK`:

    curl.exe -i http://localhost:8080/health

    HTTP/1.1 200 OK
    Content-Type: application/json

    {"status":"ok","uptime_seconds":5}

Creating a short link, testing a duplicate code, and following its redirect looks like this:

    curl.exe -i -H "Content-Type: application/json" -d '{"url":"https://go.dev/doc/effective_go","code":"gofmt"}' http://localhost:8080/links

    HTTP/1.1 201 Created
    Content-Type: application/json

    {"code":"gofmt","created_at":"2026-12-06T17:40:33Z","id":1,"url":"https://go.dev/doc/effective_go"}

    curl.exe -i -H "Content-Type: application/json" -d '{"url":"https://example.org","code":"gofmt"}' http://localhost:8080/links

    HTTP/1.1 409 Conflict
    Content-Type: application/json

    {"error":"conflict","message":"conflict: code \"gofmt\" is already taken"}

Visiting `http://localhost:8080/gofmt` responds with `302 Found` and `Location: https://go.dev/doc/effective_go`, and reading `/links/gofmt/stats` reports `visits: 1` without incrementing the counter.