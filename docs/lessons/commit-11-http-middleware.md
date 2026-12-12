# Commit 11 — HTTP middleware: process ID và request log

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — mục "Commit 11: middleware"](../go/04-web-layer.md)

## Mục tiêu

Mỗi request có một process ID đi suốt cuộc gọi (bff → invoice) và đúng một dòng log. Bản NestJS `803368e` làm bằng `LoggerMiddleware` (class) + `forRoutes('*')`; bản Go dùng hàm `func(http.Handler) http.Handler`.

## Đã làm

- `libs/httpx/processid.go`: middleware `ProcessID`, hằng `ProcessIDHeader` (`X-Process-Id`), key context private `ctxKey`, getter `ProcessIDFrom(ctx)`. Dùng lại ID đến nếu là UUID hợp lệ, không thì sinh UUIDv7 bằng package chuẩn `uuid` của Go 1.27.4.
- `libs/httpx/requestlog.go`: `statusRecorder` (nhớ status, số byte, có `Unwrap`) và `RequestLog(logger)`: một dòng `http request` gồm `process_id`, `method`, `path`, `status`, `bytes`, `duration`.
- Hai `main.go`: bọc từng bước: `handler := logMiddleware(mux)` rồi `handler = httpx.ProcessID(handler)`.
- `services/bff/internal/proxy/proxy.go`: `Rewrite` gắn ID của bff vào request sang invoice; `ModifyResponse` xóa bản copy header từ invoice để response chỉ có một `X-Process-Id`.
- Không thêm dependency, không đổi `openapi.yaml`.

## Quyết định

- Đặt ở `libs/httpx` vì hai service cùng dùng. Loại: mỗi service một bản; chia `utils`/`constants` như NestJS.
- Hai middleware tách riêng, lồng tay (không có helper `Chain`): ProcessID ngoài cùng để log thấy ID.
- Một dòng log ở cuối (có status), không log body, không log query. NestJS log hai dòng và log body.
- Process ID đi suốt các service (bạn chọn): tái dùng header hợp lệ. Chỉ chấp nhận UUID parse được, lưu dạng chuẩn. Đánh đổi: client vẫn chọn được một UUID hợp lệ; chấp nhận vì đây là correlation ID, không phải danh tính. Có thể siết sau: bff luôn tự sinh.
- Health probe log ở mức Info như mọi route (mặc định).
- Chưa ghi `X-Process-Id` vào `openapi.yaml` (chờ commit 12).
- Tự viết `statusRecorder` ~20 dòng, không dùng `httpsnoop`.

## Pitfall

- Header phải set trước khi `next` ghi response (sau lần ghi đầu, header bị đóng băng).
- `ReverseProxy` copy header của upstream bằng Add: không xử lý thì response của bff có `X-Process-Id` hai lần. Sửa bằng `ModifyResponse`.
- Phải có `Unwrap` trên writer bọc, không thì `ReverseProxy` không Flush được qua nó.
- Đường import của package chuẩn là `"uuid"` (không phải `crypto/uuid`).

## Test (skip until commit 53)

Không có test Go. Coder chạy thật trên 18080/18081: một header `X-Process-Id` khớp với `process_id` ở cả log bff và log invoice; `not-a-uuid` bị thay bằng ID mới; UUID hợp lệ được dùng lại; invoice dừng thì 502 vẫn log đúng ID; `/api/docs` vẫn 200.

## Quan sát

```text
curl -i http://localhost:8080/api/invoices
```

Xem header `X-Process-Id` trong response, rồi tìm cùng ID trong log của bff và invoice. Thử thêm `-H 'X-Process-Id: not-a-uuid'` (nhận ID mới).

## Câu hỏi trong buổi

- Process ID nên đi suốt cuộc gọi qua các service (quyết định ở trên).
- Go có vòng đời như NestJS (middleware, guard, interceptor) không, và làm sao chắc middleware chạy trước: [go/04 — "Go có vòng đời request như NestJS"](../go/04-web-layer.md).
