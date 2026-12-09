---
name: go-toolchain-facts
description: Verified Go toolchain behaviour on this machine; go-researcher claims about go mod init were wrong once
metadata:
  type: project
---

- 2026-12-09: local go1.27.4, latest stable go1.27.5 (go.dev/dl/?mode=json).
- `go mod init` with go1.27.4 writes `go 1.27.4` and no `toolchain` line (run in scratchpad). go-researcher said `go 1.26.0` from 1.26 notes: wrong.

**Why:** researcher answers from release notes can disagree with the real binary.
**How to apply:** for any go-command behaviour a plan depends on, run it in the scratchpad and trust the output over [[researcher]] text.
