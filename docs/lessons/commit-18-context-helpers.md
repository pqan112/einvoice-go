# Commit 18 — Context helper có kiểu

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — Web layer, mục Commit 18](../go/04-web-layer.md)

## Mục tiêu

Bản NestJS `20ab6f7` thêm decorator `@ProcessId()` và `@RequestParams()` để handler lấy dữ liệu request. Go không có decorator; tương đương là hàm helper đọc `context.Context`.

## Đã làm

- `libs/middlewares/processid.go`: thêm `WithProcessID(ctx, id)`; middleware `ProcessID` dùng nó. `ProcessIDFrom` đã có từ commit 11.

## Quyết định

- Không thêm `RequestParams`: `r.PathValue` đủ dùng, Gin (18a) sẽ đổi cách đọc param.
- Chỉ một file biết key và kiểu của process ID.

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues).

## Quan sát

Hành vi không đổi: `curl -i localhost:8080/api/invoices` vẫn trả một header `X-Process-Id` và cùng `process_id` trong log.

## Câu hỏi trong buổi

(chưa có)
