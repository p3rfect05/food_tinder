# Food Tinder backend

REST API backend for the Food Tinder voting challenge, written in Go with Echo v4, oapi-codegen (strict server mode), and PostgreSQL.

## Live deployment

A temporary instance is deployed on Render at `https://food-tinder.onrender.com` (configured via `render.yaml`). Because it runs on the free tier, the service spins down after 15 minutes of inactivity, so the first request after an idle period can take 15 to 50 seconds while the container wakes up.

## Current architecture

![Current architecture](docs/current_architecture.png)

The service runs as two Go binaries sharing one DI container in `internal/di`:

- `cmd/food-tinder` serves the HTTP API with structured `zap` logging and graceful shutdown. Request and response types and strict Echo handlers are generated from `docs/openapi/swagger.yaml` into `gen/serverhttp/oapi_server.go`.
- `cmd/worker/products-syncer` periodically fetches the catalog from the Foodji machine endpoint and upserts `(id, name, description)` into `products` without touching `total_votes` or `likes`. Separating catalog sync into a worker keeps the HTTP API running even if the external Foodji endpoint is slow or down, and prevents clients from submitting arbitrary product metadata.

PostgreSQL stores three tables (migrations in `build/app/migrations`):

- `sessions (session_id UUID PRIMARY KEY, created_at TIMESTAMPTZ)`
- `products (id UUID PRIMARY KEY, name TEXT, description TEXT, total_votes BIGINT, likes BIGINT)`
- `votes (session_id UUID, product_id UUID, is_like BOOLEAN, PRIMARY KEY (session_id, product_id))`

Vote counters live directly in `products` so reading scores does not run `COUNT(*)` over `votes`. Each vote update runs as a single atomic `WITH` query (`INSERT INTO votes ... ON CONFLICT (session_id, product_id) DO UPDATE SET is_like = EXCLUDED.is_like WHERE votes.is_like <> EXCLUDED.is_like RETURNING product_id, is_like, (xmax = 0) AS inserted` followed by `UPDATE products`). That single statement covers new votes, vote flips between like and dislike, repeated identical requests, and concurrent double-clicks without drifting counters. `POST /api/v1/products/scores` only queries the requested `product_ids` via `WHERE id = ANY($1::uuid[])` and caps batch size with `FOOD_TINDER_MAX_PRODUCT_SCORES_LIMIT` (default `5000`).

The main drawback of this setup is that every read and write goes straight to PostgreSQL. Under heavy traffic, the database will become the bottleneck. In return, you get strict consistency: as soon as a vote request succeeds, the next read immediately reflects it.

## Target architecture for scaling

![Target scaled architecture](docs/target_architecture.png)

If traffic outgrows direct PostgreSQL reads and writes, the next step is to introduce Redis for reads and Apache Kafka for asynchronous batched writes:

- Redis caches active sessions, per-session votes, and aggregated product scores. Most read requests hit Redis and only fall back to PostgreSQL on a cache miss.
- Vote writes move off the synchronous path. The API validates the session, publishes vote events to a Kafka topic partitioned by `product_id`, and responds without waiting for the database. Session creation stays synchronous in PostgreSQL and Redis so a client can vote right after creating a session.
- A separate Go consumer (`Votes consumer`) polls batches from Kafka every 500ms, writes the batch to PostgreSQL, and updates Redis immediately afterward. `Products syncer` also refreshes product metadata in Redis after updating PostgreSQL.
- Redis runs with AOF and RDB enabled so it keeps checkpoints on disk. In the rare case that Redis fails and loses recent in-memory updates, the missing window can be replayed from Kafka while PostgreSQL remains the source of truth.

The tradeoff is eventual consistency instead of strict consistency. Newly submitted votes are not visible in reads until the consumer flushes the next 500ms batch, but the system handles much higher write spikes and takes read load off PostgreSQL.

## How to run

### Docker Compose

```shell
docker compose up --build
```

This starts four services:

1. `postgres` (PostgreSQL 16)
2. `migrate` (applies SQL migrations from `build/app/migrations`)
3. `app` (HTTP API on `http://localhost:8080`)
4. `products-syncer` (syncs products from the Foodji API into `products`)

