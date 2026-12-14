# Commit 20i — gom dependency vào struct Infra

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — web layer](../go/04-web-layer.md), mục "Commit 20i"

## Mục tiêu

Thử cách gom `Logger` + `DB` vào `Infra` và một hàm wiring cho mỗi module (do bạn đề xuất), thay cho `samber/do` đã bỏ ở 20c.

## Đã làm

- `internal/infra/infra.go` (mới), sửa `modules/invoice/invoice.go`, `internal/app/app.go`, `cmd/invoice/main.go`.
- `make check` xanh. Diff Go +35/−13.

## Cập nhật sau đó

Bỏ tham số `logger` ở mọi tầng: `main.go` gọi `slog.SetDefault(logger)`, các file gọi thẳng `slog.*`. `Infra` chỉ còn `DB`. Chi tiết và bảng trước/sau: [go/04](../go/04-web-layer.md), mục "Cập nhật 20i".

## Quyết định

- Package riêng `infra` để tránh import cycle với `app`.
- `newRepo/newService/newController` giữ tham số rõ ràng; chỉ `invoice.New` nhận `*Infra`.
- Không đổi bff; không thêm `ServiceDeps` (chưa có module phụ thuộc module).

## Test (skip until commit 53)

Chưa có test. Coder không chạy thật; bạn tự kiểm: `go run ./services/invoice/cmd/invoice` (POST/GET như cũ, Ctrl+C log "shutting down" rồi "stopped").

## Câu hỏi trong buổi

- Cách gom `Infra` có hơn `samber/do` không? Gọn hơn nhiều (+35 so với +217), xem [go/04](../go/04-web-layer.md).
