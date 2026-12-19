---
paths:
  - "**/*.go"
  - "**/go.mod"
  - "**/*.proto"
  - "**/*.sql"
---

# Coding rules (Go)

Applies when reading or editing Go, proto or SQL files.

- Read the `code-simplifier` skill before writing or refactoring; run its checklist on your own diff before you report done (also on the light path). Follow the neighbors' structure; no new abstraction or layer without a need.
- No unit tests and no test dependencies before commit 53.
- Standard library first; the web layer is Gin. A new dependency needs a reason in the commit-start plan; none for a few lines.
- Accept interfaces, return structs. Define a small interface (1–3 methods) in the package that uses it; none "for later" or with one implementation unless a boundary needs it.
- Dependency injection by constructor, wired by hand (no DI framework; `samber/do/v2` tried in commit 20c and dropped). Every type has a plain constructor taking its dependencies as parameters. Wire in one place per service (`main.go` or `internal/app`). No globals (except the slog default logger), no `init()` for wiring.
- Config: one typed struct per service from env, validated at startup (fail fast). No scattered `os.Getenv`.
- Validate input at the edge (decode, validate struct tags, call service). IDs: a Mongo document id is an ObjectID (24 hex chars, validate at the edge with `binding:"mongodb"`, convert in the repo with `bson.ObjectIDFromHex`); a Postgres id is a uuid (`binding:"uuid"`). A bad id is a 400, never reaches the database. Strings get a max length.
- Readable first: explicit code, one step per line, named variables, no clever one-liners. Comment every spot that relies on Go magic (embedding, implicit interface, receiver, closure, goroutine); when a comment is not enough, add the term to the docs `Thuật ngữ`.
- Errors: return `error`, never panic for expected failures; wrap with `fmt.Errorf("create invoice: %w", err)`; sentinel or typed errors checked with `errors.Is/As`. `libs/filters` maps them to the envelope `{message, statusCode, processId}`. Never call `logger.Error` for an error you return: the one error path (`filters.WriteError`, later the error middleware) logs it once. `logger.Error` is for `main.go`, the proxy error handler, Recover and outbound HTTP logging only.
- `ctx context.Context` is the first parameter; respect cancellation and timeouts on every outbound call.
- `log/slog` with key/values. `main.go` calls `slog.SetDefault(logger)` once; every other file logs with `slog.Info/Error/...` directly, no logger parameter. Never log secrets or full request bodies.
- Every goroutine has an owner and a way to stop (`errgroup`, context). No fire-and-forget.
- No hardcode, no magic field, no magic number. A string or number used more than once, or whose meaning is not obvious, becomes a named `const` (or a typed enum) in one place: `gin.Context` keys (`c.Set`/`c.Get`), header names, query/path key names used in code, defaults and limits (`DefaultPageLimit`, `MaxPageLimit`), timeouts, status values, error rules. Use `http.Method*` and `http.Status*` from the standard library, never `"GET"` or `400`. An enum is a typed string/int with constants and a `Valid()` check (or a registered validator), not loose string literals. Struct tags (`json`, `form`, `uri`, `url`, `binding`) must be literals in Go: keep each tag in one struct that is the single contract, and do not repeat the same name as a string in code.
- No `any` where a real type exists. Generics only to remove real duplication.
- One folder per feature, like a NestJS module: `services/<svc>/internal/modules/<feature>/` (next to `internal/app/app.go`, which only wires them) with `controller.go` (HTTP only, thin), `service.go` (business rules, no `http` or `gin` types), `repo.go` (database only), `dto.go`, `<feature>.go` (constructors + `Register`). Controller calls service, service calls repo, never skip a layer. Short lowercase package names, no `util`/`common`.
- Import a feature package with a role-suffix alias: `invoicemodule.Register(engine)`, `docsmodule.Register`, `invoiceservice.New(...)`, `invoicerepo.New(...)`. Not needed inside the package or for `libs/`.
- Service-to-service HTTP only through the typed client in `libs/<svc>api`; never a hand-built `http.NewRequest`. Client config (timeouts, transport, logging) lives once in `libs/httpclient`; never `http.DefaultClient`.
- External providers (Stripe, Cloudinary): official SDK, no hand-written HTTP.
- Shared code goes in `libs/` only when two or more services use it.
- Format with `gofumpt`, lint with `golangci-lint` (`make check`). A doc comment only when the name is not enough.
