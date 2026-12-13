# Commit specs (flexible: extra commits are inserted as `NNa` when a topic needs more study)

**This file is the roadmap (source of truth).** Columns: working title · matching NestJS commit in `D:\workspace\einvoice` · topic doc in `docs/go/` · scope · status (`todo`, `done`, `dropped`) · docs written. After each commit, `commit-finish` updates Status and Docs here first, then syncs `docs/PLAN.md` (state and log).

- Rows can be split, merged, added or reordered when a better learning order appears. Explain why, update this file.
- Dropped from the NestJS list: "update commitlint and lint-staged", "migrate to oxlint", "fix authorizer tcp".

| # | Working title | NestJS commit | Topic | Scope | Status | Docs |
| - | ------------- | ------------- | ----- | ----- | ------ | ---- |
| 01 | `chore/setup: setup graphify, CLAUDE.md, rules, skills, agents, memorygraph` | f91380f (tooling part) | setup | Tooling and docs only (this setup). Go + golangci-lint install notes in docs/setup | done | `docs/lessons/commit-01-setup-tooling.md` |
| 02 | `docs/go: add Go modules and toolchain basics lesson` | - | 02 | Theory + exercises: go.mod, packages, internal/, go build/run/vet, go tool, workspace vs single module. No service code | done | `docs/lessons/commit-02-go-modules-basics.md`, `docs/go/02-go-modules-and-layout.md` |
| 03 | `chore/init: init Go module with one bootable service` | f91380f init project with nx | 02 | go.mod, services/invoice/cmd/invoice/main.go with net/http + ServeMux, graceful shutdown, hot reload (air), verify versions on go.dev | done | `docs/lessons/commit-03-init-go-module.md`, `docs/go/02-go-modules-and-layout.md`, `docs/go/04-web-layer.md` |
| 04 | `chore/setup: add shared libs layout` | da10011 generate common libraries | 02 | libs/ with ONE lib: `libs/health` (3 probes moved from invoice; bff at 08 is the 2nd user; approved exception to the 2+ services rule) | done | `docs/lessons/commit-04-shared-libs-health.md`, `docs/go/02-go-modules-and-layout.md`, `docs/go/04-web-layer.md` |
| 05 | `chore/setup: setup git hooks, gofumpt and golangci-lint` | b694648 add lint-staged and husky | 02 | .golangci.yml, pre-commit hook (fmt + vet + graphify + memorygraph export, never block) | done | `docs/lessons/commit-05-git-hooks-lint.md`, `docs/go/02-go-modules-and-layout.md` |
| 06 | `docs/setup: verify and document commit-msg hook` | a149e73 setup commitlint | 02 | commit-msg hook with the einvoice headerPattern (already added in commit 01: verify and document) | done | `docs/lessons/commit-06-commit-msg-hook.md`, `docs/go/02-go-modules-and-layout.md` |
| 07 | `chore/setup: setup typed configuration from env and .env` | 78a59f8 setup global configuration | 03 | caarlos0/env struct + validator, per-service .env + .env.example, fail fast. docker-compose: each container is added in its feature commit | done | `docs/lessons/commit-07-typed-config.md`, `docs/go/03-configuration.md`, `docs/go/02-go-modules-and-layout.md` |
| 08 | `chore/setup: add bff service and shared base config` | d7e7816 base configurations across services | 02, 03 | only bff added; shared config lib; /api prefix; ports 808x; httputil.ReverseProxy routing | done | `docs/lessons/commit-08-bff-shared-config.md`, `docs/go/03-configuration.md`, `docs/go/04-web-layer.md`, `docs/go/02-go-modules-and-layout.md` |
| 09 | `chore/setup: setup OpenAPI docs` | ae9b3e5 setup swagger | 04 | OpenAPI per service (lib chosen with go-researcher: swaggo vs huma) | done | `docs/lessons/commit-09-openapi-docs.md`, `docs/go/04-web-layer.md` |
| 10 | `chore/setup: route invoice API docs through bff` | f57f2d4 setup swagger docs | 04 | bff Swagger UI lists all services | done | `docs/lessons/commit-10-bff-docs-aggregate.md`, `docs/go/04-web-layer.md` |
| 11 | `chore/setup: setup HTTP middleware` | 803368e setup middleware | 04 | `func(http.Handler) http.Handler` middleware: processId in context, request log with slog | done | `docs/lessons/commit-11-http-middleware.md`, `docs/go/04-web-layer.md` |
| 12 | `chore/setup: setup common response envelope` | 8ea24ab setup common response dto | 04 | Response[T] generic envelope + helper writer | done | `docs/lessons/commit-12-response-envelope.md`, `docs/go/04-web-layer.md` |
| 12a | `chore/structure: group middlewares, dto and app modules` | - | 04 | roles like NestJS: `libs/{middlewares,dto,config}`, per service `internal/{config,app/app.go,app/modules/<x>}`; `app.New` assembles health, docs, modules, middleware; `main.go` only runs the server | done | `docs/lessons/commit-12a-folder-structure.md`, `docs/go/04-web-layer.md` |
| 13 | `chore/setup: setup error handler and handler logging` | 78e85b1 setup interceptor and filter | 04 | domain errors → problem+json (RFC 9457), recover middleware, handler timing log | done | `docs/lessons/commit-13-error-handler.md`, `docs/go/04-web-layer.md` |
| 14 | `feat/http-client: call invoice service from bff with typed client` | ef3130c configure tcp bff-api | 05 | libs/invoiceapi typed client over net/http | done | `docs/lessons/commit-14-typed-client.md`, `docs/go/05-http-client.md` |
| 15 | `feat/config: shared HTTP client config` | 9b8e9ce common tcp provider | 05 | libs/httpclient: base URLs, timeouts, transport | done | `docs/lessons/commit-15-httpclient.md`, `docs/go/05-http-client.md` |
| 16 | `chore/setup: log internal HTTP calls` | a329eb4 setup tcp logging | 05 | logging http.RoundTripper | done | `docs/lessons/commit-16-log-http-calls.md`, `docs/go/05-http-client.md` |
| 17 | `feat/http-client: standardize internal request and response` | a3f1de3 standardize TCP request and response | 05 | processId header propagation via context for the typed client (the bff reverse proxy already forwards it since 11), shared envelope | done | `docs/lessons/commit-17-process-id-propagation.md`, `docs/go/05-http-client.md` |
| 18 | `feat/context: read request data via typed context helpers` | 20ab6f7 get TCP data with decorator | 04 | context keys + helper funcs (Go has no decorators) | done | `docs/lessons/commit-18-context-helpers.md`, `docs/go/04-web-layer.md` |
| 18a | `docs/setup: add Gin from-scratch guide` | - (not in einvoice) | 04 | docs only: build a Gin project from scratch, libs, VS Code extension, why Gin is not MVC (no controller/service/repo, no DI; we layer by hand) | done | `docs/lessons/commit-18a-gin-from-scratch-guide.md`, `docs/setup/gin-from-scratch.md` |
| 18b | `feat/gin: add Gin engine around existing ServeMux` | - | 04 | `go get gin` (verify version with go-researcher); `app.New` returns `*gin.Engine`, `NoRoute` -> `gin.WrapH(mux)`; old middleware still wraps outside | done | `docs/lessons/commit-18b-gin-engine.md`, `docs/go/04-web-layer.md` |
| 18c | `refactor/gin: move health and docs routes to Gin` | - | 04 | `libs/health`, `libs/openapi` take `gin.IRoutes`; `c.JSON`, `c.Data` | done | `docs/lessons/commit-18c-gin-health-docs.md`, `docs/go/04-web-layer.md` |
| 18d | `refactor/gin: move invoice routes to Gin` | - | 04 | invoice `Register`, bff `GET /api/invoices/:id` in `/api` group, proxy via `NoRoute`; mux removed; wildcard next to `:id` panics | done | `docs/lessons/commit-18d-gin-invoice-routes.md`, `docs/go/04-web-layer.md` |
| 18e | `refactor/gin: ProcessID as Gin middleware` | - | 04 | `gin.HandlerFunc`, `r.Use`, ID stays in request context (not `c.Set`) | done | `docs/lessons/commit-18e-gin-processid.md`, `docs/go/04-web-layer.md` |
| 18f | `refactor/gin: RequestLog and Recover as Gin middleware` | - | 04 | merged 18f+18g by user decision. `c.Writer.Status()/Size()`, delete `statusRecorder`; own Recover (not `gin.Recovery`: it swallows `http.ErrAbortHandler`) inside RequestLog; `WriteError`/`WriteJSON` take `*gin.Context`; delete `ProcessIDFor` bridge; Gin mode from `LOG_LEVEL`; before/after line counts | done | `docs/lessons/commit-18f-gin-requestlog-recover.md`, `docs/go/04-web-layer.md` |
| 19 | `feat/mongodb: setup MongoDB driver` | dee9029 setup mongodb | 06 | mongo-driver v2 client, repository, timestamps | done | `docs/lessons/commit-19-mongodb-driver.md`, `docs/go/06-mongodb.md` |
| 20 | `feat/invoice: create invoice API` | f31460c Create invoice API | 06 | invoice CRUD, status CREATED. Layered like a NestJS module from the start in `modules/invoice/`: `controller.go` (HTTP only), `service.go` (business rules, no `http` types), `repo.go` (Mongo only), `dto.go`, `invoice.go` (module: constructors + `Register`); interfaces defined by the consumer; wiring by constructor, no DI framework | done | `docs/lessons/commit-20-create-invoice-api.md`, `docs/go/06-mongodb.md` |
| 20a | - | - | 06 | merged into 20: layered module from the start | dropped |  |
| 20b | `feat/invoice: list invoices with pagination, filter, search and sort` | - | 06 | shared design once in `libs/` (e.g. `libs/listquery`): `page`+`limit` (max cap), response `items` + `meta {page,limit,total,totalPages}`; `sortBy` whitelist + `sortOrder`; filters per resource (invoice: `status`, `createdAt` range); `q` search (escape regex or text index); Mongo `Find`+`Skip/Limit/Sort`+`CountDocuments` + indexes via `EnsureIndexes`. Product (22) and user (26) reuse it | todo |  |
| 20c | `refactor/di: wire dependencies with samber/do` | - | 01 | replace manual constructor wiring in `invoice.New` and `main.go` with `github.com/samber/do/v2` (verify API with go-researcher first); update architecture.md and coding.md DI rules; `newX(deps...)` constructors stay | todo |  |
| 20d | `fix/tooling: fix PowerShell parse error in kill-ports script` | - | 02 | `scripts/kill-ports.ps1` fails to parse (lines 9 and 13: `$var:` needs `${var}`), so `make kill` does not work (pitfall of commit 14, still open) | todo |  |
| 20e | `fix/consistency: keep zero-value data in Response and watch .env in air` | - | 04 | optional. `libs/dto` `Data T `json:"data,omitempty"`` drops zero values (0, false, "") of basic types (pitfall of commit 12); `.air.toml` `include_ext` does not watch `.env` (pitfall of commit 07). Could be folded into 23 instead | todo |  |
| 21 | `feat/sql: setup PostgreSQL with pgx, sqlc and goose` | 8949d7c setup typeorm with postgresql | 07 | pgxpool, goose migrations, sqlc generate | todo |  |
| 22 | `feat/product-api: create product API` | b54c701 create product api | 07 | product CRUD | todo |  |
| 23 | `refactor/consistency: improve code consistency` | 9f1d92c improve code consistency | - | refactor pass | todo |  |
| 24 | `feat/exception: map downstream errors to problem+json` | 5f45ccb catch tcp exception | 05 | client maps non-2xx to domain errors | todo |  |
| 25 | `feat/role: add user role` | 97b3c38 add user role | 07 | role tables + API | todo |  |
| 26 | `feat/user: create user management API` | d7b06d7 Create user management API | 07 | user-access user API | todo |  |
| 27 | `feat/authorizer: setup authorizer with Keycloak` | 9ae5bfb setup authorizer app with keycloak | 08 | authorizer service + Keycloak admin client | todo |  |
| 28 | `feat/bff: setup bff for mobile` | a620fb5 setup bff for mobile | 04 | second route set / mobile BFF | todo |  |
| 29 | `chore/claude: optimize claude refactor skill` | bfbe396 optimize claude refactoring | - | add refactor skill (ported from einvoice) | todo |  |
| 30 | `feat/login: login with username and password` | ff904bb login with username/password | 08 | token endpoint via Keycloak | todo |  |
| 31 | `feat/verify: setup auth middleware and token verify` | 00acb85 setup guard and add user verify | 08 | OIDC JWT verify middleware (go-oidc) | todo |  |
| 32 | `feat/user-data: get user data via context` | 41d1f75 UserData decorator | 08 | current-user context helper | todo |  |
| 33 | `feat/permission: add permission check` | 42a1ac7 add permission guard | 08 | permission middleware | todo |  |
| 34 | `chore/git: update gitattributes and git config` | ecd1737 update .gitattributes | - | linguist, eol rules | todo |  |
| 35 | `feat/redis: setup Redis` | 8101140 setup redis | 09 | go-redis v9 | todo |  |
| 36 | `refactor/code: refactor code` | e1e4452 Refactor code | - | cleanup | todo |  |
| 37 | `feat/cache: cache user data with Redis` | 3970cdb cache user data with redis | 09 | cache-aside helper, TTL | todo |  |
| 38 | `feat/rate-limit: rate limiting with Redis` | 2b012f9 rate limiting with throttler | 09 | limiter at bff (lib chosen with go-researcher) | todo |  |
| 39 | `feat/rate-limit-group: setup rate limit groups` | 41e42a3 setup throttler group | 09 | per-route limit groups | todo |  |
| 40 | `feat/grpc-server: setup gRPC server` | 18a5764 setup gRPC server | 10 | proto/ + buf + server | todo |  |
| 41 | `feat/grpc-client: setup gRPC client` | 244ba14 setup gRPC client | 10 | client conn + stubs | todo |  |
| 42 | `feat/authorize-grpc: call authorizer via gRPC` | 5e5fb3a Calling authorize service with grpc | 10 | bff → authorizer | todo |  |
| 43 | `feat/user-access: call user-access via gRPC` | f0a6aaa call user-access via grpc | 10 | authorizer → user-access | todo |  |
| 44 | `refactor/code: refactor code` | 3e8148d refactor code | - | cleanup | todo |  |
| 45 | `feat/render-html: render invoice HTML with html/template` | ff9053d render html with EJS | 11 | html/template | todo |  |
| 46 | `feat/pdf-generator: generate PDF with chromedp` | 1705ebc Generate PDF with puppeteer | 11 | HTML → PDF via headless Chrome, Base64 | todo |  |
| 47 | `feat/cloudinary: upload invoice PDF to Cloudinary` | d66c59a cloudinary | 11 | media service, fileUrl in Mongo | todo |  |
| 48 | `feat/payment: create Stripe Checkout Session` | 547cdd9 setup payment with stripe | 11 | stripe-go | todo |  |
| 49 | `feat/update-payment-status: update status with Stripe webhook` | f8f88ef Update payment status with Stripe webhook | 11 | signature verify, PAID | todo |  |
| 50 | `feat/kafka: emit invoice-sent event to mail service` | 6656abf emit message to mail service | 12 | franz-go producer | todo |  |
| 51 | `feat/mail: send mail with html/template` | c066dcc send mail with mail template | 12 | consumer group + go-mail | todo |  |
| 52 | `feat/saga: apply saga orchestration for send invoice` | 49f8589 Apply Saga Orchestration flow | 13 | steps + compensation, state in Mongo, recovery | todo |  |
| 53 | `test/unit: add unit tests` | 63b6410 add unit tests | 14 | testing, testify, table-driven | todo |  |
| 54 | `test/integration-test: add integration tests with testcontainers-go` | 0976941 apply integration test | 14 | testcontainers-go | todo |  |
| 55 | `feat/health-check: add health endpoints` | adb3f2d add health check for bff | 15 | liveness/readiness | todo |  |
| 56 | `feat/logger: structured logging with PLG stack` | 2637631 log with pino and PLG stack | 15 | slog JSON → Loki | todo |  |
| 57 | `chore/optimize: optimize build` | 5709028 optimize build | 02 | build cache, measured | todo |  |
| 58 | `feat/metrics: create metrics dashboard with Prometheus` | 1128a68 metrics dashboard with Prometheus | 15 | prometheus client + Grafana | todo |  |
| 59 | `feat/tracing: distributed tracing` | 79f965d distributed tracing | 15 | OpenTelemetry Go → Tempo | todo |  |
| 60 | `feat/containerization: add Dockerfile` | 236dd65 add Dockerfile | 16 | multi-stage, static binary, distroless | todo |  |
| 61 | `feat/deps: separate deps stage` | af3a89e separate deps stage | 16 | go mod download layer cache | todo |  |
| 62 | `feat/docker: deploy docker and run container` | bde62c3 deploy docker and run container | 16 | compose runs all services | todo |  |
