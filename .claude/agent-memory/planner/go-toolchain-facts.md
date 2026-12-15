---
name: go-toolchain-facts
description: Verified Go toolchain and tool behaviour on this machine (go mod init, go get -tool air, missing linters)
metadata:
  type: project
---

- 2026-12-09: local go1.27.4, latest stable go1.27.5 (go.dev/dl/?mode=json).
- `go mod init` with go1.27.4 writes `go 1.27.4` and no `toolchain` line (run in scratchpad).
- air v1.67.5 (2026-12-06): `go get -tool github.com/air-verse/air@v1.67.5` works, adds `tool` line + 10 indirect requires; `go tool air -v` ok.
- air on Windows always kills the child with `TASKKILL /F /T`; `send_interrupt` ignored, so graceful shutdown never runs under air. `bin` key deprecated: use `entrypoint`.
- 2026-12-10: golangci-lint 2.15.0 installed (in PATH via bash). It embeds gofumpt + goimports as v2 `formatters`: no separate gofumpt binary needed. `golangci-lint fmt` with NO config enables no formatter = silent no-op (tested).
- 2026-12-10: go1.27.4 has std package `uuid` (import path `"uuid"`, not `crypto/uuid`): `uuid.NewV7().String()` runs. No google/uuid needed.
- 2026-12-13 Gin (researcher, source-read): newest seen v1.12.0 (go 1.26 min). gin.Recovery swallows http.ErrAbortHandler; GIN_MODE read in gin init() (before godotenv); GET :id + *path in same method tree panics at registration; NoRoute runs Use middleware; c.Value ignores request ctx unless ContextWithFallback.
- 2026-12-13 Mongo (verified in scratch vs running container): mongo-driver/v2 v2.11.0 (go 1.25.0); `mongo.Connect(opts)` no ctx, lazy, Ping proves reachability; CreateOne same spec twice = no-op, same keys other options = IndexKeySpecsConflict. golang-migrate v4.20.1 mongodb still driver v1. NestJS stack keeps container `mongodb` (mongo 9.0.4) on 27017: user chose 2026-12-13 to reuse 27017 (stop NestJS `mongodb` first), no container_name in Go compose.
- 2026-12-13 samber/do/v2 v2.1.0 (scratch-tested): go.mod go 1.18, only dep go-type-to-string v1.8.0; Provide lazy, ProvideValue eager; ShutdownWithContext returns *ShutdownReport (not error), dependents shut down first, never-invoked lazy services not built/shut down; no Shutdown on *mongo.Client (Disconnect(ctx)) so wrap it; ShutdownOnSignals calls signal.Notify (skip when NotifyContext used). Researcher output was haiku-level: re-test claims in scratch.
- 2026-12-14 (researcher, source-read, commit 20g): `c.Error(nil)` panics; errcheck flags bare `c.Error(err)` (types.Implements error) so write `_ = c.Error(err)`. validator v10.30.6 has no built-in `notblank`: register `non-standard/validators.NotBlank` via `binding.Validator.Engine().(*validator.Validate)` before first bind. `uuid` tag = any version. Gin core has no body limit; `ShouldBindJSON` returns `*http.MaxBytesError` unwrapped; ReverseProxy turns it into ErrorHandler (502).
- 2026-12-14 (researcher, commit 20m): validator tag for ObjectID is `mongodb` (regex `^[a-f\d]{24}$`, lowercase only; no `objectid` tag). `gtefield=X` FAILS when X is a nil pointer (breaks "only To" filters). Gin `form` default also fills an empty value (`?page=`). go-querystring v1.2.0: embedded struct flattened, `layout` tag for time, omitempty uses IsZero for time.Time; non-nil *time.Time to zero time likely NOT omitted (use time.Time).
- 2026-12-14 (commit 20n): resty stable = github.com/go-resty/resty/v2 v2.17.2; v3 (resty.dev/v3) only rc.4; no generics (SetResult interface{}); rejected for std split. Spec rows can name the wrong package: doJSON lives in libs/invoiceapi, not libs/httpclient. Verify locations before planning.
- 2026-12-14 (commit 21): pgx v5.13.0, goose v3.30.2 (CLI go.mod pulls ClickHouse/mssql/ydb/sqlite: use library), sqlc v1.31.1 builds on Windows with CGO_ENABLED=0 (wasm, ~377 s first build; `go run`/`go install` > 200 s timeout), generate parses goose files and ignores Down. Postgres 18 image volume = /var/lib/postgresql.
- 2026-12-15 (commit 22, scratch): `make sqlc` cached run ~10 s. sqlc accepts dynamic sort via `CASE WHEN sqlc.arg('sort_field')::text='x' AND sqlc.arg('sort_desc')::bool THEN x END DESC` pairs; `LIMIT sqlc.arg('row_limit')::bigint` gives int64; a param named `q` becomes `q_` (receiver clash); `emit_pointers_for_null_types: true` turns pgtype.Text into *string. sqlc `schema:` with an absolute Windows path in a scratch yaml fails: copy migrations next to it.
- Test lint config without writing the repo: `golangci-lint run -c <scratchpad>/golangci.yml` from repo root (path warning harmless).

**Why:** researcher answers from release notes can disagree with the real binary.
**How to apply:** for any go-command behaviour a plan depends on, run it in the scratchpad and trust the output over [[researcher]] text. Check `golangci-lint --version` before putting it in "Done when".
