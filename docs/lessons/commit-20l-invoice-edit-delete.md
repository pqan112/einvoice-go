# Commit 20l — Sửa và xóa invoice (PUT, DELETE) qua bff

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/06-mongodb.md](../go/06-mongodb.md) (mục Commit 20l: update có điều kiện, xóa mềm), [docs/go/05-http-client.md](../go/05-http-client.md) (mục Commit 20l: `doJSON`, 204, 409)

## Mục tiêu

Hoàn thiện CRUD của invoice: sửa (`PUT /invoices/:id`) và xóa (`DELETE /invoices/:id`), bff gọi qua typed client với handler riêng (như `GetInvoice`, `ListInvoices`).

## Đã làm

- `libs/invoiceapi`: file mới `request.go` (`CreateInvoiceRequest`, `EditInvoiceRequest`, `ClientRequest`, `ItemRequest`, `DeleteQuery`). `getJSON` thành `doJSON` (có body, nhận 200 và 204, 409 thành `ErrConflict`). Thêm `EditInvoice`, `DeleteInvoice(ctx, id, hard)`.
- invoice `repo.go`: field `DeletedAt`, filter `notDeleted` cho get/list/count, `Update`, `SoftDelete`, `HardDelete`, `classifyMiss` (404 hay 409). `service.go` có `Edit`, `Delete`. `controller.go` và `invoice.go` có handler và route `PUT`, `DELETE`.
- bff: `CreateInvoice`, `EditInvoice`, `DeleteInvoice` handler, 3 route trong `app.go`. `libs/invoiceapi` thêm `Client.CreateInvoice`; `doJSON` nhận cả 200 và 201 (invoice trả 201 khi tạo). Proxy chỉ còn phục vụ đường dẫn sâu qua `NoRoute`.
- OpenAPI của bff và invoice: thêm `put`, `delete`, query `hard`, schema `EditInvoiceRequest`.

## Quyết định

- **Không có PATCH.** Chỉ PUT: client gửi đủ client + items, có validation ở phía client. Bỏ phần merge và rủi ro hai PATCH song song làm mất dữ liệu. DTO tên `EditInvoiceRequest`.
- **Một filter vừa kiểm tra vừa ghi** (`_id`, `status: created`, `deletedAt: nil`). Không khớp thì mới tra `FindByID` để phân 404 và 409. Không dùng "đọc rồi ghi" vì status có thể đổi giữa hai bước.
- **Xóa mềm** bằng `DeletedAt *time.Time`; filter `deletedAt: nil` khớp cả document cũ chưa có field.
- **`?hard=true` xóa hẳn được cả invoice đã xóa mềm** (bạn chọn); xóa mềm lần hai thì 404.
- **DELETE trả 204**, không body.
- **POST cũng qua typed client** (bạn yêu cầu giữa buổi): PUT cũng có body mà đã dùng typed client, nên POST giữ proxy là thiếu nhất quán. Proxy hợp với việc chuyển nguyên request; khi bff cần validate, đổi dữ liệu hay ghép nhiều service thì dùng handler riêng. Proxy giữ lại cho `NoRoute` (đường dẫn sâu), xóa khi mọi route có handler riêng.
- Chưa có index cho `deletedAt`; công thức tiền không đụng (commit 20f).

## Pitfall

- `c.Status(204)` và `c.Writer.WriteHeader(204)` trong Gin là cùng một lời gọi; comment ban đầu của coder nói sai, reviewer bắt được.
- `doJSON` ban đầu chỉ nhận 200: chuyển POST sang client mà không nhận 201 thì tạo thành công vẫn bị coi là lỗi.
- Message 409 kết thúc bằng `: conflict` vì `%w` nối text của sentinel.

## Test (skip until commit 53)

Chưa có test. `make check` xanh.

## Quan sát

Chưa chạy live (Docker tắt). Sau `make up` và `make run-all`, qua bff `/api/invoices`:

- `POST` tạo: 201 (nay qua typed client); body sai: 400 do bff bind. `PUT` đổi client + items: 200, tiền tính lại, `updatedAt` đổi. Body thiếu field: 400. Id sai: 400. Id lạ hợp lệ: 404.
- Đặt `status: "sent"` bằng mongosh: PUT và DELETE đều 409.
- `DELETE`: 204; GET sau đó 404, list không còn, `meta.total` giảm, doc Mongo còn `deletedAt`. DELETE lần hai: 404. `DELETE ?hard=true`: 204, doc mất (cũng xóa được doc đã xóa mềm). `?hard=abc`: 400.

## Câu hỏi trong buổi

- PATCH hay PUT cho sửa invoice? Chọn PUT, xem mục Quyết định ở trên.
- Sao POST dùng proxy còn PUT dùng typed client? Chỉ vì chưa chuyển; đã chuyển POST, xem mục Quyết định.
