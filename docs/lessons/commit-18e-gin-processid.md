# Commit 18e — ProcessID thành Gin middleware

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — Web layer, mục Commit 18e](../go/04-web-layer.md)

## Mục tiêu

Đưa `ProcessID` vào trong Gin (`engine.Use`) thay vì bọc ngoài engine. Kèm một việc dọn dẹp: tách phần docs của bff ra khỏi `app.go`.

## Đã làm

- `libs/middlewares/processid.go`: `ProcessID()` trả `gin.HandlerFunc`; ID vẫn nằm trong request context. Thêm `ProcessIDFor(w, r)`, cầu nối tạm (xem Pitfall).
- `services/{invoice,bff}/internal/app/app.go`: `engine.Use(middlewares.ProcessID())`; ngoài engine chỉ còn `RequestLog(Recover(engine))`.
- `services/bff/.../modules/docs/docs.go`: thêm `Register(r, prefix, invoiceProxy)`, `app.go` chỉ còn một dòng `docsmodule.Register(...)`.
- `libs/middlewares/requestlog.go`, `libs/filters/{errors,recover}.go`: đọc ID bằng `ProcessIDFor`.

## Quyết định

- ID để trong request context, không dùng `c.Set`: `httpclient` và `dto` đọc bằng `ProcessIDFrom(ctx)`.
- Docs bff dùng `gin.WrapH` cho route thường; `WrapH` chỉ sai ở `NoRoute` (18b).
- Bỏ qua: chuyển luôn `RequestLog`/`Recover` vào Gin (đó là 18f/18g).

## Pitfall

- `c.Request = c.Request.WithContext(...)` tạo request mới. `RequestLog` và `Recover` nằm ngoài engine vẫn giữ request cũ, nên `ProcessIDFrom(r.Context())` ở đó là `""`: log mất `process_id`, body lỗi mất `processId`. `build/vet/lint` không bắt được. Cầu nối: đọc từ header response. Xóa ở 18f/18g.

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues).

## Quan sát

Chạy invoice (8081) và bff (8080), `curl -i localhost:8080/api/invoices/abc`: response có `X-Process-Id`, log có cùng `process_id` ở cả hai service. Gửi `-H "X-Process-Id: <uuid>"` thì ID được giữ cho tới invoice. Route 404 cũng có ID. `/api/docs` và `/api/docs/invoice/openapi.yaml` trả 200.

## Câu hỏi trong buổi

(chưa có)
