# Source Asia Backend Assessment

Two HTTP API servers in a single Go module. Pure stdlib — no external dependencies.

> **Note:** This README was written with the assistance of Claude. The code, architecture, and design decisions are my own; Claude was used to help structure and write the documentation.

```
cmd/
  ratelimit-api/   → Part 1: Rate-limited request API  (default :8000)
  product-api/     → Part 2: Product catalog API       (default :8001)
```

---

## Running

### Clone this repository first.

### Part 1 — Rate-limit API

```bash
go run ./cmd/ratelimit-api
# [ratelimit-api] listening on :8000  (limit: 5 req / 60s)
```

### Part 2 — Product catalog API

```bash
go run ./cmd/product-api
# [product-api] listening on :8001
```

### Run both at the same time (two terminals)

```bash
# Terminal 1
go run ./cmd/ratelimit-api

# Terminal 2
go run ./cmd/product-api
```

### Environment variables

| Variable | Binary | Default | Description |
|---|---|---|---|
| `PORT` | ratelimit-api | `8000` | Listen port |
| `RATE_LIMIT_REQUESTS` | ratelimit-api | `5` | Max requests per user per window |
| `RATE_LIMIT_WINDOW_SECONDS` | ratelimit-api | `60` | Window size in seconds |
| `PRODUCT_PORT` | product-api | `8001` | Listen port |

```bash
PORT=9000 RATE_LIMIT_REQUESTS=10 go run ./cmd/ratelimit-api
PRODUCT_PORT=9001 go run ./cmd/product-api
```

---

## Running tests

```bash
# All tests, with race detector
go test ./tests/... -v -race

# Part 1 only
go test ./tests/ratelimit/... -v -race

# Part 2 only
go test ./tests/product/... -v -race
```

**25 tests total — 13 product, 12 rate-limit. All pass with `-race`.**

---

## Part 1 — Rate-limit API

### `POST /request`

**Request body:**
```json
{
  "user_id": "alice",
  "payload": { "action": "buy", "item": "widget" }
}
```

`payload` accepts any valid JSON value (object, array, string, number, boolean). `null` is rejected.

**Success — 200 OK:**
```json
{
  "status":  "accepted",
  "user_id": "alice",
  "payload": { "action": "buy", "item": "widget" }
}
```

> **Status code choice: 200 OK (not 201 Created)**
> `201` is for endpoints that mint a new resource with a URI the caller can later GET.
> `POST /request` is a command endpoint — it processes a payload and confirms receipt.
> No resource is created, no `Location` header is returned, so `200` is correct.

**Rate limit exceeded — 429 Too Many Requests:**
```json
{ "error": "rate limit exceeded: maximum 5 requests per 60 seconds" }
```
Includes `Retry-After: <seconds>` header — computed as the time until the oldest in-window request expires.

**Validation errors — 400 Bad Request:**
```json
{ "error": "user_id is required and must not be empty" }
{ "error": "payload is required and must not be null" }
{ "error": "invalid JSON: ..." }
```

---

### `GET /stats`

**Response — 200 OK:**
```json
{
  "users": {
    "alice": {
      "accepted_current_window": 3,
      "rejected_total": 1
    }
  }
}
```

| Field | Description |
|---|---|
| `accepted_current_window` | Requests accepted in the current rolling window |
| `rejected_total` | **Cumulative** since process start — not reset per window |

`rejected_total` is cumulative because per-window reset loses abuse history. Cumulative counts are more useful for dashboards and alerting.

---

### Rate limiting design

**Rolling window** (not fixed/tumbling).

Each request is accepted if the number of accepted timestamps in `[now - window, now)` is less than the limit. This prevents the fixed-window double-burst: 5 requests at the end of minute 1 + 5 at the start of minute 2 = 10 in under 2 seconds.

**Concurrency:** a single `sync.Mutex` guards all shared state. The window check and timestamp append are atomic within one lock acquisition — no TOCTOU race possible. Verified with `go test -race` across 50 concurrent goroutines.

---

### curl examples — Part 1

