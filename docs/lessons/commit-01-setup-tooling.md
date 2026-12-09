# Commit 01 — setup tooling

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/](../go/) (chưa có topic doc: commit này chỉ dựng workflow)

## Mục tiêu

Dựng cùng bộ workflow như `einvoice-spring-boot` cho dự án Go: một commit = một checkpoint học, agent planner/coder/reviewer/docs-writer, graphify, memorygraph.

## Đã làm

- `CLAUDE.md`, `.claude/rules/*`, `.claude/skills/*`, `.claude/agents/*` (thay `spring-researcher` bằng `go-researcher`).
- `.githooks/` (pre-commit: gofumpt + go vet + graphify + export memorygraph; commit-msg: kiểm tra `<type>/<scope>: <subject>`).
- `docs/PLAN.md`, `commit-specs.md` (62 commit, cùng số với bản Spring).

## Quyết định

- Một Go module ở root, không `go.work`: đơn giản, `internal/` đủ để giữ ranh giới service.
- Go thuần `net/http` + `ServeMux` trước, commit 18a đổi sang Gin (chỉ học 1 framework, không Fiber). sqlc thay ORM, DI thủ công.
- Chưa viết test trước commit 53–54 (giống bản Spring).

## Test (skip until commit 53)

Không có.

## Quan sát

`git config core.hooksPath` trả `.githooks`; `graphify` và `memorygraph` chạy được.

## Câu hỏi trong buổi

Chưa có.
