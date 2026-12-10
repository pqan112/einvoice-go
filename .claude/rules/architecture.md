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
| Client → system                             | BFF with `net/http` (Gin from commit 18a) + `httputil.ReverseProxy` | `apps/bff`                  |
| Sync internal call, simple CRUD             | small typed client per service in `libs/<svc>-api` over `net/http`  | TCP transport               |
| Sync internal call, frequent, strict schema | gRPC + `.proto` in `proto/` (buf)                                   | gRPC authorizer/user-access |
| Async event                                 | Kafka with `franz-go` (producer + consumer group)                   | Kafka emit                  |
| Multi-service transaction                   | Saga orchestration, state in Mongo                                  | `libs/saga-orchestration`   |
| Retry / concurrency limit                   | small helper in `libs/` (backoff + `errgroup`/semaphore)            | -                           |

Why not:

- **Service discovery / config server:** Docker DNS (`http://invoice:8080`) and env vars solve discovery and config here.
- **Fiber:** built on fasthttp, not compatible with `net/http` (breaks `ReverseProxy`, `httptest`, std middleware); `Ctx` is reused between requests. Not used.
- **Gin before commit 18a:** learn plain `net/http` first, then migrate to Gin in its own lesson so you see exactly what the framework adds (binding, validation, route groups, `gin.Context`).
- **ORM (GORM):** `sqlc` generates typed code from real SQL; SQL stays visible.
- **DI framework (Wire, fx):** constructors called by hand in `main.go` are enough.

## Rules

- Each service owns its database. No service reads another service's tables or collections.
- Shared contracts: HTTP DTO structs in `libs/<svc>-api`, gRPC in `proto/`, Kafka event structs in `libs/`.
- Money: integer minor units or `shopspring/decimal`, string on the wire, never `float64`.
- `context.Context` is the first parameter of every function that does I/O; pass it down, never store it in a struct.
