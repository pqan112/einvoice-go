# Commit 17 — Propagate process ID in the typed client

- **Commit:** (chờ commit)
- **Kiến thức:** [go/05 — HTTP client](../go/05-http-client.md)

## Mục tiêu

Typed client của bff gửi `X-Process-Id` lấy từ context, để một ID đi suốt bff → invoice. Bản NestJS `a3f1de3` chuẩn hóa request/response TCP bằng `TCPRequestDto`/`TCPResponseDto`.

## Đã làm

- `libs/httpclient/processid.go` (mới): `processIDTransport` clone request và gắn header từ `ProcessIDFrom(ctx)`.
- `libs/httpclient/httpclient.go`: `New` bọc Transport bằng `processIDTransport` bên trong `loggingTransport`.

## Quyết định

- Gắn header ở Transport, không ở từng client: mọi client sau này tự có. Loại bỏ: một dòng `Header.Set` trong `GetInvoice` (ngắn hơn nhưng lặp ở mọi client).
- Không tạo DTO request/response kiểu NestJS: header + context đã đủ; envelope response đã chung từ commit 12/14.
- Reverse proxy dùng chung Transport và đã tự gắn cùng ID trong `Rewrite`: không xung đột.

## Pitfall

- `RoundTripper` không được sửa request tại chỗ: phải `req.Clone(ctx)` rồi mới `Header.Set`.

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues).

## Quan sát

- Chạy invoice (18081) + bff (18080, `INVOICE_URL=http://localhost:18081`), `curl -i localhost:18080/api/invoices/1`: cùng một `process_id` ở dòng `outbound http call` và `http request` của bff, và dòng `http request` của invoice. Trước commit này, invoice có ID khác.

## Câu hỏi trong buổi

(chưa có)
