# Commit 14 — Typed client: bff gọi invoice

- **Commit:** (chờ commit)
- **Kiến thức:** [go/05 — HTTP client](../go/05-http-client.md)

## Mục tiêu

Lần gọi nội bộ thật đầu tiên: bff `GET /api/invoices/{id}` gọi invoice `GET /invoices/{id}` qua một client có kiểu. Bản NestJS `ef3130c` dùng `ClientProxy.send('get_invoice', ...)` qua TCP transport; Go dùng HTTP thường.

## Đã làm

- `libs/invoiceapi/invoiceapi.go`: `Invoice{ID, Data}`, `Client`, `New(baseURL, httpClient)`, `GetInvoice(ctx, id)`.
- invoice: module `GET /invoices/{id}` trả stub `Invoice data: <id>`.
- bff: handler `GetInvoice`, route `GET /api/invoices/{id}`, `http.Client{Timeout: 5s}`.
- Hai `openapi.yaml` thêm `GET /invoices/{id}` (bff ghi `/api/invoices/{id}`).

## Quyết định

- `libs/invoiceapi` (không `invoice-api`, không `invoice_api`): thư mục trùng tên package theo quy ước Go. Đã sửa `commit-specs.md`.
- Client nhận `*http.Client` từ ngoài để commit 15 thay bằng `libs/httpclient` mà không sửa client.
- Mỗi chặng một envelope: client lấy `.Data`, bff bọc lại bằng processId của bff.
- Route thật `GET /api/invoices/{id}` thay vì đường dẫn demo; GET theo id không còn qua proxy.
- Invoice tắt: route này trả 500, proxy trả 502. Chấp nhận tạm, map lỗi để sau.
- Không dùng interface cho client (một implementation, chưa có test).

## Pitfall

- `PathValue` decode `%2F` thành `/`; thiếu `url.PathEscape` thì id `a/b` thành hai đoạn đường dẫn.
- Spec OpenAPI của bff phải ghi `/api/invoices/{id}` vì bff không có `servers:` (reviewer bắt được).
- `make kill` lỗi PowerShell ParserError (`scripts/kill-ports.ps1`), chưa sửa, ngoài phạm vi commit này.
- Đến commit 17, log bff và invoice vẫn có hai processId khác nhau.

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues).

## Quan sát

- `curl localhost:8080/api/invoices/42` → 200, `data: {id:"42", data:"Invoice data: 42"}`.
- `curl localhost:8080/api/invoices/a%2Fb` → 200, id `a/b`.
- Tắt invoice: `/api/invoices/42` → 500, `/api/invoices` → 502.

## Câu hỏi trong buổi

- Tên thư mục lib: gạch ngang, gạch dưới hay viết liền? Chọn viết liền theo quy ước Go.
