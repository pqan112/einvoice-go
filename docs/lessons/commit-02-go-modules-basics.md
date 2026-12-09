# Commit 02 — Go modules và toolchain

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/02-go-modules-and-layout.md](../go/02-go-modules-and-layout.md) (toàn bộ doc, viết ở commit này; commit 03, 04, 05 bổ sung code thật)

## Mục tiêu

Hiểu module, package, import path, `go.mod`, `go.sum`, `internal/` và các lệnh `go` trước khi tạo `go.mod` thật ở commit 03. Không có code service.

## Đã làm

- Topic doc `docs/go/02-go-modules-and-layout.md`: đủ 11 section theo template, có bảng so sánh với NestJS (`nx.json`, `tsconfig.base.json`, `pnpm-workspace.yaml`) và 6 bài tập.
- Bài 1 chạy lab trong thư mục tạm ngoài repo (go1.27.4): `go mod init`, `go run`, `go list`, lỗi `use of internal package ... not allowed`, `go get` rồi xem `go.sum`, `go mod tidy`, `go env`, `go tool`.
- Xoá `docs/go/.gitkeep` vì thư mục đã có file thật.
- Dọn workflow: xoá agent `docs-writer`. Coder viết topic doc, main session viết `docs/lessons/` và `docs/PLAN.md` (sửa `CLAUDE.md`, `.claude/agents/planner.md`, `.claude/skills/commit-finish/SKILL.md`, doc commit 01).

## Quyết định

- Module path của repo: `github.com/pqan/einvoice` (dùng ở commit 03). Phương án ngắn `einvoice-go` bị bỏ: không khớp địa chỉ repo.
- Nâng Go lên 1.27.5 để đến commit 03 (máy đang có 1.27.4).
- Coder viết topic doc vì doc cần output thật từ lab; hai agent sửa cùng một file dễ đụng nhau.
- Bỏ agent `docs-writer` cho gọn workflow (quyết định của bạn).

## Pitfall

- `go mod init` trên go1.27.4 ghi `go 1.27.4`, không có dòng `toolchain`. Research agent nói sẽ là `go 1.26.0`: sai. Luôn chạy lệnh để kiểm, không tin trí nhớ.
- `go get` một lib mà code chưa import thì `go mod tidy` xoá nó.

## Test (skip until commit 53)

Không có.

## Quan sát

Mở `docs/go/02-go-modules-and-layout.md`, chạy lại Bài 1 trong thư mục tạm: thấy `go.mod` sinh ra, lỗi `internal`, `go.sum` xuất hiện sau `go get`.

## Câu hỏi trong buổi

- Coder hay docs-writer viết topic doc, cái nào nhanh hơn, có song song được không? Chọn coder; docs-writer bị xoá.
