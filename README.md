# Snippy

A lightweight, self-hosted pastebin service with syntax highlighting, TTL expiration, and burn-after-read functionality. Built with Go, PostgreSQL, Redis, and htmx.

## Features

- **Syntax Highlighting** - 100+ languages via Chroma (Monokai theme)
- **TTL Expiration** - Auto-delete pastes after configurable time
- **Burn After Read** - Self-destructing pastes for sensitive data
- **Rate Limiting** - Token bucket (10 req/s per IP)
- **Redis Caching** - Sub-millisecond paste retrieval
- **Web UI** - Clean htmx-powered interface
- **REST API** - JSON endpoints for programmatic access
- **Raw/HTML/JSON Views** - Multiple output formats

## Quick Start

```bash
# Start dependencies
docker compose up -d

# Run server
make run
# or
go run ./cmd/snippy
```

Open http://localhost:8080

## API Usage

```bash
# Create paste
curl -X POST http://localhost:8080/api/pastes \
  -H "Content-Type: application/json" \
  -d '{"content": "fmt.Println(\"hello\")", "language": "go", "ttl_seconds": 3600}'

# View paste (HTML)
curl http://localhost:8080/p/{id}

# View raw
curl http://localhost:8080/p/{id}?raw=1

# View JSON
curl http://localhost:8080/api/pastes/{id}

# Delete
curl -X DELETE http://localhost:8080/api/pastes/{id}
```

## Configuration

| Env Var | Default | Description |
|---------|---------|-------------|
| `PORT` | `8080` | HTTP port |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5433/snippy?sslmode=disable` | PostgreSQL connection |
| `REDIS_ADDR` | `localhost:6379` | Redis connection |
| `MAX_PASTE_SIZE` | `1048576` | Max paste size (bytes) |
| `CACHE_TTL` | `5m` | Redis cache TTL |

## Architecture

```
cmd/snippy/           # Entry point
internal/
  handler/            # HTTP handlers (API + Web UI)
  service/            # Business logic
  store/              # PostgreSQL + Redis cache
  model/              # Data structures
pkg/
  config/             # Environment configuration
  util/               # ID generation, syntax highlighting
web/templates/        # Templ + htmx components
```

## Tech Stack

- **Go 1.23+** - Standard library HTTP, clean architecture
- **PostgreSQL** - Persistent storage
- **Redis** - Caching layer
- **Chroma** - Syntax highlighting (Monokai)
- **templ + htmx** - Server-rendered reactive UI
- **Docker Compose** - Local development