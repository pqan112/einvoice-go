# PLAN — tiến độ học

Mở file này đầu mỗi buổi để biết: đã làm gì, đang ở đâu, làm gì tiếp. Cập nhật trong skill `commit-finish`.

## Trạng thái hiện tại

- **Commit đang làm:** 02 — bài học Go modules và toolchain (xong, chờ bạn commit).
- **Commit tiếp theo:** 03 — init Go module `github.com/pqan/einvoice` với một service chạy được; nâng Go lên 1.27.5 trước.

## Quyết định chờ lưu

(Quyết định chưa lưu được vào memorygraph vì timeout. Trống = không có.)

- [decision] Module path `github.com/pqan/einvoice` (khớp địa chỉ repo; bỏ `einvoice-go` ngắn). Tag: einvoice-go, decision.
- [decision] Bỏ agent `docs-writer`: coder viết topic doc `docs/go/`, main session viết `docs/lessons/` + PLAN. Tag: einvoice-go, decision.
- [pitfall] `go mod init` trên go1.27.4 ghi `go 1.27.4`, không có dòng `toolchain` (researcher nói sai là 1.26.0). Tag: einvoice-go, pitfall.

## Roadmap

Chi tiết từng commit: [commit-specs.md](../.claude/skills/commit-start/references/commit-specs.md). Cùng số thứ tự với bản Spring Boot.

| # | Trạng thái | Doc |
| - | ---------- | --- |
| 01 | xong, chờ commit | [commit-01](lessons/commit-01-setup-tooling.md) |
| 02 | xong, chờ commit | [commit-02](lessons/commit-02-go-modules-basics.md), [go/02](go/02-go-modules-and-layout.md) |
| 03 | chưa làm |  |
| 04 | chưa làm |  |
| 05 | chưa làm |  |
| 06 | chưa làm |  |
| 07 | chưa làm |  |
| 08 | chưa làm |  |
| 09 | chưa làm |  |
| 10 | chưa làm |  |
| 11 | chưa làm |  |
| 12 | chưa làm |  |
| 13 | chưa làm |  |
| 14 | chưa làm |  |
| 15 | chưa làm |  |
| 16 | chưa làm |  |
| 17 | chưa làm |  |
| 18 | chưa làm |  |
| 18a | chưa làm | |
| 19 | chưa làm |  |
| 20 | chưa làm |  |
| 21 | chưa làm |  |
| 22 | chưa làm |  |
| 23 | chưa làm |  |
| 24 | chưa làm |  |
| 25 | chưa làm |  |
| 26 | chưa làm |  |
| 27 | chưa làm |  |
| 28 | chưa làm |  |
| 29 | chưa làm |  |
| 30 | chưa làm |  |
| 31 | chưa làm |  |
| 32 | chưa làm |  |
| 33 | chưa làm |  |
| 34 | chưa làm |  |
| 35 | chưa làm |  |
| 36 | chưa làm |  |
| 37 | chưa làm |  |
| 38 | chưa làm |  |
| 39 | chưa làm |  |
| 40 | chưa làm |  |
| 41 | chưa làm |  |
| 42 | chưa làm |  |
| 43 | chưa làm |  |
| 44 | chưa làm |  |
| 45 | chưa làm |  |
| 46 | chưa làm |  |
| 47 | chưa làm |  |
| 48 | chưa làm |  |
| 49 | chưa làm |  |
| 50 | chưa làm |  |
| 51 | chưa làm |  |
| 52 | chưa làm |  |
| 53 | chưa làm |  |
| 54 | chưa làm |  |
| 55 | chưa làm |  |
| 56 | chưa làm |  |
| 57 | chưa làm |  |
| 58 | chưa làm |  |
| 59 | chưa làm |  |
| 60 | chưa làm |  |
| 61 | chưa làm |  |
| 62 | chưa làm |  |

## Nhật ký

- 2026-12-09 — **Commit 01:** copy bộ workflow từ `einvoice-spring-boot` sang Go: `CLAUDE.md`, `.claude/` (rules, skills, agents), `.githooks/`, tag memorygraph `einvoice-go`. Stack đề xuất: ServeMux (sau đó Gin ở 18a), mongo-driver v2, pgx + sqlc + goose, franz-go, grpc + buf, slog, DI thủ công.
- 2026-12-09 — **Commit 02:** topic doc `docs/go/02-go-modules-and-layout.md` (modules, `go.mod`, `internal/`, toolchain, lab thật go1.27.4). Chốt module path `github.com/pqan/einvoice`; xoá agent `docs-writer` (coder viết topic doc, main viết lesson + PLAN).

## Review list

- Xác nhận stack Go trước commit 03 (sqlc vs GORM, franz-go vs kafka-go). Đã chốt: Go thuần (ServeMux) trước, commit 18a đổi sang Gin, không dùng Fiber.
- Nâng Go lên 1.27.5 (`winget upgrade GoLang.Go`) và ghi vào setup doc ở commit 03.
- Cài `golangci-lint` v2, `gofumpt` (xem [setup](setup/windows-dev-environment.md)) trước commit 05.
