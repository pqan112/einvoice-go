# Commit 20q — huma: OpenAPI sinh từ struct cho bff

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/04-web-layer.md](../go/04-web-layer.md) (mục "Commit 20q")

## Mục tiêu

Bỏ `openapi.yaml` viết tay của bff (875 dòng, dễ lệch code). Spec nay sinh từ struct và tag bằng huma. Chỉ bff có Swagger.

## Đã làm

- `go get huma/v2 v2.41.0` (adapter `humagin`, gin vẫn v1.12.0).
- 10 route bff (`/api/invoices*`, `/api/products*`) thành `huma.Register` với handler có kiểu: `modules/{invoice,product}/{controller,routes}.go`. Handler trả lỗi của typed client nguyên vẹn.
- `libs/filters/huma.go` (mới): `UseHuma()` ghi đè `huma.NewError` và `huma.NewErrorWithContext`, nên mọi lỗi đi qua envelope `{message, statusCode, processId, errors}`. Bảng map message huma sang `rule` ngắn (`required`, `notblank`, `max`, `min`, `oneof`, `email`, `uuid`, `mongodb`) và `message` mặc định theo rule.
- `libs/filters/errors.go`: `errorBody` thành `ErrorResponse` (export, có `Error()`/`GetStatus()`); `FieldError` thêm `Message`.
- `libs/dto/response.go`: `NewResponse[T]`, `Output[T]`.
- Tag huma thêm cạnh tag `binding`/`form`/`uri`/`url` ở `libs/invoiceapi`, `libs/productapi`, `libs/listquery` (không xóa tag nào, service vẫn bind bằng Gin).
- `libs/openapi.Register` chỉ phục vụ trang Swagger UI (một spec, không dropdown). Xóa `openapi.yaml` và `invoice.openapi.yaml`.
- `app.go`: `humaConfig` (`CreateHooks=nil`, `AllowAdditionalPropertiesByDefault=true`, `Servers=/api`), bỏ `RegisterValidators` và `Errors()` ở bff.

## Quyết định

- Chỉ bff dùng huma; invoice và product giữ Gin + `Bind[T]`. Không cần 20r vì không còn spec viết tay.
- `price`, `unitPrice`, `vatRate` không bắt buộc (thiếu = 0), như trước.
- `errors[]` giữ contract cũ: `field` bỏ tiền tố `body.`/`query.`/`path.`, `rule` mã ngắn, thêm `message`. Message không map được thì giữ nguyên message huma (ví dụ `invalid boolean`).
- Huma không có message tùy chỉnh theo field (đã kiểm v2.41.0). Chọn mức A: message mặc định theo rule. Mức B (tag `errmsg` + reflection) bị bỏ.
- Chuỗi rỗng báo rule theo định dạng (`notblank`/`email`/`uuid`) thay vì `required` như Gin cũ: chấp nhận.
- Health probe `/health/*` không còn trong spec bff; bỏ dropdown bff | invoice.
- Ghi đè hai biến package của huma là global state, ngoại lệ có comment.

## Pitfall

- `UseHuma()` phải chạy trước `huma.Register` đầu tiên, nếu không spec giữ `ErrorModel` mặc định.
- `huma.DefaultConfig` thêm `$schema` vào body (`CreateHooks`): đặt `nil`.
- Bảng map theo chuỗi message huma: nâng version huma phải kiểm lại.
- Coder chạy nhầm `git reset -q` (chỉ bỏ staging hai file yaml đã xóa, không mất gì).

## Test (skip until commit 53)

Không có.

## Quan sát

`make run-all`, rồi:

- `GET /api/openapi.yaml`: `openapi: 3.1.0`, `servers: /api`, 10 operation.
- `GET /api/docs`: trang Swagger của bff.
- `GET /api/invoices/abc` → 400 `errors:[{field:"id",rule:"mongodb",message:...}]`; `?page=0` → 400; `DELETE ...?hard=abc` → 400.
- Body > 1 MiB → 413; POST đúng → 201; DELETE → 204.
- `DOCS_ENABLED=false`: `/api/openapi.yaml` và `/api/docs` → 404.

## Câu hỏi trong buổi

- Huma có message tùy chỉnh kiểu zod không? Không: xem mục "Commit 20q" trong [docs/go/04-web-layer.md](../go/04-web-layer.md).
