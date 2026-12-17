# Commit 24 — Lỗi transport của downstream thành 502/504

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/05-http-client.md](../go/05-http-client.md) (mục "Commit 24" và các thuật ngữ mới ở đầu file).

## Mục tiêu

Typed client của bff khi invoice chết hoặc chậm đang trả 500, còn route proxy cùng tình huống trả 502. Commit này làm hai đường nhất quán: timeout thành 504, lỗi kết nối thành 502. Phần "map 4xx của upstream sang domain error" đã xong từ commit 20n/22.

## Đã làm

- `libs/apperr`: thêm `ErrUnavailable` (502) và `ErrTimeout` (504).
- `libs/httpclient/do.go` `send`: khi `client.Do` lỗi, phân loại theo thứ tự `context.Canceled` (wrap thường), `net.Error.Timeout()` (`ErrTimeout`), còn lại (`ErrUnavailable`). Dùng hai `%w` để giữ lỗi gốc trong chain.
- `libs/filters`: `statusOf` map hai sentinel mới. Message cố định `TooLargeMessage`, `UnavailableMessage`, `TimeoutMessage` gom trong map `fixedMessages`, dùng chung cho Gin (`writeError`) và huma (`newHandlerError`).
- bff proxy `invoice.go`: thay literal bằng const của filters.
- `docs/go/05-http-client.md`: thuật ngữ 502/504, `net.Error.Timeout()`, multiple `%w`, RFC 9457.

## Quyết định

- Giữ envelope `{message, statusCode, processId}`, không dùng problem+json (RFC 9457 mục 4: không thay format lỗi riêng đã có). Tên commit đổi thành `map downstream failures to 502/504`.
- Message cố định, không đưa `dial tcp ...` ra client. Không log thêm ở filters vì `logging.go` đã log `outbound http call failed` một lần.
- Upstream trả 5xx hợp lệ vẫn thành 500. `checkProducts` của invoice giữ nguyên (product chết thì invoice 500). Không chuyển tiếp `errors[]` của upstream. Bạn chọn theo plan.
- Bỏ qua: sentinel `httpclient.ErrUpstream` (filters phải import httpclient), kiểu lỗi mang status tự do (chưa có caller).

## Pitfall

- Kiểm `context.Canceled` trước `net.Error`: `*url.Error` bọc nó nên nếu không sẽ thành 502.
- Coder chạy chương trình scratch: `Timeout()` đúng cho dial timeout và `Client.Timeout`, sai cho connection refused (thành 502 như plan).

## Test (skip until commit 53)

Không có. `make check` xanh.

## Quan sát

Chưa chạy live (không có Docker). Khi chạy `make up` + `make run-all`:

- Dừng invoice, `GET /api/invoices/<24-hex>` → 502 `"upstream service unavailable"`, log có một dòng `outbound http call failed`.
- Chạy bff với `INVOICE_URL=http://10.255.255.1:8080` → 504 `"upstream service timeout"` sau khoảng 2s.
- Invoice chạy: id lạ vẫn 404, `GET /api/invoices/abc` vẫn 400. Route proxy với invoice dừng vẫn 502.

## Câu hỏi trong buổi

Không có.
