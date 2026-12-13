---
paths:
  - "services/**"
  - "libs/**"
  - "proto/**"
  - "docker/**"
---

# Architecture

```text
Client ──HTTP──► bff (net/http, later Gin; httputil.ReverseProxy, auth, rate limit)
                  │ typed HTTP client (net/http)      │ gRPC
                  ▼                                   ▼
        invoice / product / user-access        authorizer, user-access
           │                    │
           │ Mongo              │ Postgres
           │
           ├─ saga: pdf-generator → media (Cloudinary) → Stripe Checkout
           └─ Kafka invoice-sent ──► mail (html/template, PDF + payment link)
Stripe webhook ──► bff ──► invoice: status PAID
```

## Communication choices

| Need                                        | Choice                                                              | NestJS version              |
| ------------------------------------------- | ------------------------------------------------------------------- | --------------------------- |
| Client → system                             | BFF with `net/http` (Gin from commit 18b) + `httputil.ReverseProxy` | `apps/bff`                  |
| Sync internal call, simple CRUD             | small typed client per service in `libs/<svc>-api` over `net/http`  | TCP transport               |
| Sync internal call, frequent, strict schema | gRPC + `.proto` in `proto/` (buf)                                   | gRPC authorizer/user-access |
| Async event                                 | Kafka with `franz-go` (producer + consumer group)                   | Kafka emit                  |
| Multi-service transaction                   | Saga orchestration, state in Mongo                                  | `libs/saga-orchestration`   |
| Retry / concurrency limit                   | small helper in `libs/` (backoff + `errgroup`/semaphore)            | -                           |

Why not:

- **Service discovery / config server:** Docker DNS (`http://invoice:8080`) and env vars solve discovery and config here.
- **Fiber:** built on fasthttp, not compatible with `net/http` (breaks `ReverseProxy`, `httptest`, std middleware); `Ctx` is reused between requests. Not used.
- **Gin before commit 18b:** learn plain `net/http` first, then migrate to Gin in its own lesson so you see exactly what the framework adds (binding, validation, route groups, `gin.Context`).
- **ORM (GORM):** `sqlc` generates typed code from real SQL; SQL stays visible.
- **DI framework (Wire, fx):** constructors called by hand in `main.go` are enough.

## Docker Compose layout

- Shared infrastructure (Mongo, Postgres, Kafka, Redis, Keycloak, ...) lives in `docker-compose.provider.yml`.
- Each service (bff, invoice, ...) has its own compose file next to its Dockerfile.
- Makefile targets and `docs/setup/` pass the files with `-f` (no single catch-all `docker-compose.yml`).

## Database layout

- Each service owns its database and its schema code. Nothing outside the service touches it.
- **MongoDB** (invoice): no migration tool. The feature repository owns the collection name, the document struct (`bson` tags) and an idempotent `EnsureIndexes(ctx)` run once at startup; an index conflict fails startup. Timestamps `createdAt`/`updatedAt` are set by the repository. No `$jsonSchema` validators: validate at the HTTP edge. Data migrations (backfill, rename) only when needed, in a hand-rolled `migrations` collection.
- **PostgreSQL** (product, user-access): goose SQL files in `services/<svc>/db/migrations/`, sqlc queries in `services/<svc>/db/queries/`, `services/<svc>/sqlc.yaml`, generated code in `services/<svc>/internal/db/` (never edited). Reference data as a migration; no demo seed.
- Connection setup is shared in `libs/` (`libs/mongodb`, later `libs/postgres`); the client is created in `main.go` and passed down by constructor.

## Rules

- Each service owns its database. No service reads another service's tables or collections.
- Shared contracts: HTTP DTO structs in `libs/<svc>-api`, gRPC in `proto/`, Kafka event structs in `libs/`.
- Money: integer minor units or `shopspring/decimal`, string on the wire, never `float64`.
- `context.Context` is the first parameter of every function that does I/O; pass it down, never store it in a struct.
