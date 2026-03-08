# URL Shortener

A high-performance URL shortener built with Golang and Fiber framework.

## Features

- ⚡ Fast URL shortening with Base62 encoding
- 💾 PostgreSQL for data persistence
- 🔴 Redis for caching
- 📊 Click analytics
- 🎯 Custom short codes
- 🚀 Production-ready with Docker

## Tech Stack

- **Backend:** Golang with Fiber framework
- **Database:** PostgreSQL
- **Cache:** Redis
- **Containerization:** Docker

## Getting Started

### Prerequisites

- Go 1.22+
- PostgreSQL 15+
- Redis 7+

### Installation

1. Clone the repository
2. Copy `.env.example` to `.env` and configure
3. Install dependencies: `make install-deps`
4. Run the server: `make run`

## Project Structure
```
url-shortener/
├── cmd/          # Application entry points
├── internal/     # Private application code
├── pkg/          # Public libraries
├── migrations/   # Database migrations
└── docker/       # Docker configuration
```

## API Endpoints

- `POST /api/shorten` - Shorten a URL
- `GET /:code` - Redirect to original URL
- `GET /api/stats/:code` - Get URL statistics
- `GET /health` - Health check

## Development

Run with hot reload:
```bash
make dev
```

Run tests:
```bash
make test
```

Build:
```bash
make build
```

## License

MIT