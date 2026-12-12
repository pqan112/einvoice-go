# 05 — HTTP client (typed client giữa các service)

## Thuật ngữ (đọc trước)

- **Typed client**: một struct Go bọc việc gọi HTTP của service khác thành hàm có kiểu (`GetInvoice(ctx, id) (Invoice, error)`), nơi gọi không tự dựng request. Giống một "SDK nhỏ" cho invoice.
- **`http.Client` / `Transport`**: `Client` gửi request và giữ `Timeout`; `Transport` lo kết nối thật (pool, TLS). `http.DefaultClient` không có timeout nên không dùng.
- **`context` cancellation**: `ctx` truyền vào `NewRequestWithContext`; khi client ngắt kết nối hoặc hết hạn, request đang bay bị huỷ.
- **`url.PathEscape`**: mã hoá một đoạn path (`a/b` thành `a%2Fb`) để id chứa `/` không bị tách thành 2 segment.
- **Pattern precedence (ServeMux)**: pattern cụ thể hơn thắng. `GET /api/invoices/{id}` thắng prefix `/api/invoices/`.

## What I learned

- (commit 14) bff gọi invoice qua `libs/invoiceapi`, chỉ dùng `net/http`.
- Mỗi hop một envelope: client decode `dto.Response[Invoice]`, trả `.Data`; bff bọc lại với processId của bff.
- Lỗi upstream (down, non-200) đều thành 500 chung ở route typed; proxy vẫn trả 502.

## So sánh với bản NestJS

- `D:\workspace\einvoice\apps\bff\src\app\app.controller.ts` + `app.module.ts` (ClientsModule TCP 3301): `ClientProxy.send('get_invoice', 1)`. Go: HTTP + `invoiceapi.Client`.
- `apps\api\src\main.ts` (connectMicroservice) + `app.controller.ts` (`@MessagePattern('get_invoice')`): Go: route `GET /invoices/{id}` trong `services/invoice/internal/app/modules/invoice/invoice.go`.

## Core concept

Gọi service nội bộ đồng bộ, CRUD đơn giản = typed client trên `net/http` (xem [architecture](../../.claude/rules/architecture.md)).

## Architecture

```text
GET /api/invoices/42 -> bff (invoiceapi.Client) -> GET /invoices/42 -> invoice
```

## Implementation

- `libs/invoiceapi/invoiceapi.go`: `Invoice`, `Client`, `New(baseURL, httpClient)`, `GetInvoice`.
- `services/bff/internal/app/modules/invoice/handler.go`: handler mỏng, lỗi qua `filters.WriteError`.
- `services/bff/internal/app/app.go`: `http.Client{Timeout: 5s}` (tạm, commit 15 chuyển sang `libs/httpclient`).

## Important code

```go
u := c.baseURL.JoinPath("invoices", url.PathEscape(id))
req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
```

Kết quả chạy thật:

```text
$ curl localhost:8081/invoices/42
{"message":"OK","statusCode":200,"processId":"01a269d5-ecbc-...","data":{"id":"42","data":"Invoice data: 42"}}
$ curl localhost:8080/api/invoices/42      # processId của bff, khác invoice (đến commit 17)
{"message":"OK","statusCode":200,"processId":"01a269d5-ecfe-...","data":{"id":"42","data":"Invoice data: 42"}}
$ curl localhost:8080/api/invoices/a%2Fb   # id "a/b", một segment
{"message":"OK",...,"data":{"id":"a/b","data":"Invoice data: a/b"}}
# invoice tắt:
$ curl localhost:8080/api/invoices/42      -> 500 {"message":"internal server error",...}
$ curl localhost:8080/api/invoices         -> 502 (qua proxy)
```

## Common mistakes

- Dùng `http.DefaultClient` (không timeout); quên `resp.Body.Close()`; nối chuỗi path không escape.

## Interview questions

- Vì sao inject `*http.Client` thay vì tự tạo trong client?
- Pattern nào thắng khi `GET /a/{id}` và `/a/` cùng khớp?

## Things I should remember

- Một envelope mỗi hop; processId chưa truyền xuyên service (commit 17).

## Exercises

- Thêm map 404 của invoice thành `apperr.ErrNotFound` trong `GetInvoice`.