```bash
BASE="http://localhost:8000"

# ── POST /request — accepted ─────────────────────────────────────────────────
curl -s -X POST "$BASE/request" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"alice","payload":{"action":"buy","item":"widget"}}' | jq
# HTTP 200 OK
# {
#   "status":  "accepted",
#   "user_id": "alice",
#   "payload": { "action": "buy", "item": "widget" }
# }

# ── POST /request — payload can be any JSON type ─────────────────────────────
curl -s -X POST "$BASE/request" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"bob","payload":"just a string"}' | jq
# HTTP 200 OK
# {
#   "status":  "accepted",
#   "user_id": "bob",
#   "payload": "just a string"
# }

# ── POST /request — hit the rate limit (6th request returns 429) ─────────────
for i in $(seq 1 6); do
  echo -n "Request $i: "
  curl -s -o /dev/null -w "%{http_code}\n" -X POST "$BASE/request" \
    -H "Content-Type: application/json" \
    -d '{"user_id":"alice","payload":"ping"}'
done
# Request 1: 200
# Request 2: 200
# Request 3: 200
# Request 4: 200
# Request 5: 200
# Request 6: 429

# ── POST /request — see the 429 body and Retry-After header ──────────────────
curl -si -X POST "$BASE/request" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"alice","payload":"ping"}' | grep -E "HTTP|Retry-After|error"
# HTTP/1.1 429 Too Many Requests
# Retry-After: 58
# { "error": "rate limit exceeded: maximum 5 requests per 60 seconds" }

# ── GET /stats ────────────────────────────────────────────────────────────────
curl -s "$BASE/stats" | jq
# HTTP 200 OK
# {
#   "users": {
#     "alice": {
#       "accepted_current_window": 5,
#       "rejected_total": 2
#     },
#     "bob": {
#       "accepted_current_window": 1,
#       "rejected_total": 0
#     }
#   }
# }

# ── POST /request — validation: empty user_id ────────────────────────────────
curl -s -X POST "$BASE/request" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"","payload":"x"}' | jq
# HTTP 400 Bad Request
# { "error": "user_id is required and must not be empty" }

# ── POST /request — validation: missing payload ───────────────────────────────
curl -s -X POST "$BASE/request" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"alice","payload":null}' | jq
# HTTP 400 Bad Request
# { "error": "payload is required and must not be null" }

# ── POST /request — validation: invalid JSON ─────────────────────────────────
curl -s -X POST "$BASE/request" \
  -H "Content-Type: application/json" \
  -d '{bad}' | jq
# HTTP 400 Bad Request
# { "error": "invalid JSON: invalid character 'b' looking for beginning of object key string" }
```

---

## Part 2 — Product catalog API

### `POST /products`

```json
{
  "name": "Widget A",
  "sku": "SKU-001",
  "image_urls": ["https://cdn.example.com/products/sku-001/img-1.jpg"],
  "video_urls": ["https://cdn.example.com/products/sku-001/demo.mp4"]
}
```

**Responses:**
- `201 Created` — full product detail including assigned `id`
- `400 Bad Request` — validation failure
- `409 Conflict` — SKU already exists (409 chosen over 400: duplicate SKU is a resource-state conflict, not a malformed request)

---

### `GET /products`

Paginated list. **Never returns `image_urls` or `video_urls` arrays.**

| Param | Default | Max |
|---|---|---|
| `limit` | 20 | 100 |
| `offset` | 0 | — |

```json
{
  "data": [{
    "id": "a3f1...",
    "name": "Widget A",
    "sku": "SKU-001",
    "image_count": 2,
    "video_count": 1,
    "thumbnail_url": "https://cdn.example.com/.../img-1.jpg",
    "created_at": "2025-01-01T12:00:00Z"
  }],
  "total": 1,
  "limit": 20,
  "offset": 0
}
```

---

### `GET /products/{id}`

Full detail including all media URLs. `404` if unknown.

---

### `POST /products/{id}/media`

Appends URLs to an existing product. At least one URL required; `400` otherwise. `404` if unknown.

---

### Validation rules

| Rule | Detail |
|---|---|
| `name` | Required, non-empty |
| `sku` | Required, non-empty, unique |
| URL scheme | `http` or `https` only |
| URL format | Valid absolute URL with non-empty host |
| URL length | Max 2 048 characters |
| URLs per array | Max 20 per request |

---

### curl examples — Part 2

