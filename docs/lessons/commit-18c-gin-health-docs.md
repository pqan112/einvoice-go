# Commit 18c — health và docs sang Gin

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — Web layer, mục Commit 18c](../go/04-web-layer.md)

## Mục tiêu

Chuyển nhóm route đơn giản nhất (health, docs) từ ServeMux sang Gin, hành vi giữ nguyên.

## Đã làm

- `libs/health/health.go`, `libs/openapi/openapi.go`: `Register(r gin.IRoutes, ...)`, handler là `gin.HandlerFunc`, ghi bằng `c.JSON` / `c.Data` / `c.String`.
- `services/bff/internal/app/app.go`, `services/invoice/internal/app/app.go`: tạo engine trước, đăng ký health và docs lên engine, mux giữ phần còn lại.

## Quyết định

- Nhận `gin.IRoutes` (không phải `*gin.Engine`) để 18d dùng lại cho group `/api`.
- Proxy spec invoice ở bff để nguyên trong mux; chuyển ở 18d cùng các route invoice.

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues).

## Quan sát

Chạy bff + invoice, curl: health, docs, openapi.yaml ở cả hai service đều 200 đúng content type; `/api/docs/invoice/openapi.yaml`, `/api/invoices/x` vẫn 200 qua mux.

## Câu hỏi trong buổi

(chưa có)
