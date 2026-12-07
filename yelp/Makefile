.PHONY: build server syncer test lint vet fmt clean \
       up down restart logs ps \
       build-api build-web \
       migrate migrate-role \
       dev-server dev-syncer \
       pentest

# --- Build ---

build: server syncer

server:
	CGO_ENABLED=0 go build -o server ./cmd/server

syncer:
	CGO_ENABLED=0 go build -o syncer ./cmd/syncer

clean:
	rm -f server syncer

# --- Quality ---

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

lint: vet
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, running go vet only"; \
	fi

# --- Docker Compose ---

up:
	docker compose up -d

down:
	docker compose down

restart:
	docker compose restart

logs:
	docker compose logs -f

ps:
	docker compose ps

build-api:
	docker compose build api syncer

build-web:
	docker compose build web

# --- Database ---

migrate:
	@echo "Running migrations against local postgres..."
	PGPASSWORD=yelp_dev psql -h localhost -U yelp -d yelp -f migrations/001_schema.sql
	PGPASSWORD=yelp_dev psql -h localhost -U yelp -d yelp -f migrations/002_seed.sql

migrate-role:
	PGPASSWORD=yelp_dev psql -h localhost -U yelp -d yelp -f migrations/003_add_user_role.sql

# --- Local dev (outside Docker) ---

dev-server:
	go run ./cmd/server

dev-syncer:
	go run ./cmd/syncer

# --- Security ---

pentest:
	go test -v -count=1 -timeout=120s ./pentest/...
