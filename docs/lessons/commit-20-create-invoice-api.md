# Commit 20 — create invoice API

- **Commit:** (chờ commit)
- **Kiến thức:** [go/06 — MongoDB](../go/06-mongodb.md), mục "Commit 20"; [go/04 — web layer](../go/04-web-layer.md) (pitfall "Try it out")

## Mục tiêu

Invoice có module layered thật (handler → service → repository): `POST /invoices` lưu vào Mongo, `GET /invoices/:id` đọc lại. bff chuyển `POST /api/invoices` qua proxy. Swagger chỉ còn một trang, ở bff.

## Đã làm

- `services/invoice/internal/app/modules/invoice/`: `controller.go` (chỉ HTTP), `service.go` (tính tiền, status), `repo.go` (Mongo, `EnsureIndexes`), `dto.go` (request + `binding` tag), `invoice.go` (`New` + `Register`).
- `libs/invoiceapi/invoiceapi.go`: kiểu `Invoice`, `ClientInfo`, `Item`, `Status` thật; 404/400 của invoice thành `apperr` nên bff trả đúng 404/400 thay vì 500.
- `app.go` + `main.go`: nhận `ctx` và `db`; `EnsureIndexes` lỗi thì không khởi động.
- `libs/openapi`: thêm `RegisterSpec` (chỉ route `/openapi.yaml`); invoice dùng nó, trang Swagger chỉ ở bff.
- Hai file `openapi.yaml`: `POST`, schema thật, `servers: ../..` ở spec invoice để "Try it out" từ trang bff gọi `/api`.

## Quyết định

- Interface do bên dùng định nghĩa: `handler` khai báo `invoiceService`, `service` khai báo `invoiceRepo`; chỉ `Handler` được export.
- Tiền là `int64` đơn vị nhỏ nhất, số trên wire. Request nhận `total` của item nhưng server **không tin**, luôn tính lại `unitPrice*quantity`; VAT làm tròn half-up bằng số nguyên.
- Status `created` do service đặt (luật nghiệp vụ); id và timestamps do repository đặt, cắt về ms vì Mongo lưu ms (không cắt thì POST và GET lệch `createdAt`).
- Id hex sai trả 400, không thấy trả 404 (NestJS ném lỗi, ra 500).
- Index `{status: 1}` tạo ngay lúc khởi động.
- Chuyên nghiệp hơn NestJS: validate ở biên (bounds chống tràn int64), lỗi typed client giữ nguyên message upstream. Chưa validate `productId` tồn tại (cần product service): `TODO(commit 22)` trong `buildItems`, ghi ở [PLAN.md](../PLAN.md).
- Loại: float64 cho tiền, tin `total` của client, hai `servers` trong spec, trang Swagger riêng cho invoice.
- Bind error dùng `%w: %w` vì errorlint không chấp nhận `%v`.

## Pitfall

- `servers: ../..` trong spec: Swagger UI giải URL tương đối theo URL của spec, nên cùng một spec đúng cả khi mở từ bff.
- Lỗi typed client nếu bọc nguyên văn thì message lộ ra ngoài bị lặp ("not found: not found") và có prefix `invoiceapi:`; dùng error type riêng với `Unwrap` trả sentinel.

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues). Đã thử tay luồng POST/GET trên Swagger bff.

## Quan sát

`make up`, `make run-invoice`, `make run-bff`; mở http://localhost:8080/api/docs, chọn spec invoice, `POST /api/invoices` (201, `status: "created"`, `total` do server tính), rồi `GET /api/invoices/{id}` (cùng `createdAt`). `GET /api/invoices/abc` → 400, id hex không tồn tại → 404.

## Câu hỏi trong buổi

- Pagination, filter, search, sort cho invoice/product/user: chưa làm, thiết kế ghi ở [PLAN.md](../PLAN.md), mục "Việc cần làm ở commit sau".
