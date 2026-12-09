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
- 2026-12-09: golangci-lint and gofumpt NOT installed (planned before commit 05). Plans before 05 must not require `golangci-lint run`.

**Why:** researcher answers from release notes can disagree with the real binary.
**How to apply:** for any go-command behaviour a plan depends on, run it in the scratchpad and trust the output over [[researcher]] text. Check `golangci-lint --version` before putting it in "Done when".
