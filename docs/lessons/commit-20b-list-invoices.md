# Commit 20b — list invoices (pagination, filter, search, sort)

- **Commit:** (chờ commit)
- **Kiến thức:** [go/06 — MongoDB](../go/06-mongodb.md), mục "Commit 20b"; [go/04 — web layer](../go/04-web-layer.md), mục "Commit 20b"

## Mục tiêu

`GET /invoices` trả một trang invoice: `page` + `limit`, `sortBy` + `sortOrder`, filter `status`, `createdFrom`, `createdTo`, tìm `q`. Phần phân trang viết một lần ở `libs/listquery` để product (22) và user (26) dùng lại.

## Đã làm

- `libs/listquery/listquery.go`: `Params`, `Skip`, `ResolveSort`, `Meta`, `Page[T]`, `NewPage` (không biết Mongo hay Postgres).
- `services/invoice/.../modules/invoice/`: `ListInvoicesQuery` (nhúng `Params`), handler `list`, `service.List`, `repo.List` (`CountDocuments` + `Find` sort/skip/limit), index `createdAt_-1`, route `GET /invoices`.
- `libs/invoiceapi/status.go`: thêm `StatusSent`, `StatusPaid`.
- Hai file openapi của bff: GET list + schema `ListMeta`, `InvoiceList`, `InvoiceListResponse`.
- bff không đổi code: `GET /api/invoices?...` đi qua reverse proxy có sẵn.

## Quyết định

- Response giữ envelope: `data: {items, meta{page,limit,total,totalPages}}`. `items` không bao giờ `null`; page vượt cuối trả 200 với `items: []`.
- Giá trị sai (`limit=1000`, `page=0`, `sortOrder=up`, `status=bogus`) trả 400, không tự cắt về mức tối đa (che lỗi client).
- `sortBy` theo whitelist (`createdAt`, `updatedAt`, `totalAmount`), luôn thêm `_id` làm tie-breaker để trang ổn định.
- `q`: regex không phân biệt hoa thường trên `client.name` / `client.email`, escape bằng `regexp.QuoteMeta`. Loại `$text` index (không khớp chuỗi con).
- `createdFrom`/`createdTo` là `*time.Time`, inclusive. Gin gán zero time khi giá trị rỗng, nên service coi nil và zero là "không gửi" (`optionalTime`).
- Filter `status` nhận `created sent paid` (thêm hằng `SENT`, `PAID` theo yêu cầu).
- **bff: pass-through proxy** thay vì typed client + handler riêng (YAGNI, bff chưa dùng dữ liệu list). Chuyển sang typed client ở commit 20j.
- Loại: cursor pagination (spec nói page+limit), `ListInvoices` trong `libs/invoiceapi` (code chưa ai gọi).

## Pitfall

- Gin bind `?createdTo=` thành zero time, không phải `nil`: `createdTo` rỗng làm list trống, `createdFrom` + `createdTo` rỗng trả 400. Sửa bằng `optionalTime`.
- `var items []Invoice` marshal thành `null`; dùng slice rỗng khởi tạo.
- Dấu `+` của múi giờ trong URL phải viết `%2B`.
- Lỗi bind hiện tên field Go (`ListInvoicesQuery.Params.Limit`), cùng kiểu với `create`.

## Test (skip until commit 53)

Chưa có test. Đã curl thật (invoice 18081, bff 18080): list, phân trang, sort whitelist 400, `q=.*` và `q=(` trả 200 rỗng, filter ngày, qua bff cùng shape; `getIndexes()` có `status_1` và `createdAt_-1`.

## Quan sát

`curl "localhost:8080/api/invoices?limit=2&page=2&sortBy=totalAmount&sortOrder=asc&q=ann"`; bff Swagger có GET mới.

## Câu hỏi trong buổi

- Pass-through proxy có phải best practice không? Trả lời trong buổi: đủ tốt khi bff chỉ là gateway, đổi sang typed client khi cần reshape/gộp dữ liệu (commit 20j, liên quan 28).
