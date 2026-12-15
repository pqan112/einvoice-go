# Commit 23 — Làm code nhất quán

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/05-http-client.md](../go/05-http-client.md) (chỉ đổi tên `EditInvoice` → `UpdateInvoice`).

## Mục tiêu

Quét code sau commit 20-22b, đưa invoice về cùng kiểu với product (module mới hơn) và dọn literal lặp theo quy tắc no-magic (`coding.md`). Hành vi không đổi: cùng route, status code, JSON.

## Đã làm

- Đổi `Edit` → `Update` cho PUT invoice ở mọi nơi: `libs/invoiceapi` (`UpdateInvoiceRequest`, `UpdateInvoice`), invoice controller/routes/service, bff controller/routes. Product, repo invoice và NestJS đều dùng `update`.
- Gom hằng số: `middlewares.MaxBodyBytes` (trước đây `1 << 20` copy ở 3 `app.go`), `openapi.DocsPath`, `invoicemodule.InvoicesPath` (bff), `defaultSortKey` (invoice service).
- Cho giống product: bỏ biến `resp :=` ở product controller, `invoiceHandler` → `invoiceController`, product `app.go` tách bước `New` và `Register`, log bff `"app init failed"`.
- Sửa comment sai: package doc `app.go` (invoice, bff), doc `Config` (invoice, product), comment đặt nhầm dòng ở `invoiceapi.ListInvoices`.

## Quyết định

- Đổi tên `Edit` → `Update` kể cả `operationId` (`updateInvoice`) và schema (`UpdateInvoiceRequest`) trong Swagger của bff (bạn chọn). Bỏ qua: giữ `Edit` (20l chọn trước khi có product, hai từ cho một việc).
- Literal dùng ở hai file thì để một const export ở một chỗ, hai file cùng import (bạn chọn); không giữ copy cục bộ.
- Bỏ qua có chủ ý: `ReadHeaderTimeout` và đoạn shutdown lặp ở 3 `main.go` (cần `libs/server`), đổi thứ tự method (diff nhiễu), const cho mọi tên field Mongo.

## Pitfall

- Coder xóa CRLF khỏi các file Go đã sửa để gofumpt trong `make check` xanh. `.gitattributes` là `* text=auto eol=lf` nên diff không bị nhiễu (66 dòng thêm, 66 xóa).

## Test (skip until commit 53)

Không có. `make check` xanh.

## Quan sát

Chưa chạy live. Kiểm: `PUT /api/invoices/{id}` vẫn 200; `GET /api/openapi.yaml` có `operationId: updateInvoice` và schema `UpdateInvoiceRequest`; `/api/docs` vẫn ra Swagger UI; lỗi 404/409 của PUT có prefix `update invoice:` (chưa kiểm prefix có lộ ra message 4xx không).

## Câu hỏi trong buổi

- Nếu bỏ `InvoicesPath`/`DocsPath` thì thay bằng gì? Không thay: giữ literal, trái no-magic. Bạn chọn giữ và import chung.
