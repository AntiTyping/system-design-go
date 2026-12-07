# Yelp Clone — System Design in Go

A production-style Yelp clone demonstrating system design patterns: hexagonal architecture, full-text search with Elasticsearch, Redis caching, JWT authentication, Pundit-style authorization, and a React SPA — all orchestrated with Docker Compose behind an Nginx reverse proxy.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Nginx (:80)                          │
│              Reverse proxy · Gzip · Response cache          │
├──────────────────────────┬──────────────────────────────────┤
│        /api/*            │             /*                   │
│     API Server (:8080)   │      React SPA (:5173)           │
│     Go · Chi router      │      Vite · TypeScript           │
├──────────────────────────┴──────────────────────────────────┤
│                     Data Layer                              │
│  PostgreSQL (:5432)  ·  Redis (:6379)  ·  Elasticsearch     │
│   Primary store        Cache + rate       Full-text search  │
│                        limiting           + geo queries     │
├─────────────────────────────────────────────────────────────┤
│                     Syncer (background)                     │
│           Polls Postgres → indexes into Elasticsearch       │
└─────────────────────────────────────────────────────────────┘
```

## System Design Features

### Hexagonal Architecture

The backend follows ports-and-adapters (hexagonal) architecture. The domain layer defines interfaces; adapters implement them against specific technologies.

```
internal/
├── domain/           # Entities + repository interfaces (ports)
│   ├── business.go   # Business entity + BusinessRepository
│   ├── review.go     # Review entity + ReviewRepository
│   ├── user.go       # User entity + UserRepository
│   ├── search.go     # SearchParams/Result + SearchRepository
│   ├── category.go   # Category entity
│   └── role.go       # Role enum (guest/user/moderator/admin)
├── repository/       # Adapters
│   ├── postgres/     # PostgreSQL implementations
│   └── elasticsearch/# Elasticsearch implementation
├── service/          # Application services (business logic)
├── cache/            # Redis cache adapter
├── authz/            # Authorization policies
├── middleware/        # HTTP middleware (auth, rate limiting)
├── handler/          # HTTP handlers
└── config/           # Environment configuration
```

### Full-Text Search with Elasticsearch

- **Multi-field search** — queries match against business name (3x boost), description, categories, and city
- **Geo-distance filtering** — filter businesses within a radius of a lat/lng point
- **Faceted filtering** — filter by category, minimum rating, and price range
- **Autocomplete suggestions** — completion suggester on business names for type-ahead search
- **Sorted results** — by average rating descending, then relevance score

### Data Synchronization (Syncer)

A background service (`cmd/syncer`) keeps Elasticsearch in sync with PostgreSQL:

- **Full sync on startup** — indexes all businesses with their categories, ratings, and geo coordinates
- **Poll-based incremental sync** — every 5 seconds, re-indexes businesses updated in the last 10 seconds
- **Index management** — creates the Elasticsearch index with proper mappings (text, keyword, geo_point, completion) on startup

### Redis Caching

Two-tier caching strategy:

- **Application-level cache** (`internal/cache/redis.go`) — generic `Cache` interface with `Get`/`Set`/`Delete`, used by services to cache business listings, review counts, and search results with configurable TTLs
- **Rate limiting** (`internal/middleware/ratelimit.go`) — Redis-backed sliding window rate limiter (30 requests/minute per user ID or IP address) with `Retry-After` header

### Nginx Reverse Proxy

- **Unified entry point** on port 80 — routes `/api/*` to the Go API, `/*` to the React dev server
- **Response caching** — search results cached 30s, business listings cached 60s, with `X-Cache-Status` header
- **Gzip compression** — enabled for JSON, JavaScript, CSS
- **WebSocket support** — proxies Vite HMR connections for live frontend reloading

### JWT Authentication

- **Registration and login** — bcrypt password hashing via `golang.org/x/crypto`
- **JWT tokens** — signed with HMAC-SHA256, carrying `sub` (user ID) and `role` claims
- **Dual middleware** — `AuthMiddleware` (required, returns 401) and `OptionalAuthMiddleware` (parses if present, never rejects) for endpoints like `/api/abilities` that work for both guests and authenticated users

### Pundit-Style Authorization

Declarative, per-model policy structs inspired by Ruby's Pundit gem:

- **Policy per resource** — `ReviewPolicy`, `BusinessPolicy`, `CategoryPolicy`, `UserPolicy`
- **Method per action** — `CanRead()`, `CanCreate()`, `CanUpdate()`, `CanDelete()` returning bool
- **Type-safe** — `ReviewPolicy` holds `*domain.Review` directly, no `any` type assertions
- **Ownership checks** — `ReviewPolicy.CanUpdate()` checks `review.UserID == subject.ID` for regular users, allows unconditionally for moderators/admins
- **Policy interface** — shared `Policy` interface enables the abilities API endpoint to iterate all resources
- **Frontend integration** — `GET /api/abilities` returns class-level permissions; React `<Can>` component and `useAbilities` hook gate UI

| Role | Business | Review | Category | User |
|------|----------|--------|----------|------|
| Guest | read | read | read | — |
| User | read | read, create, update*, delete* | read | — |
| Moderator | read | read, create, update, delete | read | — |
| Admin | all | all | all | all |

\* own reviews only

### CORS Configuration

- Explicit origin allowlist (configurable via `ALLOWED_ORIGINS` env var)
- Supports credentialed requests for JWT token passing
- Preflight caching (5 minutes)

### Database Schema

Three migrations in `migrations/`:

1. **001_schema.sql** — businesses, categories, business_categories (many-to-many), users, reviews (with unique constraint on user+business), trigger to auto-update `avg_rating` and `review_count`
2. **002_seed.sql** — sample businesses, categories, and associations
3. **003_add_user_role.sql** — adds `role` column with CHECK constraint to users table

### React Frontend

SPA built with Vite, TypeScript, React Router, and TanStack Query:

- **Pages** — Home (business listing), Business detail (with reviews), Search results, Login, Register
- **Components** — SearchBar with debounced autocomplete, StarRating, ReviewForm (create + inline edit), BusinessCard
- **Auth** — AuthContext with JWT decode, ProtectedRoute component
- **Authorization** — `useAbilities` hook fetches permissions, `<Can>` component gates UI declaratively

### Penetration Test Suite

Automated security tests in `pentest/` covering:

- **Authentication** — JWT none-algorithm, expired tokens, tampered signatures, role escalation, brute force
- **Authorization** — IDOR on review update/delete, unauthenticated access, privilege escalation
- **Injection** — SQL injection, XSS, Elasticsearch injection, path traversal, header injection
- **API abuse** — invalid inputs, oversized payloads, verb tampering, rate limit bypass, CORS
- **Infrastructure** — exposed ports, missing auth on Redis/Elasticsearch, security headers, error info leak

## Quick Start

```bash
# Start all services
make up

# Open in browser
open http://localhost

# Run penetration tests
make pentest
```

## Makefile Targets

| Target | Description |
|--------|-------------|
| `make build` | Build server and syncer binaries |
| `make test` | Run Go unit tests |
| `make pentest` | Run security penetration test suite |
| `make lint` | Run vet + golangci-lint |
| `make up` | Start all Docker Compose services |
| `make down` | Stop all services |
| `make logs` | Tail logs from all services |
| `make ps` | Show service status |
| `make build-api` | Rebuild API and syncer Docker images |
| `make build-web` | Rebuild frontend Docker image |
| `make migrate` | Run schema + seed migrations |
| `make migrate-role` | Run role migration |
| `make dev-server` | Run API server locally (outside Docker) |
| `make dev-syncer` | Run syncer locally (outside Docker) |

## Services

| Service | Port | Technology |
|---------|------|------------|
| Nginx | 80 | Reverse proxy + cache |
| API | 8080 | Go 1.22, Chi router |
| Web | 5173 | Vite, React, TypeScript |
| PostgreSQL | 5432 | Primary data store |
| Redis | 6379 | Cache + rate limiting |
| Elasticsearch | 9200 | Full-text search + geo |
| Syncer | — | Background data sync |

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/auth/register` | — | Register new user |
| POST | `/api/auth/login` | — | Login, returns JWT |
| GET | `/api/businesses` | — | List businesses |
| GET | `/api/businesses/:id` | — | Get business detail |
| GET | `/api/businesses/:id/reviews` | — | List reviews for business |
| POST | `/api/businesses/:id/reviews` | Required | Create review |
| PUT | `/api/reviews/:id` | Required | Update review (owner/mod/admin) |
| DELETE | `/api/reviews/:id` | Required | Delete review (owner/mod/admin) |
| GET | `/api/search` | — | Full-text search with filters |
| GET | `/api/search/suggest` | — | Autocomplete suggestions |
| GET | `/api/categories` | — | List categories |
| GET | `/api/abilities` | Optional | Current user's permissions |
| GET | `/health` | — | Health check |

## Tech Stack

**Backend:** Go 1.22, Chi, pgx, go-redis, golang-jwt, bcrypt

**Frontend:** React 18, TypeScript, Vite, TanStack Query, React Router

**Infrastructure:** PostgreSQL 16, Redis 7, Elasticsearch 8.12, Nginx, Docker Compose
