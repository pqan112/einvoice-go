# Commit 18b — Gin engine bọc ServeMux

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — Web layer, mục Commit 18b](../go/04-web-layer.md), [setup/gin-from-scratch](../setup/gin-from-scratch.md)

## Mục tiêu

Đưa Gin vào cả bff và invoice mà chưa đổi hành vi nào: engine đứng giữa, mux cũ xử lý mọi request qua `NoRoute`.

## Đã làm

- `go.mod`, `go.sum`: thêm `gin v1.12.0` và các dependency gián tiếp.
- `services/bff/internal/app/app.go`, `services/invoice/internal/app/app.go`: `gin.New()`, `NoRoute` gọi mux, middleware cũ bọc engine.

## Quyết định

- `NoRoute` gọi mux sau `c.Status(200)`, không dùng `gin.WrapH` (Gin đặt status 404 sẵn; xem pitfall).
- Chưa đặt Gin mode, chưa đổi route hay middleware: để các commit sau.

## Pitfall

- `WrapH(mux)` làm `/api/docs` và `openapi.yaml` trả 404 dù body đúng; build/vet/lint không bắt được, chỉ lộ khi chạy thật.

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues). Code mẫu trong guide Gin đã được biên dịch và chạy thử trong thư mục tạm ngoài repo: ping, group, auth middleware (401), binding 400/201 đều đúng.

## Quan sát

Chạy invoice (18081) + bff (18080): `/api/invoices/42`, `/health/liveness`, `/api/docs`, `/api/docs/invoice/openapi.yaml` đều 200, `/nope` 404, một header `X-Process-Id`.

## Câu hỏi trong buổi

(chưa có)
