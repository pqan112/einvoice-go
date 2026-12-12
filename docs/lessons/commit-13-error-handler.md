# Commit 13 — Error handler và handler logging

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — mục "Commit 13: error handler + recover"](../go/04-web-layer.md)

## Mục tiêu

Mọi lỗi trả về cùng một khuôn JSON và một panic không làm đứt kết nối. Bản NestJS `78e85b1` có `AllExceptionFilter` và `ExceptionInterceptor`; Go không có exception nên dùng sentinel error + middleware `Recover`.

## Đã làm

- `libs/apperr/apperr.go`: 3 sentinel `ErrNotFound` (404), `ErrConflict` (409), `ErrInvalid` (400), không import `net/http`.
- `libs/filters/errors.go`: `Write`, `WriteError` (đổi lỗi thành status bằng `errors.Is`), body dạng `dto.Response` của NestJS: `{message, statusCode, processId}`.
- `libs/filters/recover.go`: `Recover(logger)` bắt panic, log Error kèm stack, trả 500; panic `http.ErrAbortHandler` được ném lại cho `ReverseProxy`.
- `libs/middlewares/requestlog.go`: mức log theo status (5xx Error, 4xx Warn, còn lại Info).
- Hai `app.go`: thứ tự `ProcessID → RequestLog → Recover → mux`.
- bff proxy `ErrorHandler` trả 502 qua `filters.Write` (nơi đầu tiên dùng).

## Quyết định

- Body lỗi theo NestJS, không dùng RFC 9457 problem+json (user chọn): thành công và lỗi cùng một shape. Đã sửa `coding.md` cho khớp.
- `libs/filters` tách riêng: `dto` đã import `middlewares`, đặt `Recover` trong `middlewares` gọi `dto` sẽ vòng import.
- 5xx không lộ nguyên nhân: client nhận "internal server error", nguyên nhân chỉ ở log.
- `Recover` nằm trong `RequestLog` để request panic vẫn có process ID và một dòng log status 500.
- Không làm middleware đo thời gian riêng: `RequestLog` đã log `duration`.
- Input sai trả 400 (không phải 422 như zod pipe của NestJS).
- Gỡ toàn bộ Jev/laya khỏi `.claude/` (hook hay timeout vì model nạp lại mất ~15s, lớn hơn timeout 10–12s).

## Pitfall

- `ReverseProxy` dùng panic `http.ErrAbortHandler` có chủ ý; `Recover` phải ném lại, không nuốt.
- Nếu handler đã ghi header rồi mới panic, header 500 bị bỏ qua (`superfluous WriteHeader`). Ghi chú `shortcut` trong code.

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues).

## Quan sát

- Tắt invoice, `curl -i localhost:8080/api/invoices` → 502, body `{"message":"upstream service unavailable","statusCode":502,"processId":"..."}`; `processId` trùng header `X-Process-Id`; log có "proxy error" và "http request" mức ERROR.
- Panic: coder đã thử bằng route tạm (đã xoá): 500, một dòng log `panic` kèm stack, server vẫn phục vụ.

## Câu hỏi trong buổi

Không có.
