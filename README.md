# Rate-Limited API Service

A Go HTTP service with per-user rate limiting and request statistics.

## How to Run

```bash
# Requires Go 1.22+
go run main.go
```

The server starts on `http://localhost:8080` with a default rate limit of 5 requests per user per 60 seconds.

### Configuration (Environment Variables)

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `RATE_LIMIT` | `5` | Max requests per user per window |
| `RATE_WINDOW_SECONDS` | `60` | Rate limit window in seconds |

```bash
# Example: 10 requests per 30 seconds on port 3000
RATE_LIMIT=10 RATE_WINDOW_SECONDS=30 PORT=3000 go run main.go
```

## API Endpoints

### POST /request

Accepts a user request with rate limiting.

```bash
curl -X POST http://localhost:8080/request \
  -H "Content-Type: application/json" \
  -d '{"user_id": "alice", "payload": {"action": "purchase"}}'
```

**Success (200):**
```json
{"status": "accepted"}
```

**Rate limited (429):**
```
Retry-After: 12

{"error": "rate limit exceeded"}
```

### GET /stats

Returns per-user request statistics.

```bash
curl http://localhost:8080/stats
```

**Response:**
```json
{
  "alice": {
    "total_requests": 7,
    "accepted_count": 5,
    "rejected_count": 2
  }
}
```

## Design Decisions

1. **Sliding window log for rate limiting** — Tracks exact timestamps of each request per user. More accurate than fixed-window counters since it prevents burst-at-boundary exploits.

2. **Single global mutex on the rate limiter** — Simple and correct under concurrency. For this scale, lock contention is negligible.

3. **Separate store and rate limiter** — Clean separation of concerns. The store tracks cumulative stats; the rate limiter handles the allow/deny decision. Either can be swapped independently.

4. **`sync.RWMutex` on the store** — Allows concurrent reads on `/stats` while writes are exclusive.

5. **Go 1.22 enhanced routing** — Uses `"POST /request"` pattern matching in `http.ServeMux`, eliminating the need for third-party routers.

6. **`Retry-After` header (Bonus)** — When rate-limited, the response includes a `Retry-After` header indicating how many seconds the client should wait before retrying.

## What I Would Improve With More Time

- Use Redis or a database for persistence and distributed rate limiting
- Add request queueing instead of rejecting excess requests outright
- Deploy on a cloud platform (e.g., Azure) with containerization
- Add observability (structured logging, metrics, tracing)
- Implement graceful shutdown and authentication
