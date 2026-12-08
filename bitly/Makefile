.PHONY: build test lint vet fmt clean \
       up down restart logs ps \
       build-api migrate dev-server

# --- Build ---
build:
	CGO_ENABLED=0 go build -o server ./cmd/server

clean:
	rm -f server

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
	@echo "Opening http://localhost:81 ..."
	@open http://localhost:5173/

down:
	docker compose down

restart:
	docker compose restart

logs:
	docker compose logs -f

ps:
	docker compose ps

build-api:
	docker compose build api

# --- Database ---
migrate:
	@echo "Running migrations against local postgres..."
	PGPASSWORD=bitly_dev psql -h localhost -U bitly -d bitly -f migrations/001_schema.sql
	PGPASSWORD=bitly_dev psql -h localhost -U bitly -d bitly -f migrations/002_seed.sql

# --- Local dev (outside Docker) ---
dev-server:
	go run ./cmd/server