```bash
BASE="http://localhost:8001"

# Create a product
curl -s -X POST "$BASE/products" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Widget A",
    "sku": "SKU-001",
    "image_urls": ["https://cdn.example.com/img-1.jpg","https://cdn.example.com/img-2.jpg"],
    "video_urls": ["https://cdn.example.com/demo.mp4"]
  }' | jq

# List products
curl -s "$BASE/products?limit=5" | jq

# Get product by ID (replace <id> with value from create response)
curl -s "$BASE/products/<id>" | jq

# Add media
curl -s -X POST "$BASE/products/<id>/media" \
  -H "Content-Type: application/json" \
  -d '{"image_urls":["https://cdn.example.com/img-3.jpg"]}' | jq

# Duplicate SKU → 409
curl -s -X POST "$BASE/products" \
  -H "Content-Type: application/json" \
  -d '{"name":"Widget B","sku":"SKU-001"}' | jq
```

Seed 1 000 products for performance testing (requires `curl`):
```bash
bash seed.sh http://localhost:8001
```

---

## Data model (Part 2)

### How products and media are stored in memory

The store uses four fields, all protected by a single `sync.RWMutex`:

```
Store
├── products   map[string]*Product       // id → {id, name, sku, created_at}
├── media      map[string]*ProductMedia  // id → {image_urls[], video_urls[]}
├── skuIndex   map[string]string         // sku → id
└── orderedIDs []string                  // insertion-ordered list of IDs
```

**`products` and `media` are deliberately separate maps.**

Every product has exactly two entries — one in `products` (four scalar fields) and one in `media` (two URL slices). They share the same `id` key. This split is the core design decision: code that only needs the product's name or SKU never touches the URL slices, and code that serialises the URL slices only runs when a single product is being fetched by ID.

`skuIndex` maps every SKU directly to its product ID. When `POST /products` arrives, the uniqueness check is a single map lookup — O(1) regardless of how many products exist. Without this index, checking uniqueness would require scanning the entire `products` map.

`orderedIDs` is an append-only slice that records insertion order. Pagination slices it with `orderedIDs[offset : offset+limit]`, giving a stable, consistent page order without sorting on every request.

---

### How list and detail queries differ

**`GET /products` (list)**

```go
// For each id in orderedIDs[offset:offset+limit]:
p := s.products[id]            // reads 4 fields: id, name, sku, created_at
m := s.media[id]               // reads the media struct pointer only
item.ImageCount = len(m.ImageURLs)  // counts elements — never iterates or copies them
item.VideoCount = len(m.VideoURLs)
item.ThumbnailURL = m.ImageURLs[0]  // reads exactly one string if present
```

The list query touches the `products` map and calls `len()` on the media slices. It never ranges over the URL strings, never copies them, and never passes them to the JSON encoder. With 1 000 products storing 10 images each, `GET /products?limit=20` reads 20 product structs and 40 integers. The 10 000 URL strings are not touched.

**`GET /products/{id}` (detail)**

```go
p := s.products[id]   // reads core fields
m := s.media[id]      // reads the full URL slices
// both are included in the response
```

The detail query loads both maps for a single product and serialises everything, including the full URL arrays. This is intentional: the detail page needs all media, so there is no benefit in hiding it. The cost is proportional to the number of URLs for that one product, not the total number of URLs in the system.

**The key difference in one sentence:** the list query uses `len()` to count URLs; the detail query uses the slices themselves. The separation of `products` and `media` into distinct maps makes this distinction enforceable in code — it is structurally impossible for the list path to accidentally include URL data, because it never receives a value of a type that contains URLs.

---

## What would change with PostgreSQL and a CDN in production

### Database schema

The same logical separation that exists between the in-memory `products` and `media` maps maps directly to two tables:

```sql
CREATE TABLE products (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT        NOT NULL,
    sku        TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT products_sku_unique UNIQUE (sku)
);

CREATE TABLE product_media (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID        NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    media_type TEXT        NOT NULL CHECK (media_type IN ('image', 'video')),
    url        TEXT        NOT NULL,
    position   INT         NOT NULL DEFAULT 0,
    CONSTRAINT product_media_url_length CHECK (char_length(url) <= 2048)
);

CREATE INDEX idx_product_media_product_id ON product_media(product_id);
```

`UNIQUE (sku)` on the `products` table replaces the in-memory `skuIndex`. The database enforces this constraint at the storage level, so concurrent `INSERT` statements from multiple instances cannot produce duplicates even without application-level locking.

### List query — counts only, no URL strings loaded

