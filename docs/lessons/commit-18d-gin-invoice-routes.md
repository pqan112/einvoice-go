# Commit 18d — route invoice sang Gin, bỏ ServeMux

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — Web layer, mục Commit 18d](../go/04-web-layer.md)

## Mục tiêu

Chuyển nốt route còn lại (invoice, bff proxy) sang Gin và xóa `http.ServeMux` khỏi cả hai service.

## Đã làm

- `services/invoice/.../modules/invoice/invoice.go`: `Register(r gin.IRoutes)`, route `GET /invoices/:id`, đọc bằng `c.Param`.
- `services/invoice/.../app.go`: `invoice.Register(engine)`, bỏ mux và `NoRoute`.
- `services/bff/.../modules/invoice/controller.go`: `GetInvoice` trả `gin.HandlerFunc`.
- `services/bff/.../app.go`: group `/api`; `GET /invoices/:id`, `Any /invoices` và `GET /docs/invoice/openapi.yaml` qua proxy; path sâu hơn `/api/invoices/...` qua `NoRoute`; helper `serve` bọc `http.Handler` thành `gin.HandlerFunc`.

## Quyết định

- Proxy dùng `serve(http.StripPrefix(...))`; `ReverseProxy` vẫn là `http.Handler` nên không viết lại.
- Không đăng ký `/invoices/*path` vì wildcard cạnh `:id` làm Gin panic; `NoRoute` kiểm tra prefix và chuyển cho proxy, còn lại `http.NotFound`.
- Sai method vào `/invoices/:id` giờ trả 404 (mux trả 405); giữ mặc định Gin.

## Pitfall

- `NoRoute` đặt sẵn status 404; vẫn phải `c.Status(200)` trước khi chuyển cho proxy (như 18b).

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues).

## Quan sát

**Chưa chạy thật:** lần chạy service để curl bị chặn. Cần chạy `make run-invoice`, `make run-bff` rồi curl: `/api/invoices/x`, `POST /api/invoices`, `/api/invoices/x/y`, `/api/docs/invoice/openapi.yaml`, `/nope` (404); kiểm tra status đúng và `X-Process-Id` chỉ một lần.

## Câu hỏi trong buổi

(chưa có)
