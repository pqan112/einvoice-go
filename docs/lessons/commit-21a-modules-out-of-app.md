# Commit 21a — refactor/layout: move modules out of internal/app

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/04-web-layer.md](../go/04-web-layer.md) (mục "Lựa chọn đã bỏ" của 12a, đã ghi đảo lại)

## Mục tiêu

`internal/app/modules/` → `internal/modules/`. `internal/app/` chỉ còn `app.go` (wiring). Không đổi hành vi.

## Đã làm

- `git mv` 3 folder: bff `docs`, bff `invoice`, invoice `invoice`. Product chưa có modules.
- Sửa import ở `services/{bff,invoice}/internal/app/app.go`; `gofumpt` xếp lại thứ tự import (path `internal/modules` đứng sau `internal/config`).
- Sửa comment `services/invoice/internal/infra/infra.go`: `Infra` không nằm trong `app` hay `modules`, vì `app` import `modules` và `modules` cần `Infra` (import cycle).
- Cập nhật `.claude/rules/coding.md` (đường dẫn feature), `commit-specs.md` (hàng 21a), docs go/04, go/05, go/06, `PLAN.md`.

## Quyết định

- Giữ `internal/app/app.go` thay vì dồn vào `internal/`: `app` là nơi wiring, tách riêng khỏi feature.
- Đảo quyết định của 12a (bám cấu trúc NestJS `src/app/modules`): `app/` gồm hai vai trò khác nhau, nên tách; `modules/` ngang hàng `config/`, `infra/`, `db/`.
- Lesson và plan cũ giữ nguyên đường dẫn cũ vì là lịch sử.

## Pitfall

- Đổi path import làm `gofumpt` báo sai thứ tự import; chạy `golangci-lint fmt` để sửa.
- Thư mục rỗng `internal/app/modules/` còn trên đĩa ở bff và invoice (git không theo dõi thư mục rỗng); xoá tay.

## Test (skip until commit 53)

`make check` xanh (build + vet + lint, 0 issues).

## Quan sát

`ls services/*/internal` thấy `modules/` ngang `app/`. Chưa chạy live (chỉ di chuyển file).

## Câu hỏi trong buổi

- Best practice layout Go cho dự án lớn: trả lời trong chat, không có doc riêng.