The list endpoint's performance requirement survives the move to PostgreSQL because the same separation is expressed as a SQL aggregate:

```sql
SELECT
    p.id,
    p.name,
    p.sku,
    p.created_at,
    COUNT(m.id) FILTER (WHERE m.media_type = 'image') AS image_count,
    COUNT(m.id) FILTER (WHERE m.media_type = 'video') AS video_count,
    MIN(m.url)  FILTER (WHERE m.media_type = 'image') AS thumbnail_url
FROM products p
LEFT JOIN product_media m ON m.product_id = p.id
GROUP BY p.id
ORDER BY p.created_at DESC
LIMIT $1 OFFSET $2;
```

`COUNT` and `MIN` are aggregates computed by the database engine. The URL strings are read by the engine to compute `MIN`, but they are never transmitted to the application — only the single shortest (or first-inserted, with a `position` sort) URL is returned as `thumbnail_url`. This mirrors the in-memory behaviour exactly.

### Detail query — one product's URLs only

```sql
SELECT url, media_type, position
FROM product_media
WHERE product_id = $1
ORDER BY media_type, position;
```

Combined with a separate `SELECT * FROM products WHERE id = $1`, this loads everything for one product. The `idx_product_media_product_id` index makes this O(log n) in the number of products, not a full table scan.

### CDN integration

The current API accepts pre-formed CDN URLs (e.g. `https://cdn.example.com/products/sku-001/img-1.jpg`) and stores them as strings. In production, the client would not know the CDN URL in advance — it needs to upload the file first. The standard pattern is:

1. Client calls `POST /uploads/sign` with a filename and content type.
2. The API calls the CDN provider (S3, GCS, Cloudflare R2) to generate a **pre-signed upload URL** and returns it to the client.
3. The client uploads the file directly to the CDN using the pre-signed URL — the API server never receives binary data.
4. The client calls `POST /products` or `POST /products/{id}/media` with the final CDN URL, which the API stores as it does today.

This keeps the API contract identical (URL strings only) while supporting real file uploads. The validation rules (https scheme, max 2 048 chars, valid host) would be extended to check that URLs belong to a known CDN hostname allowlist, preventing clients from storing arbitrary third-party URLs.

### Other production changes

**Pagination** — `LIMIT / OFFSET` degrades on very large tables because the database must scan and discard `offset` rows. Cursor-based pagination using `WHERE created_at < $cursor ORDER BY created_at DESC LIMIT $limit` stays fast regardless of page depth and is the preferred approach once the table grows large.

**Caching** — the list endpoint is a strong candidate for a short-lived cache (e.g. 5–30 seconds in Redis) because product catalogues change infrequently relative to how often they are read. A cache-aside pattern with invalidation on `POST /products` and `POST /products/{id}/media` would dramatically reduce database load at scale.

**Connection pooling** — replace the single `sync.RWMutex` with a PostgreSQL connection pool (`pgxpool` or `database/sql` with `SetMaxOpenConns`). The pool handles concurrency at the driver level, so application code needs no explicit locking.

**Migrations** — introduce a migration tool (`golang-migrate`, `goose`) so schema changes are versioned, repeatable, and reversible. Never run raw `ALTER TABLE` against production manually.

---

## Production limitations (both parts)

| Limitation | Impact | Fix |
|---|---|---|
| **Single instance** | Rate-limit state is process-local; two instances allow 2× the limit per user | Move rate-limit counters to Redis using a sorted set per user for rolling windows |
| **Restart loses all state** | Products and rate-limit counts reset on every deploy | Persist products to PostgreSQL; rate-limit state can reset on restart if Redis is used (short-lived counters) |
| **Global mutex on rate limiter** | All requests serialise through one lock under high concurrency | Shard the user map: `buckets[hash(userID) % 256]`, one mutex per bucket |
| **`rejectedRequests` map grows forever** | Long-running instances with many unique users accumulate entries indefinitely | Add a TTL-based eviction or replace with a fixed-size LRU cache |
| **`/stats` is unauthenticated** | Any client can read per-user request counts | Add API key or JWT authentication |
| **No TLS** | Payloads transmitted in plaintext | Terminate TLS at a reverse proxy (nginx, Caddy) or use `crypto/tls` with auto-cert |
| **No request IDs** | Difficult to correlate logs across services | Add a `X-Request-ID` middleware that generates or propagates a trace ID on every request |
