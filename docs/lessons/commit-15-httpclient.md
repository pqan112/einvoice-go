# Commit 15 — Shared HTTP client config

- **Commit:** (chờ commit)
- **Kiến thức:** [go/05 — HTTP client](../go/05-http-client.md)

## Mục tiêu

Thay `&http.Client{Timeout: 5s}` hard-code trong bff bằng `libs/httpclient`, và cho reverse proxy dùng chung Transport. Bản NestJS `9b8e9ce` có provider TCP dùng chung.

## Đã làm

- `libs/httpclient/httpclient.go`: `Config` (`HTTP_CLIENT_TIMEOUT`, `HTTP_CLIENT_DIAL_TIMEOUT`, `HTTP_CLIENT_MAX_IDLE_CONNS_PER_HOST`) và `New(cfg)`.
- bff config thêm field `HTTPClient`; `.env.example` thêm 3 biến.
- `app.New` tạo client một lần; `invoiceapi.New` nhận client, `invoice.New` nhận `client.Transport`.

## Quyết định

- Chỉ timeout + transport, không registry base URL (`INVOICE_URL` ở config từng service).
- Proxy dùng chung Transport, không dùng `Client.Timeout` (sẽ cắt body dạng stream).
- Clone `http.DefaultTransport` để giữ proxy env, HTTP/2, TLS timeout.
- Không thêm dependency.

## Pitfall

- `Client.Timeout` tính cả lúc đọc body; chỉ hợp cho call ngắn như typed client.

## Test (skip until commit 53)

Chưa có test. `make check` pass.

## Quan sát

- `curl localhost:18080/api/invoices/x` (typed client) và `/api/invoices` (proxy) vẫn chạy.

## Câu hỏi trong buổi

(chưa có)
