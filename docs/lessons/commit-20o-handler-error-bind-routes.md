# Commit 20o — refactor/gin: HandlerFunc returning error, Bind[T], routes.go per module

- **Commit:** (chờ commit)
- **Kiến thức:** [04-web-layer.md](../go/04-web-layer.md) (Commit 20o)

## Mục tiêu

Hết `_ = c.Error(err); return` ở mỗi nhánh lỗi và hết `if !filters.BindX(c, &v) { return }`. Mỗi module có một `routes.go` liệt kê mọi method, path, handler.

## Đã làm

- `libs/filters/handler.go` (mới): `HandlerFunc func(*gin.Context) error`, `Wrap` (chỉ gọi `c.Error(err)`), `Bind[T any](bind func(any) error) (T, error)`.
- `libs/filters/errors.go`: xoá `BindJSON`, `BindURI`, `BindQuery`, `recordBindError`. Giữ `toBindError`, `Errors()` vẫn là nơi duy nhất ghi envelope lỗi (đường lỗi của 20g).
- invoice service: `controller.go` 5 method trả `error`; `routes.go` (mới) nhận `Register` từ `invoice.go`, có hằng path.
- bff: `controller.go` 5 closure factory unexported trả `filters.HandlerFunc`; `routes.go` (mới) có `Register(r, client)`; `app.go` gộp 5 dòng route thành một lời gọi.
- Hành vi không đổi: status code, envelope, `errors:[{field,rule}]`, 413, 204 không body.

## Quyết định

- Một `Bind[T]` nhận method value (`c.ShouldBindJSON`, `c.ShouldBindQuery`, `c.ShouldBindUri`), không viết ba hàm: `binding.Uri` có interface khác `binding.JSON`/`Query`, nên một hàm nhận `func(any) error` gọn nhất.
- bff giữ closure factory, không đổi sang struct `Controller` (diff lớn, spec không đòi). Closure vẫn test được: gọi factory với client trỏ vào `httptest.Server`.
- Comment `Bind[T]` chỉ ở lần dùng đầu mỗi file, không mọi dòng (reviewer đòi mọi dòng, bác vì nhiễu).
- Middleware toàn cục ở lại `app.go`; `modules/docs` không đụng; consumers/producers sang 20p.

## Pitfall

- Truyền `c.ShouldBindUri`, không gọi `c.ShouldBindUri()`; và phải ghi type argument tường minh: `filters.Bind[invoiceapi.IDParam](...)`.
- Nhánh thành công phải `return nil`.
- Reviewer vòng 1 bắt: diff đã xoá comment `Closure: keeps client` có sẵn. Không xoá comment cũ khi không được yêu cầu.

## Test (skip until commit 53)

Không có. Sau này test `Wrap`, `Bind[T]` bằng `httptest`.

## Quan sát

Chưa chạy live. Thử `make run-all`: `POST /api/invoices` với `{}` → 400 có `errors`; `GET /api/invoices/abc` → 400; id lạ → 404; DELETE → 204 không body; body > 1 MiB → 413. Giống hệt trước 20o.

## Câu hỏi trong buổi

- Closure factory có hỗ trợ unit test không? → có, xem [04-web-layer.md](../go/04-web-layer.md) mục Commit 20o.
