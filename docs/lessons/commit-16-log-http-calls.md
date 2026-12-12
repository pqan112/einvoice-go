# Commit 16 — Log internal HTTP calls

- **Commit:** (chờ commit)
- **Kiến thức:** [go/05 — HTTP client](../go/05-http-client.md)

## Mục tiêu

Log mỗi lời gọi HTTP đi ra của bff (typed client và reverse proxy) bằng một `http.RoundTripper` bọc Transport. Bản NestJS `a329eb4` dùng `TcpLoggingInterceptor`.

## Đã làm

- `libs/httpclient/logging.go` (mới): `loggingTransport`, một dòng log sau mỗi call: `process_id`, `method`, `host`, `path`, `duration`, `status`.
- `httpclient.New(cfg, logger)` bọc Transport; `app.go` truyền logger.

## Quyết định

- Một dòng sau khi xong (như `RequestLog`), không log Start/End như NestJS.
- Mức log: lỗi hoặc >=500 Error, >=400 Warn, còn lại Info.
- Không log query, header, body; không đọc/đóng `resp.Body`.
- Không thêm dependency. Truyền header `X-Process-Id` để commit 17.

## Pitfall

- RoundTripper không được đọc/đóng body hay sửa `req` tại chỗ.

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues).

## Quan sát

- Chạy invoice + bff, `curl localhost:8080/api/invoices/abc` (typed client) và `/api/invoices` (proxy): log bff có dòng `outbound http call`; id không tồn tại cho WARN.

## Câu hỏi trong buổi

(chưa có)
