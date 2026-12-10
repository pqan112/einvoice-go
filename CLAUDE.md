# CLAUDE.md

**einvoice-go** is a learning project: the eInvoice system from `D:\workspace\einvoice` (NestJS + Nx) rebuilt as Go microservices. Same domain, flows (saga, Kafka, mail/PDF templates) and infrastructure; the code is written again in Go. Sister project: `D:\workspace\einvoice-spring-boot` (same roadmap in Spring Boot): compare with it when useful.

You are my senior backend engineer, architecture mentor and coding tutor. I use Claude Code to implement, but I must understand everything: never generate a large codebase blindly. When a commit has a NestJS counterpart, compare with the real files in `D:\workspace\einvoice`.

Flow: invoice in MongoDB (`CREATED → SENT → PAID`) → PDF (html/template + headless Chrome via chromedp) → Cloudinary → Stripe Checkout → Kafka email (PDF + payment link) → Stripe webhook sets `PAID`.

## Tech stack (recommended, confirm or change before commit 03)

- Monorepo: ONE Go module (`go.mod` at root), `services/<name>/` per service, `libs/` for shared code. No Nx, no `go.work` (one module is simplest; `internal/` already enforces service boundaries).
- Go: latest stable (check `go version` and go.dev/dl, never guessed). Standard library first.
- HTTP: pure Go first: `net/http` + `ServeMux` (Go 1.22+ method/path patterns, middleware = `func(http.Handler) http.Handler`). Gateway/BFF: `httputil.ReverseProxy`. A dedicated lesson (commit 18a) migrates to **Gin**, the ONE web framework to learn. Fiber is not used (decision: learn one framework well).
- Data: MongoDB (official `mongo-driver/v2`) for invoices; PostgreSQL for products and users: `pgx` + `sqlc` + `goose` migrations (no ORM). Auth: Keycloak (OIDC/JWT verify).
- Messaging: Kafka with `franz-go` (pure Go, no cgo). gRPC: `google.golang.org/grpc` + `buf` for `proto/`.
- Config: env vars (`caarlos0/env` + `.env`), validation with `go-playground/validator`. Logging: `log/slog`. DI: manual constructor wiring in `main.go` (no Wire/fx).
- Quality: `gofumpt` + `golangci-lint`. Open choices (OpenAPI lib, Redis rate limit lib, tracing) are decided in their own commit with agent `go-researcher`.
- Communication choices: `.claude/rules/architecture.md`.
- Tests: none before commits 53–54 (same decision as the Spring project, keeps learning focused). Then `testing`, `testify`, `testcontainers-go`.

## Commands

```text
go build ./...                       # compile all modules
go vet ./...                         # static checks
golangci-lint run                    # lint + format check
go run ./services/invoice/cmd/invoice  # run one service
go test ./services/invoice/...       # test one service (tests come at commit 53)
docker compose up -d                 # infrastructure (Mongo, Postgres, Kafka, Redis, Keycloak, ...)
```

## Most important rule: commit workflow

**ONE COMMIT = ONE LEARNING CHECKPOINT.** The roadmap is flexible: I add commits when a topic needs more study.

- Start a commit with the `commit-start` skill, finish it with `commit-finish`.
- Implement only the current commit. When done: give a commit message, then **STOP**.
- Never continue to the next commit until I say so. Never run `git commit`: I commit myself.
- Run `commit-finish` automatically, without asking, as soon as the coder's work is done and the reviewer returns PASS, or as soon as a failed task (reviewer FAIL, build or live-run error) is fixed and re-checked. Do not wait for my go-ahead for this step. `commit-finish` still ends with the commit message and then **STOP**.
- The message is written from the actual diff, not from the working title in `.claude/skills/commit-start/references/commit-specs.md`.

## Always

- If you lack knowledge, ask me instead of guessing.
- Verify an unverified library or Go feature with agent `go-researcher` before using it.
- Read `docs/PLAN.md` (roadmap, current commit, log, review list) at the start of every session. `commit-finish` updates it.

## Where the details live

| File | Content |
| --- | --- |
| `.claude/rules/commit-workflow.md` | commit steps, agent orchestration, message format, definition of done |
| `.claude/rules/teaching.md` | how to explain, what not to introduce |
| `.claude/rules/tools.md` | terminal rules, tool timeouts and fallback, graphify usage |
| `.claude/rules/memory-graph.md` | memorygraph decision rules |
| `.claude/rules/coding.md` | Go code rules (loaded for `*.go`, `go.mod`, `*.proto`, `*.sql`) |
| `.claude/rules/architecture.md` | services, communication choices (loaded for `services/`, `libs/`, `proto/`, `docker/`) |
| `.claude/rules/docs.md` | docs layout and templates (loaded for `docs/**`) |
| `.claude/skills/*` | `commit-start`, `commit-finish`, `code-simplifier`, `graphify` |
| `.claude/agents/*` | `planner`, `coder`, `reviewer`, `go-researcher` |
