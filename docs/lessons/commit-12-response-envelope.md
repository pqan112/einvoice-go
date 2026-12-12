# Commit 12 — Response envelope chung

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — mục "Commit 12: response envelope"](../go/04-web-layer.md)

## Mục tiêu

Mọi response thành công có cùng một khuôn JSON. Bản NestJS `8ea24ab` dùng `ResponseDto<T>` (zod) + `ZodSerializerInterceptor`; Go không có interceptor nên handler gọi một hàm helper.

## Đã làm

- `libs/httpx/response.go`: struct generic `Response[T]` (`message`, `statusCode`, `processId`, `data`) và `WriteJSON[T](w, r, status, data)`.
- `message` lấy từ `http.StatusText(status)`; `processId` lấy từ context nhờ `ProcessIDFrom` (commit 11).
- Không thêm dependency, không sửa service nào.

## Quyết định

- Chưa có endpoint dùng envelope: bff chỉ proxy, invoice chỉ có health. Handler đầu tiên dùng nó là commit 20. Loại: endpoint demo `/api/ping` (code tạm).
- Bỏ `duration` của NestJS vì `RequestLog` đã log thời gian.
- Health giữ dạng terminus, không bọc envelope. Proxy bff trả nguyên response của invoice, không bọc lần hai.
- `Data T` với `omitempty`: kiểu giá trị zero (0, "", false) cũng bị bỏ khỏi JSON. Chấp nhận lúc này; kiểu con trỏ hoặc struct thì không bị.

## Pitfall

- Header `Content-Type` phải set trước `WriteHeader`, nếu không bị bỏ qua.
- `omitempty` không bỏ struct rỗng (chỉ bỏ nil/zero của kiểu cơ bản), nên `Data` dạng struct luôn xuất hiện.

## Test (skip until commit 53)

Chưa có test. `make check` pass (build, vet, lint 0 issues).

## Quan sát

Chưa quan sát được qua HTTP vì chưa có handler dùng. Từ commit 20, gọi `POST /api/invoices` sẽ thấy envelope.

## Câu hỏi trong buổi

Không có.
