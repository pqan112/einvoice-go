---
name: go-toolchain-facts
description: Verified Go toolchain and tool behaviour on this machine (go mod init, go get -tool air, missing linters)
metadata:
  type: project
---

- 2026-12-09: local go1.27.4, latest stable go1.27.5 (go.dev/dl/?mode=json).
- `go mod init` with go1.27.4 writes `go 1.27.4` and no `toolchain` line (run in scratchpad). go-researcher said `go 1.26.0` from 1.26 notes: wrong.
- air v1.67.5 (2026-12-06): `go get -tool github.com/air-verse/air@v1.67.5` works, adds `tool` line + 10 indirect requires; `go tool air -v` ok.
- air on Windows always kills the child with `TASKKILL /F /T`; `send_interrupt` ignored, so graceful shutdown never runs under air. `bin` key deprecated: use `entrypoint`.
- 2026-12-10: golangci-lint 2.15.0 installed (in PATH via bash). It embeds gofumpt + goimports as v2 `formatters`: no separate gofumpt binary needed. `golangci-lint fmt` with NO config enables no formatter = silent no-op (tested).
- 2026-12-10: go1.27.4 has std package `uuid` (import path `"uuid"`, not `crypto/uuid`): `uuid.NewV7().String()` runs. No google/uuid needed.
- 2026-12-13 Gin (researcher, source-read): newest seen v1.12.0 (go 1.26 min). gin.Recovery swallows http.ErrAbortHandler; GIN_MODE read in gin init() (before godotenv); GET :id + *path in same method tree panics at registration; NoRoute runs Use middleware; c.Value ignores request ctx unless ContextWithFallback.
- Test lint config without writing the repo: `golangci-lint run -c <scratchpad>/golangci.yml` from repo root (path warning harmless).

**Why:** researcher answers from release notes can disagree with the real binary.
**How to apply:** for any go-command behaviour a plan depends on, run it in the scratchpad and trust the output over [[researcher]] text. Check `golangci-lint --version` before putting it in "Done when".
