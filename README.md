# Snippy

A lightweight, self-hosted pastebin service with syntax highlighting, TTL expiration, and burn-after-read functionality. Built with Go, PostgreSQL, Redis, and htmx.

## Motivation

I built Snippy to learn how to build a production-ready Go service with clean architecture. Most pastebin services are either too complex or lack features like burn-after-read and syntax highlighting. Snippy fills that gap with a minimal, self-hostable solution that's easy to deploy and extend.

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

## Usage

### Web Interface

Visit http://localhost:8080 to create pastes with a clean, responsive UI powered by htmx.

### REST API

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

### Burn After Read

Add `"burn_after_read": true` to the create request. The paste will be deleted after the first view.

### TTL Expiration

Set `"ttl_seconds"` to auto-expire the paste (e.g., 3600 for 1 hour, 86400 for 1 day). Set to 0 for no expiration.

## Contributing

### Clone the repo

```bash
git clone https://github.com/irfanekon04/snippy
cd snippy
```

### Start dependencies

```bash
docker compose up -d
```

### Build the binary

```bash
make build
```

### Run the test suite

```bash
make test
```

### Submit a pull request

If you'd like to contribute, please fork the repository and open a pull request to the `main` branch.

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