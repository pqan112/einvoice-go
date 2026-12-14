# Commit 20g — Một đường lỗi duy nhất, validation chặt hơn

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/04-web-layer.md](../go/04-web-layer.md) (mục Commit 20g: `c.Error`, error middleware, `MaxBytesReader`, validator `notblank`)

## Mục tiêu

Mọi lỗi của handler (invoice + bff) ra client qua MỘT middleware. Lỗi validate cho client biết field nào sai và luật nào. Body quá lớn bị chặn.

## Đã làm

- `libs/filters/errors.go`: `Errors()` middleware, `writeError` (không export), `BindJSON`/`BindQuery`, `ValidationError` (`{field, rule}`), `NoRoute`, `RegisterValidators` (`notblank` + tên field theo tag `json`/`form`), `statusOf` thêm 413.
- `libs/middlewares/bodylimit.go` (mới): `BodyLimit(n)` bằng `http.MaxBytesReader`, 1 MiB.
- Hai `app.go` (invoice, bff): thứ tự middleware `ProcessID, RequestLog, Recover, Errors, BodyLimit`, đăng ký validator, `NoRoute` trả envelope. `app.New` của bff giờ trả `error`, `main.go` xử lý.
- Hai controller: `_ = c.Error(err)` và helper bind thay cho 12 chỗ `filters.WriteError` và 8 khối bind 4 dòng.
- bff proxy `ErrorHandler`: `*http.MaxBytesError` thành 413 thay vì 502.
- `libs/invoiceapi/request.go`: `productId` `required,uuid`; name/item name max 200, address 500, email 254, `notblank`.
- OpenAPI của bff và invoice: `format: uuid`, min/maxLength, response 413, `ErrorResponse.errors`.

## Quyết định

- **Bỏ phần đã xong ở 20i:** bỏ logger param và dọn `logger.Error` (grep xác nhận chỉ còn ở chỗ được phép). Binding tag đã dùng khắp nơi.
- **`c.Error` + middleware**, không giữ `WriteError` từng handler: không ai bỏ quên hoặc bỏ qua được đường lỗi. Chưa làm `HandlerFunc` trả error (để 20o).
- **`Errors` nằm trong `RequestLog`:** log thấy status cuối. Panic đi xuyên qua `Errors` tới `Recover`.
- **Mảng `errors:[{field,rule}]` (bạn chọn):** client biết field nào, luật nào. Lỗi 400 khác (JSON sai cú pháp, ObjectID sai) giữ `message` thường.
- **NoRoute 404 trả envelope (bạn chọn)** ở cả hai service.
- **Giới hạn (bạn chọn mặc định):** name 200, address 500, email 254, item name 200, body 1 MiB.
- **413 có message cố định** `request body too large`, không lộ text lỗi của Go (reviewer bắt được).
- **`BodyLimit` tự viết** bằng std, bỏ `gin-contrib/size` (thêm dependency cho 5 dòng). Không thêm dependency nào.

## Pitfall

- `required` cho qua `"   "`: cần `notblank` (validator `non-standard/validators`, cùng module).
- Tag của validator được cache ở lần bind đầu, nên `RegisterValidators` phải chạy trước route.
- `c.Error(nil)` panic; `_ = c.Error(err)` vì kết quả trả về là `*gin.Error`.
- Quên comment cho chỗ "magic" (`Error()` pointer receiver, `%w`): reviewer bắt, đã thêm.

## Test (skip until commit 53)

Chưa có test. `make check` xanh.

## Quan sát

Chưa chạy live. Sau `make up` và `make run-all`, qua bff `:8080/api/invoices`:

- POST `client.name: "   "` -> 400, `errors:[{"field":"client.name","rule":"notblank"}]`.
- POST `productId: "abc"` -> 400, `rule: uuid`; xem tên field của item (`items[0].productId`).
- POST body > 1 MiB -> 413 envelope có `processId`.
- GET `/api/route-khong-co` -> 404 envelope.
- 5xx chỉ log một lần.

## Câu hỏi trong buổi

- Không có câu hỏi kiến thức; có 3 quyết định (giới hạn độ dài, 404 envelope, mảng `errors`), ghi ở mục Quyết định.
