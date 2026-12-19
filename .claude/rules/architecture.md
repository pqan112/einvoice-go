---
paths:
  - "services/**"
  - "libs/**"
  - "proto/**"
  - "docker/**"
---

# Architecture

Applies in `services/`, `libs/`, `proto/`, `docker/`, and when planning or teaching a commit.

```text
Client ──HTTP──► bff (Gin; httputil.ReverseProxy, auth, rate limit)
                  │ typed HTTP client (net/http)      │ gRPC
                  ▼                                   ▼
        invoice / product / user               authorizer, user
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
| Client → system                             | BFF with Gin + `httputil.ReverseProxy`                              | `apps/bff`                  |
| Sync internal call, simple CRUD             | small typed client per service in `libs/<svc>api` over `net/http`  | TCP transport               |
| Sync internal call, frequent, strict schema | gRPC + `.proto` in `proto/` (buf)                                   | gRPC authorizer/user-access |
| Async event                                 | Kafka with `franz-go` (producer + consumer group)                   | Kafka emit                  |
| Multi-service transaction                   | Saga orchestration, state in Mongo                                  | `libs/saga-orchestration`   |
| Retry / concurrency limit                   | small helper in `libs/` (backoff + `errgroup`/semaphore)            | -                           |

Why not:

- **Service discovery / config server:** Docker DNS (`http://invoice:8080`) and env vars solve discovery and config here.
- **Fiber:** built on fasthttp, not compatible with `net/http` (breaks `ReverseProxy`, `httptest`, std middleware); `Ctx` is reused between requests. Not used.
- **ORM (GORM):** `sqlc` generates typed code from real SQL; SQL stays visible.
- **DI framework (Wire, fx, `samber/do/v2`):** Wire needs code generation, fx is heavy with lifecycle magic. `samber/do/v2` was tried in commit 20c and dropped: it does not auto-wire (one closure with `Invoke` + error check per dependency), so it added ~170 lines against ~10 for hand wiring. Revisit only when a service has many dependencies.

## Docker Compose layout

- Shared infrastructure (Mongo, Postgres, Kafka, Redis, Keycloak, ...) lives in `docker-compose.provider.yml`.
- Each service (bff, invoice, ...) has its own compose file next to its Dockerfile.
- Makefile targets and `docs/setup/` pass them with `-f`; there is no catch-all `docker-compose.yml`.

## Database layout

- Each service owns its database and schema code; nothing outside it touches them.
- **MongoDB** (invoice): no migration tool. The feature repository owns the collection name, the document struct (`bson` tags) and an idempotent `EnsureIndexes(ctx)` run once at startup; an index conflict fails startup. Timestamps `createdAt`/`updatedAt` are set by the repository. No `$jsonSchema` validators: validate at the HTTP edge. Data migrations (backfill, rename) only when needed, in a hand-rolled `migrations` collection.
- **PostgreSQL** (product, user): one database per service in the same Postgres container (goose keeps one `goose_db_version` table per database, so a shared database would skip the second service's `00001`). Databases beyond the default are created by `docker/postgres/init/01-databases.sql` (`make db-init` for an existing volume); `user` is a reserved SQL word, quote it in SQL. goose SQL files in `services/<svc>/db/migrations/`, sqlc queries in `services/<svc>/db/queries/`, `services/<svc>/sqlc.yaml`, generated code in `services/<svc>/internal/db/` (never edited). Reference data as a migration; no demo seed.
- SQL safety: every value goes through a sqlc/pgx parameter (`$n`); never build SQL with `fmt.Sprintf` or `+`. Identifiers (sort column) come only from a whitelist (`CASE` in the query) or `format('%I')` in init SQL. New Postgres services connect with their own least-privilege role (NOSUPERUSER, owner of its database only), not `postgres`; `product` still uses `postgres` until commit 25a (tracked in `docs/PLAN.md`). Postgres port is published on `127.0.0.1` only.
- Connection setup is shared in `libs/` (`libs/mongodb`, later `libs/postgres`); the client is created at startup and passed by constructor from `main.go`, which also closes it on shutdown.

## Rules

- No service reads another service's tables or collections.
- Shared contracts: HTTP DTO structs in `libs/<svc>api`, gRPC in `proto/`, Kafka event structs in `libs/`.
- Money: integer minor units or `shopspring/decimal`, string on the wire, never `float64`.
- `context.Context` is the first parameter of every function that does I/O; pass it down, never store it in a struct.
