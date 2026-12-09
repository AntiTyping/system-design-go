# System Design in Go

A collection of production-style system design projects implemented in Go. Each project tackles a real-world application, demonstrating distributed systems patterns, scalable architectures, and modern infrastructure — the kind of problems discussed in system design interviews, built as working code.

## Projects

| Project | Description |
|---------|-------------|
| [yelp/](yelp/) | **Yelp Clone** — Business listings with reviews, full-text search (Elasticsearch), Redis caching, JWT auth, Pundit-style authorization, Postgres-to-ES data syncer, Nginx reverse proxy with response caching, and a React SPA. 7 Docker Compose services. |
| [bitly/](bitly/) | **Bitly Clone** — URL shortener with three-layer redirect caching (Nginx CDN + Redis + Postgres), async click tracking via buffered channels, per-endpoint rate limiting, Base62 short codes, and JWT auth. 4 Docker Compose services. |
