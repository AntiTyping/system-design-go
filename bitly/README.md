# Bitly Clone — URL Shortener

A production-style URL shortener demonstrating multi-layer caching, async click tracking, and per-endpoint rate limiting in Go.

## Architecture

```
Client → Nginx (CDN cache) → Go API → Redis (app cache) → Postgres
```

| Service | Image | Purpose |
|---------|-------|---------|
| postgres | postgres:16-alpine | URL storage, click analytics, users |
| redis | redis:7-alpine | URL cache, rate limiting, click counters |
| api | Go 1.22 | chi router, JWT auth, cache-aside services |
| nginx | nginx:alpine | Reverse proxy, CDN-style redirect caching |

## System Design Features

### Three-Layer Redirect Hot Path

The redirect (`GET /{shortCode}`) is the core operation and has three cache layers:

1. **Nginx CDN cache** — Caches 301 responses for 5 minutes. Popular URLs are served without touching Go or Redis. `X-Cache-Status` header shows HIT/MISS.
2. **Redis application cache** — Cache-aside pattern stores `url:{shortCode} → original_url` with 5-minute TTL.
3. **Postgres** — Source of truth. Queried only on cold start or cache miss.

### Async Click Tracking

Redirects are never blocked by analytics:
- Each redirect sends a click event to a **buffered Go channel** (capacity 1000)
- A background goroutine drains the channel and batch-inserts into Postgres
- **Redis INCR** provides real-time click counts without querying the clicks table

### Per-Endpoint Rate Limiting

Different limits for different operations, all using the same Redis INCR/EXPIRE middleware:

| Endpoint | Limit | Rationale |
|----------|-------|-----------|
| `GET /{shortCode}` | 100/min | Generous — this is the product |
| `POST /api/urls` | 10/min | Strict — prevents URL creation abuse |
| `/api/*` (general) | 30/min | Moderate baseline |

Rate limiting keys by authenticated user ID or client IP for anonymous requests.

### Nginx CDN Caching

```nginx
proxy_cache_valid 301 5m;    # Cache redirects for 5 minutes
proxy_cache_valid 404 1m;    # Cache 404s briefly
```

API routes (`/api/*`) bypass the cache entirely. Only short URL redirect responses are cached.

### Base62 Short Codes

7 characters from `[a-zA-Z0-9]` = 62^7 ≈ 3.5 trillion possible codes. Generated with `crypto/rand` for unpredictability. Retries up to 3 times on collision.

## Quick Start

```bash
# Start all services
make up

# Wait for services to be healthy
make ps

# Test: register a user
curl -s -X POST http://localhost:8080/api/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"test@example.com","password":"password123","name":"Test User"}'

# Test: create a short URL (use token from register response)
curl -s -X POST http://localhost:8080/api/urls \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <TOKEN>' \
  -d '{"url":"https://github.com"}'

# Test: follow a short URL (use short_code from create response)
curl -v http://localhost/{shortCode}
# → 301 redirect with Cache-Control: public, max-age=300

# Test: check Nginx CDN cache (second request)
curl -v http://localhost/{shortCode}
# → X-Cache-Status: HIT

# View click stats
curl -s http://localhost:8080/api/urls/{id}/stats \
  -H 'Authorization: Bearer <TOKEN>'

# Stop everything
make down
```

## API Reference

### Public Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/{shortCode}` | Redirect to original URL (301, CDN-cached) |
| GET | `/health` | Health check |
| POST | `/api/auth/register` | Register a new user |
| POST | `/api/auth/login` | Login and get JWT token |

### Authenticated Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/urls` | Create a short URL |
| GET | `/api/urls` | List user's URLs (paginated) |
| GET | `/api/urls/{id}` | Get URL details |
| DELETE | `/api/urls/{id}` | Delete a URL |
| GET | `/api/urls/{id}/stats` | Click analytics |

### Request/Response Examples

**Create Short URL:**
```json
POST /api/urls
{"url": "https://example.com", "expires_at": "2025-12-31T23:59:59Z"}

201 Created
{"id": "...", "short_code": "xYz3aBc", "original_url": "https://example.com", ...}
```

**Click Stats:**
```json
GET /api/urls/{id}/stats

200 OK
{
  "url": {...},
  "realtime_clicks": 42,
  "total_clicks": 40,
  "clicks": [{...}],
  "page": 1,
  "size": 50
}
```

## Data Model

### URLs
- `short_code` — unique 7-char Base62 identifier
- `original_url` — the destination URL
- `user_id` — owner (nullable, URLs survive user deletion via ON DELETE SET NULL)
- `click_count` — denormalized counter, synced from Redis
- `expires_at` — optional TTL, expired URLs return 404

### Clicks
- `url_id` — foreign key with CASCADE delete
- `referrer`, `user_agent` — captured from HTTP headers
- `ip_address` — VARCHAR(45) for IPv4 and IPv6
- `country` — ISO 3166 alpha-2 (future geo lookup)
- Indexed on `(url_id, created_at DESC)` for efficient stats queries

## Makefile Targets

| Target | Description |
|--------|-------------|
| `make build` | Build the server binary |
| `make test` | Run all tests |
| `make vet` | Run go vet |
| `make fmt` | Format code with gofmt |
| `make lint` | Run golangci-lint (or vet fallback) |
| `make up` | Start Docker Compose stack |
| `make down` | Stop Docker Compose stack |
| `make restart` | Restart all services |
| `make logs` | Tail service logs |
| `make ps` | Show service status |
| `make build-api` | Rebuild API Docker image |
| `make migrate` | Run migrations against local Postgres |
| `make dev-server` | Run server locally (outside Docker) |

## Project Structure

```
bitly/
├── cmd/server/main.go              # Entry point, DI wiring, routing
├── internal/
│   ├── domain/                      # Domain types + repository interfaces
│   ├── repository/postgres/         # pgx implementations
│   ├── service/                     # Business logic, cache-aside, async clicks
│   ├── cache/redis.go               # RedisCache + RedisCounter
│   ├── config/config.go             # Env-based configuration
│   ├── handler/                     # HTTP handlers (chi)
│   └── middleware/                  # Auth + rate limiting
├── migrations/                      # SQL schema + seed data
├── nginx/nginx.conf                 # CDN cache config
├── docker-compose.yml               # 4-service stack
├── Dockerfile.api                   # Multi-stage Go build
└── Makefile                         # Build + Docker targets
```
