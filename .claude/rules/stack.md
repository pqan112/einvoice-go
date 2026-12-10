# Tech stack

Decisions for web, messaging, gRPC and DI are in `architecture.md` and `coding.md`. Also:

- One Go module (`go.mod` at root), `services/<name>/`, `libs/`. No Nx, no `go.work`.
- Go: latest stable; check `go version` and go.dev/dl, never guess.
- Data: MongoDB (`mongo-driver/v2`) for invoices; PostgreSQL for products and users with `pgx` + `sqlc` + `goose` (no ORM). Auth: Keycloak (OIDC/JWT).
- Config: `caarlos0/env` + `.env`, `go-playground/validator`. Logging: `log/slog`.
- Quality: `gofumpt` + `golangci-lint`.
- Still open (decided in their own commit with `go-researcher`): Redis rate-limit lib, tracing. OpenAPI is decided: hand-written spec (commit 09).
- Tests: none before commits 53–54, then `testing`, `testify`, `testcontainers-go`.
