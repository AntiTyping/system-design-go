# Bitly URL Shortener Clone

## Context

Adding a second system design project to the repo: a Bitly-style URL shortener at `bitly/`. It follows the exact same Go architectural patterns as `yelp/` (hexagonal layers, chi router, pgx, Redis cache, Docker Compose) while demonstrating different system design concepts: multi-layer caching (Redis + Nginx CDN), async click tracking, per-endpoint rate limiting, and an optimized redirect hot path.

---

## Architecture — 4-Service Docker Stack

```
Client → Nginx (CDN cache) → Go API → Redis (app cache) → Postgres
```

| Service | Image | Purpose |
|---------|-------|---------|
| postgres | postgres:16-alpine | URL storage, click analytics, users |
| redis | redis:7-alpine | URL cache, rate limiting, click counters |
| api | Custom (Go) | chi router, JWT auth, cache-aside services |
| nginx | nginx:alpine | Reverse proxy, CDN-style redirect caching |

---

## Key System Design Features

### 1. Three-Layer Redirect Hot Path
```
Client → Nginx CDN cache (HIT → 301 instantly, never touches Go)
                ↓ MISS
       Go API → Redis cache (HIT → 301 + set Cache-Control header)
                ↓ MISS
              Postgres → cache in Redis → 301 + Cache-Control header
```
Popular URLs are served entirely from Nginx after the first request.

### 2. Async Click Tracking
Redirects are never blocked by analytics. Clicks go to a buffered Go channel; a background goroutine drains to Postgres. Redis INCR gives real-time click counts without querying the clicks table.

### 3. Per-Endpoint Rate Limiting
- Redirects: 100/min (generous — it's the product)
- URL creation: 10/min (abuse prevention)
- General API: 30/min (moderate)

All use the same Redis INCR/EXPIRE middleware, instantiated with different parameters.

### 4. Nginx CDN Caching
`proxy_cache` caches 301 responses for 5 minutes. `Cache-Control: public, max-age=300` on redirects. `X-Cache-Status` header for debugging. API routes bypass cache entirely.

### 5. Base62 Short Codes
7 chars from `[a-zA-Z0-9]` = 3.5 trillion possible codes. `crypto/rand` for unpredictability. Retry up to 3 times on collision.

---

## API Endpoints

```
Public:
  GET  /{shortCode}                → 301 redirect (CDN-cached)
  GET  /health                     → health check

  POST /api/auth/register          → register
  POST /api/auth/login             → login

Authenticated:
  POST   /api/urls                 → create short URL
  GET    /api/urls                 → list user's URLs
  GET    /api/urls/{id}            → get URL details
  DELETE /api/urls/{id}            → delete URL
  GET    /api/urls/{id}/stats      → click analytics
```

---

## Directory Structure

```
bitly/
├── cmd/server/main.go
├── internal/
│   ├── domain/           (url.go, click.go, user.go)
│   ├── repository/postgres/  (url.go, click.go, user.go)
│   ├── service/          (cache.go, auth.go, url.go, click.go)
│   ├── cache/redis.go
│   ├── config/config.go
│   ├── handler/          (helpers.go, auth.go, redirect.go, url.go)
│   └── middleware/        (auth.go, ratelimit.go)
├── migrations/           (001_schema.sql, 002_seed.sql)
├── nginx/nginx.conf
├── docker-compose.yml
├── Dockerfile.api
├── Makefile
├── go.mod
├── .gitignore
└── README.md
```

30 files total. Same layer structure as yelp, but simpler (no Elasticsearch, no syncer, no web frontend, no authz policies).

---

## Domain Types

**URL** — `internal/domain/url.go`:
- `ID uuid.UUID`, `ShortCode string` (unique, 7 chars), `OriginalURL string`
- `UserID *uuid.UUID` (nullable for anonymous), `ClickCount int`
- `ExpiresAt *time.Time` (optional TTL), `CreatedAt`, `UpdatedAt`
- Repository: `Create`, `GetByID`, `GetByShortCode`, `ListByUser`, `Delete`, `IncrementClickCount`

**Click** — `internal/domain/click.go`:
- `ID uuid.UUID`, `URLID uuid.UUID`, `Referrer *string`, `UserAgent *string`, `IPAddress string`, `Country *string`, `CreatedAt`
- Repository: `Create`, `ListByURL(ctx, urlID, limit, offset) ([]*Click, int, error)`

**User** — `internal/domain/user.go`:
- Same as yelp minus Role field (no admin/moderator needed)
- Repository: `Create`, `GetByID`, `GetByEmail`

---

## Service Layer

**URLService** — the core service:
- Fields: `repo`, `cache Cache`, `counter *cache.RedisCounter`, `clicks chan *domain.Click`
- `Create`: generate base62 code, persist, cache `url:{shortCode}` → original URL (5 min TTL), retry on collision
- `Resolve`: Redis cache-aside on `url:{shortCode}`, check expiry, return URL for redirect
- `RecordClick`: non-blocking — sends to buffered channel + Redis INCR for real-time count
- `Delete`: remove from Postgres + invalidate Redis cache
- Background goroutine drains click channel → Postgres INSERT

**AuthService** — same as yelp (bcrypt cost 12, HMAC-SHA256 JWT, 24h expiry), minus role handling.

**ClickService** — thin wrapper for `ListByURL` pagination.

**RedisCounter** — new addition alongside `RedisCache`: atomic `Increment`/`Get` for click counts.

---

## Commit Plan

| # | Files | Description |
|---|-------|-------------|
| 1 | go.mod, .gitignore, config.go, user.go, url.go, click.go | Foundation: module, config, domain types |
| 2 | service/cache.go, cache/redis.go, postgres/user.go, postgres/url.go, postgres/click.go | Infrastructure: cache + repositories |
| 3 | service/auth.go, service/url.go, service/click.go | Business logic: cache-aside + async clicks |
| 4 | middleware/auth.go, middleware/ratelimit.go | JWT auth + per-endpoint rate limiting |
| 5 | handler/helpers.go, handler/auth.go, handler/redirect.go, handler/url.go | HTTP handlers |
| 6 | cmd/server/main.go | Server entry point with routing |
| 7 | 001_schema.sql, 002_seed.sql | Database schema + seed data |
| 8 | Dockerfile.api, docker-compose.yml, nginx/nginx.conf | Docker + CDN caching |
| 9 | Makefile, README.md | Build targets + documentation |

---

## Database Schema (key tables)

```sql
-- urls: UNIQUE index on short_code for fast redirect lookups
-- urls.user_id: ON DELETE SET NULL (URLs survive user deletion)
-- clicks: ON DELETE CASCADE from urls, indexed on (url_id, created_at DESC)
-- clicks.ip_address VARCHAR(45) fits both IPv4 and IPv6
```

---

## Verification

1. `docker compose up -d` — all 4 services start and pass healthchecks
2. `POST /api/auth/register` → get JWT token
3. `POST /api/urls` with token → get short URL with 7-char code
4. `GET /{shortCode}` → 301 redirect to original URL
5. Repeat step 4 → `X-Cache-Status: HIT` header confirms Nginx CDN cache
6. `GET /api/urls/{id}/stats` → click count incremented
7. Rate limit: 11th URL creation within 1 minute → 429
8. Expired URL: set `expires_at` in past → 404 on redirect
