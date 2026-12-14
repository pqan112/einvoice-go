# Commit 20j — bff list invoice qua typed client và handler riêng

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/05-http-client.md](../go/05-http-client.md) (mục Commit 20j), [docs/go/04-web-layer.md](../go/04-web-layer.md) (mục Commit 20j)

## Mục tiêu

`GET /api/invoices` không còn là proxy mù. bff tự bind và validate query, gọi invoice bằng typed client, rồi tự ghi response.

## Đã làm

- `libs/invoiceapi`: `ListQuery` (chuyển từ invoice sang đây), `Values()`, `Client.ListInvoices`, helper generic `getJSON[T]` (`GetInvoice` dùng chung).
- invoice: bỏ `ListInvoicesQuery`, dùng `invoiceapi.ListQuery`.
- bff: handler `ListInvoices` trong `modules/invoice/controller.go`; `app.go` đổi `api.Any("/invoices")` thành `api.POST` (Gin panic nếu trùng route GET).
- `openapi.yaml` bff không đổi (shape giữ nguyên).

## Quyết định

- Một contract `ListQuery` dùng chung cho bff, invoice và client; không copy struct.
- bff chỉ validate hình dạng (tag). Whitelist `sortBy` và `createdFrom <= createdTo` thuộc invoice.
- `Values()` bỏ giá trị rỗng và time zero, vì Gin bind `?createdTo=` thành time zero.
- PUT/PATCH/DELETE không forward mù nữa; làm đủ ở commit 20l (DELETE mềm mặc định, `?hard=true` xóa cứng, chỉ khi `CREATED`).

## Pitfall

- `api.Any` gồm GET nên trùng `api.GET`: Gin panic lúc khởi động.

## Test (skip until commit 53)

Chưa có test.

## Quan sát

`make run-all`, rồi curl: `/api/invoices`, `?page=2&limit=5`, `?status=paid`, `?sortBy=bad` (400 từ invoice), `?limit=0` (400 từ bff, log invoice không có request), POST vẫn qua proxy, `process_id` giống nhau ở hai service.

## Câu hỏi trong buổi

- bff có còn gọi invoice cho PUT/DELETE/PATCH không? Có, nhưng ở commit 20l bằng handler riêng (xem plan 20l trong `commit-specs.md`).