To stop and remove the containers:

```shell
docker compose down
```

### Local setup

1. Start PostgreSQL and apply `build/app/migrations/000001_init_schema.up.sql`.
2. Export the database connection string:
   ```shell
   export FOOD_TINDER_POSTGRES_URL="postgres://postgres:postgres@localhost:5432/food_tinder?sslmode=disable"
   ```
3. Run the worker and the HTTP server:
   ```shell
   go run ./cmd/worker/products-syncer
   go run ./cmd/food-tinder
   ```

### Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `FOOD_TINDER_POSTGRES_URL` | required | PostgreSQL connection string |
| `FOOD_TINDER_HTTP_SERVER_LISTEN_PORT` | `8080` | HTTP server port |
| `FOOD_TINDER_SERVICE_NAME` | `food-tinder` | Service name in structured logs |
| `FOOD_TINDER_DEBUG` | `false` | Enables debug logging and `debugMessage` in error responses |
| `FOOD_TINDER_LOG_ENABLE_STACKTRACE` | `false` | Includes stacktraces in error logs |
| `FOOD_TINDER_MAX_PRODUCT_SCORES_LIMIT` | `5000` | Maximum number of `product_ids` per scores request |
| `FOOD_TINDER_FOODJI_MACHINE_URL` | `https://amperoid.tenants.foodji.io/machines/4bf115ee-303a-4089-a3ea-f6e7aae0ab94` | Foodji machine products endpoint |
| `FOOD_TINDER_PRODUCTS_SYNCER_CYCLE_TIMEOUT` | `5m` | Interval between product catalog syncs |
| `FOOD_TINDER_SHUTDOWN_DELAY` | `5s` | Graceful shutdown pre-stop delay |
| `FOOD_TINDER_SHUTDOWN_SERVERS_STOP_TIMEOUT` | `8s` | Graceful HTTP shutdown timeout |

## API endpoints

### 1. Create a session

```shell
curl -X POST http://localhost:8080/api/v1/sessions
```

Response (`201 Created`):
```json
{
  "session_id": "2c8d2d2a-8b9a-4f3b-9b70-0f1b61e1d9a2",
  "created_at": "2026-12-10T09:00:00Z"
}
```

### 2. Store or update a product vote

```shell
curl -X PUT http://localhost:8080/api/v1/votes/<product_id> \
  -H "X-Session-ID: <session_id>" \
  -H "Content-Type: application/json" \
  -d '{"is_like": true}'
```

Response (`200 OK`):
```json
{
  "session_id": "2c8d2d2a-8b9a-4f3b-9b70-0f1b61e1d9a2",
  "product_id": "3592a08b-27c0-480e-a3a2-74c5680f7f8a",
  "is_like": true
}
```

### 3. Get existing votes for a session

```shell
curl http://localhost:8080/api/v1/votes \
  -H "X-Session-ID: <session_id>"
```

Response (`200 OK`):
```json
{
  "session_id": "2c8d2d2a-8b9a-4f3b-9b70-0f1b61e1d9a2",
  "votes": [
    {
      "product_id": "3592a08b-27c0-480e-a3a2-74c5680f7f8a",
      "is_like": true
    }
  ]
}
```

### 4. Get aggregated average scores for products

```shell
curl -X POST http://localhost:8080/api/v1/products/scores \
  -H "Content-Type: application/json" \
  -d '{"product_ids": ["3592a08b-27c0-480e-a3a2-74c5680f7f8a"]}'
```

Response (`200 OK`):
```json
{
  "products": [
    {
      "id": "3592a08b-27c0-480e-a3a2-74c5680f7f8a",
      "name": "Cheese and salami sandwich",
      "description": "...",
      "total_votes": 2,
      "likes": 1,
      "average_score": 0.5
    }
  ]
}
```

## Integration tests

Requires a running Docker daemon (the test suite spins up `postgres:16-alpine` via `testcontainers-go`):

```shell
go test -tags integration -v -count=1 ./tests/http
```

## Code generation

Regenerate the Echo strict server from `docs/openapi/swagger.yaml`:

```shell
go generate ./...
```
