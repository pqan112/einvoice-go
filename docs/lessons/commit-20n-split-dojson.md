# Commit 20n — refactor/invoiceapi: split doJSON by single responsibility

- **Commit:** (chờ commit)
- **Kiến thức:** [05-http-client.md](../go/05-http-client.md) (Commit 20n)

## Mục tiêu

`doJSON` làm 5 việc một lượt (encode, dựng request, gửi, decode, map lỗi). Tách thành các hàm nhỏ, mỗi hàm một việc, để dễ đọc và test từng phần sau này.

## Đã làm

- `libs/invoiceapi/do.go` (mới): `doJSON` chỉ nối 3 bước `buildRequest` → `(c *Client) send` → `decode[T]`; `mapError` (đổi tên từ `statusError`) và `upstreamError` chuyển sang đây.
- `encodeBody` gộp vào `buildRequest`. Const `headerContentType`, `mimeJSON`.
- `libs/invoiceapi/invoiceapi.go` chỉ còn DTO, `Client`, `New` và 5 method public (chữ ký không đổi, bff không sửa).
- Hành vi không đổi: cùng text lỗi, 200/201 thành công, 204 trả zero value, `defer` đóng body trong `doJSON`.

## Quyết định

- Tách tay, không dùng `go-resty/resty`: resty v2 không generic (`SetResult(interface{})`), vẫn phải tự decode envelope và giữ `mapError`; bớt khoảng 15 dòng nhưng thêm dependency và che các bước cần học. v3 mới ở rc.4.
- Code ở lại `libs/invoiceapi`, không chuyển sang `libs/httpclient` như spec ghi: `libs/httpclient` chỉ dựng `*http.Client`, mới có một client typed. Tách helper chung khi có `productapi` (commit 22).
- `send` nhận `ctx` đầu tiên theo luật I/O dù `req` đã mang ctx (reviewer bắt ở vòng 1).

## Pitfall

- `decode` không được đóng body: hàm nhận response (`doJSON`) đóng. Đóng sau `send` thành công, vì khi lỗi `resp` là nil.
- 201 phải vẫn là thành công (lỗi cũ ở 20l).

## Test (skip until commit 53)

Không có. Sau này test riêng `buildRequest`, `decode`, `mapError` với `*http.Response` dựng tay.

## Quan sát

Chưa chạy live. Thử `make run-all`: GET id có thật → 200; GET id lạ → 404 kèm message của invoice; POST → 201; PUT invoice đã `SENT` → 409; DELETE → 204; log vẫn một dòng `outbound http call` có `process_id`.

## Câu hỏi trong buổi

- Rule "clean, dễ đọc, dễ mở rộng" đã có chưa? → "dễ đọc" có ở `coding.md` (Readable first); "dễ mở rộng" chưa có và mâu thuẫn với luật không abstraction "for later". Chưa sửa rule.
