# Commit 18f — RequestLog và Recover thành Gin middleware (gộp 18g)

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — Web layer, mục Commit 18f](../go/04-web-layer.md)

## Mục tiêu

Đưa nốt `RequestLog` và `Recover` vào Gin, để không còn gì bọc ngoài engine. Response helper nhận `*gin.Context`. Gộp 18f và 18g theo quyết định của bạn, vì tách ra thì request panic mất dòng log giữa hai commit.

## Đã làm

- `libs/middlewares/requestlog.go`: `RequestLog(logger)` trả `gin.HandlerFunc`; đọc `c.Writer.Status()` và `Size()`; xóa `statusRecorder`.
- `libs/filters/recover.go`: `Recover(logger)` tự viết, nếu header đã gửi (`c.Writer.Written()`) thì không ghi 500 lần hai.
- `libs/middlewares/processid.go`: xóa cầu nối `ProcessIDFor` (mọi thứ đã nằm trong engine).
- `libs/filters/errors.go`, `libs/dto/response.go`: `WriteError(c, ...)` và `WriteJSON(c, ...)` nhận `*gin.Context`. `filters.Write(w, r, ...)` giữ dạng net/http cho `ErrorHandler` của proxy.
- `libs/config/config.go`: `Base.GinMode()` (`debug` khi `LOG_LEVEL=debug`, còn lại `release`).
- `app.go` của bff và invoice: `gin.SetMode`, `engine.Use(ProcessID, RequestLog, Recover)`, `return engine`.

## Quyết định

- Thứ tự `ProcessID → RequestLog → Recover`: `Recover` ở trong cùng nên panic thành 500 rồi `RequestLog` vẫn log (status 500).
- Tự viết `Recover`, không dùng `gin.Recovery`: nó nuốt `http.ErrAbortHandler` mà `ReverseProxy` cố ý ném.
- Middleware viết dạng struct + method, trả method value (không lồng hàm), theo rule mới trong `coding.md`.
- Bỏ qua: `gin.Logger()` (không có `process_id`, format khác).

## Pitfall

- `recover()` chỉ hoạt động khi được gọi trực tiếp từ hàm bị `defer`: `defer rc.handlePanic(c)`.
- `c.Writer.Size()` là `-1` khi chưa ghi gì, nên dùng `max(..., 0)`.
- Khi proxy ném `ErrAbortHandler`, `Recover` ném lại nên request đó không có dòng `http request` (hiếm).

## Số dòng trước và sau

| File | Trước | Sau |
| --- | --- | --- |
| `services/bff/internal/app/app.go` | 69 | 66 |
| `services/invoice/internal/app/app.go` | 36 | 33 |
| `libs/middlewares/requestlog.go` | 70 | 45 |
| `libs/filters/recover.go` | 45 | 50 |

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues).

## Quan sát

Đã chạy thật (có route `/panic` tạm, đã xóa): `GET /panic` trả 500 với body `{"message":"internal server error","statusCode":500,"processId":"..."}`, log có dòng `panic` kèm stack và dòng `http request status=500 level=ERROR`. Các route 200/404/proxy giữ nguyên, `process_id` đi từ bff sang invoice.

## Câu hỏi trong buổi

- `bytes` trong log là gì và bao nhiêu thì cần tối ưu: [go/04, Q: Field bytes](../go/04-web-layer.md).
