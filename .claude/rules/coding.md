---
paths:
  - "**/*.go"
  - "**/go.mod"
  - "**/*.proto"
  - "**/*.sql"
---

# Coding rules (Go)

- Read the `code-simplifier` skill before writing or refactoring code. Follow the existing structure and conventions; prefer simple code over new abstractions or layers.

- Standard library first (web: `net/http` + `ServeMux` until commit 18b, then Gin; keep handlers thin, logic in services, no `http` types in services, so the migration stays small). Every new dependency: say why in the commit-start plan; no dependency for a few lines.
- Accept interfaces, return structs. Define an interface in the package that **uses** it, small (1–3 methods). No interface "for later" and no interface with one implementation unless a test or a boundary needs it.
- Dependency injection by constructor (`NewService(repo Repo, log *slog.Logger) *Service`). Wire everything in `main.go`. No globals, no `init()` for wiring.
- Config: one typed struct per service loaded from env, validated at startup (fail fast). No `os.Getenv` scattered in code.
- Validate input at the edge (decode → validate struct tags → call service).
- Errors: return `error`, never panic for expected failures. Wrap with `fmt.Errorf("create invoice: %w", err)`. Domain errors are sentinel values or typed errors checked with `errors.Is/As`. One error middleware/helper maps them to the NestJS-style envelope `{message, statusCode, processId}` (`libs/filters`).
- `context.Context` first parameter, named `ctx`. Respect cancellation and timeouts on every outbound call (HTTP, DB, Kafka, gRPC).
- Logging with `log/slog` (structured key/values), logger injected. Never log secrets or full request bodies.
- Goroutines: every goroutine has an owner and a way to stop (`errgroup`, context). No fire-and-forget.
- No `interface{}`/`any` where a real type exists. Generics only when they remove real duplication.
- MVC like a NestJS module, one folder per feature: `services/<svc>/internal/app/modules/<feature>/` with `handler.go` (controller: HTTP only), `service.go` (business rules, no `http` types), `repository.go` (database only), `dto.go`, and `<feature>.go` (module: constructors + `Register`). Handler calls service, service calls repository, never skip a layer. Gin does not give this structure; we build it by hand. Package names short, lowercase, no `util`/`common` junk drawers.
- When a file imports a feature package from `modules/<feature>/` (module, and later service or repository), alias it with a role suffix so the call site shows where it comes from: `invoicemodule.Register(engine)`, `docsmodule.Spec`, `invoiceservice.New(...)`, `invoicerepo.New(...)`. Lowercase, no underscore. Not needed inside the package itself or for `libs/` packages.
- Service-to-service HTTP calls: only through the typed client in `libs/<svc>-api`. Business code never builds `http.NewRequest` by hand.
- Shared HTTP client config (timeouts, transport, headers, logging round-tripper) lives once in `libs/httpclient`. Never use `http.DefaultClient` (no timeout).
- External providers (Stripe, Cloudinary): official SDK, no hand-written HTTP.
- Shared code goes in `libs/` only when two or more services use it.
- Readability over brevity: one step per line. Name each intermediate value instead of nesting calls or composite literals in one expression (e.g. wrap a transport in a named variable per layer, then build the client). Split a line that needs more than one read to understand, even if it fits the line limit.
- Format with `gofumpt`; lint with `golangci-lint`. Exported names have a doc comment only when the name is not enough.

## Layout

```text
go.mod          one module for the whole repo
libs/           shared code (config, middlewares, dto, logx, problem, httpclient, ...)
proto/          .proto contracts for gRPC (buf)
services/       bff, invoice, product, user-access, authorizer, pdf-generator, media, mail
                each: cmd/<name>/main.go (wiring only) + internal/<feature>/
docker/         compose files and infra config
docs/           PLAN.md, lessons/, go/, setup/
```

## Testing focus

No tests before commits 53–54. Then test what has learning value: table-driven service tests, handlers with `httptest`, repositories with `testcontainers-go`, saga steps and compensation, Kafka consumers, gRPC contracts.
