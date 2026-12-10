## Overview

`gorate` provides an atomic, thread-safe rate limiting solution suitable for distributed systems. It leverages Redis Lua scripts to ensure that rate-limiting checks and token refills are performed in a single atomic operation, preventing race conditions in high-concurrency environments.

### Key Features

- **Token Bucket Algorithm:** Supports flexible burst capacity and steady-state refill rates.
- **Atomic Operations:** Uses Redis Lua scripting for consistency across multiple service instances.
- **Middleware Support:** Includes Go HTTP middleware for easy integration with existing web servers.
- **Extensible Storage:** Built around a `Store` interface, allowing for alternative backends (e.g., in-memory, Postgres) if needed.

## Architecture

The project is organized into several packages:

- **`internal/bucket`**: Core logic for the token bucket.
- **`internal/store`**: Storage abstractions and the Redis implementation.
- **`internal/middleware`**: HTTP middleware for rate limiting by client IP.
- **`cmd/server`**: Example server implementation.
- **`docker-compose.yml`**: Local Redis instance for development.

## Prerequisites

- [Go](https://golang.org/doc/install) 1.26 or later.
- [Docker](https://docs.docker.com/get-docker/) with Compose (recommended for running Redis), or a [Redis](https://redis.io/docs/getting-started/) instance running locally or accessible via network.

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/nabsk911/gorate.git
cd gorate
```

### 2. Start Redis

The included `docker-compose.yml` runs Redis on `localhost:6379`:

```bash
docker compose up -d redis
```

This starts `redis:8.12-alpine` as the `gorate-redis` container with a healthcheck and `restart: unless-stopped`. Stop it with `docker compose down` when you're done.

If you already have Redis running locally on `localhost:6379`, you can skip this step.

### 3. Install dependencies

```bash
go mod download
```

### 4. Run the server

```bash
go run ./cmd/server
```

The server will start listening on `:8080`.

## Configuration

The default configuration in `main.go` sets up a bucket with:

- **Capacity:** 5 tokens (allows a burst of 5 requests).
- **Refill Rate:** 1 token per second.

You can modify these parameters in `cmd/server/main.go`:

```go
b := bucket.NewBucket(rdb, 10, 2, time.Second)
```

## Usage

### Testing the Rate Limit

You can use `curl` to test the rate limiter:

```bash
# First 5 requests will succeed
for i in {1..6}; do curl -i http://localhost:8080; done
```

When the limit is reached, you will receive a `429 Too Many Requests` response:

```json
{ "error": "rate limit exceeded" }
```

## References

- [Redis Rate Limiter Pattern (Go Implementation Guide)](https://redis.io/docs/latest/develop/use-cases/rate-limiter/go/)
