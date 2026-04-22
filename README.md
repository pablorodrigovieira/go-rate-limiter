# Rate Limiter with Go and Redis

## Description

This project implements an HTTP Rate Limiter middleware in Go with Redis as the persistence layer.

It supports two limiting strategies:

- Per IP address
- Per API token (via request header)

Token rules always take precedence over IP rules.

When the request limit is exceeded, the subject (IP or token) is blocked for a configurable duration and receives HTTP 429 with this message:

you have reached the maximum number of requests or actions allowed within a certain time frame

---

## Business Rules Implemented

- IP rate limit is configurable per time window.
- Token rate limit is configurable per time window.
- Token has precedence over IP when both are present.
- Block duration is configurable.
- Block response:
  - Status code: 429
  - Body: fixed message above

---

## Architecture

- Rate limit business logic is isolated in the service layer.
- HTTP concerns are isolated in middleware.
- Persistence follows the Strategy pattern through a `Store` interface.
- Current strategy implementation: Redis.

Project structure:

- `cmd/server`: application bootstrap.
- `internal/config`: environment loading and validation.
- `internal/limiter`: rate limit domain logic and contracts.
- `internal/middleware`: HTTP middleware.
- `internal/store`: Redis strategy implementation.

---

## Running with Docker Compose

1. Copy the example file:

```bash
cp .env.example .env
```

2. Start the full environment:

```bash
docker compose up -d --build
```

Available services:

- Application: `http://localhost:8080`
- Redis: `localhost:6379`

---

## Running Locally

1. Copy environment file:

```bash
cp .env.example .env
```

2. If running Redis locally, update `.env`:

```dotenv
REDIS_ADDR=localhost:6379
```

3. Run the app:

```bash
go mod tidy
go run ./cmd/server
```

---

## Environment Variables

All variables are configured in `.env`:

| Variable                    | Description                                     | Default      |
| --------------------------- | ----------------------------------------------- | ------------ |
| `PORT`                      | HTTP server port                                | `8080`       |
| `REDIS_ADDR`                | Redis host and port                             | `redis:6379` |
| `REDIS_PASSWORD`            | Redis password                                  | empty        |
| `REDIS_DB`                  | Redis database index                            | `0`          |
| `IP_RATE_LIMIT`             | Request limit per IP per window                 | `10`         |
| `TOKEN_RATE_LIMIT`          | Default request limit per token per window      | `100`        |
| `TOKEN_LIMITS`              | Specific token limits (`tokenA:100,tokenB:50`)  | empty        |
| `BLOCK_DURATION_SECONDS`    | Block duration in seconds after exceeding limit | `300`        |
| `RATE_LIMIT_WINDOW_SECONDS` | Counting window in seconds                      | `1`          |
| `API_KEY_HEADER`            | Header used to read token                       | `API_KEY`    |

---

## API Usage

### Health Endpoint

```http
GET http://localhost:8080/
```

Expected response:

```text
ok
```

### Request with Token

```http
GET http://localhost:8080/
API_KEY: my-token
```

If the token limit is exceeded:

```http
HTTP/1.1 429 Too Many Requests
```

```text
you have reached the maximum number of requests or actions allowed within a certain time frame
```

---

## Ready-made Requests

Use `api/api.http` to run manual scenarios directly in VS Code:

- Health check
- IP-based limiting and overflow
- Token-based limiting
- Token precedence over IP
- Block window behavior

---

## Automated Tests

Run all tests:

```bash
go test ./...
```

Covered scenarios include:

- Blocking after limit exceeded.
- Token precedence over IP.
- Middleware returning HTTP 429.

---

## Switching Persistence Strategy

The limiter depends on the `Store` interface (`internal/limiter`).

To swap Redis for another backend:

1. Implement the `Store` interface.
2. Inject the new implementation in `cmd/server`.
3. Keep middleware and business logic unchanged.

---

Repository: <https://github.com/pablorodrigovieira/go-rate-limiter>
