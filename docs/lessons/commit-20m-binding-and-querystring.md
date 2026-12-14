# Commit 20m — refactor/gin: use binding tags and go-querystring

- **Commit:** (chờ commit)
- **Kiến thức:** [04-web-layer.md](../go/04-web-layer.md) (Commit 20m), [05-http-client.md](../go/05-http-client.md) (Commit 20m)

## Mục tiêu

Hết validate và dựng query string bằng tay: path `:id` bind bằng tag, query gửi đi dựng bằng tag.

## Đã làm

- `go-querystring v1.2.0`; xoá `ListQuery.Values()`, `DeleteInvoice` dùng `query.Values(DeleteQuery{...})`.
- `invoiceapi.IDParam` + `filters.BindURI`; bff và invoice bind id trước khi xử lý. `tagName` đọc tag `uri`; tên tag là hằng `tagJSON/tagForm/tagURI`.
- `ListQuery.CreatedFrom/CreatedTo` thành `time.Time`; service dùng `optionalTime` đổi zero về nil.
- Rule mới trong `.claude/rules/coding.md`: không hardcode, không magic field/number; sửa chữ `objectid` thành `mongodb`.

## Quyết định

- Tag `mongodb` có sẵn, không viết validator `objectid` (tránh kéo `bson` vào `libs/filters`).
- Không dùng `gtefield` cho khoảng ngày: nil `CreatedFrom` làm filter "chỉ createdTo" lỗi.
- `time.Time` thay `*time.Time`: tránh gửi `0001-01-01`; `omitempty` bỏ zero time.
- `page/limit/sortOrder` không `omitempty`: 0 phải tới invoice để bị 400.
- Bỏ: giữ `Values()` (đúng boilerplate cần xoá), `gorilla/schema`, `resty` (để 20n).
- Đã đồng ý: id viết hoa bị 400; message 400 đổi thành `validation failed` + `errors`.

## Pitfall

- Go không cho hằng trong struct tag: `form:"page"` và `url:"page"` phải cùng nằm trên một struct.
- Tag `layout` bắt buộc cho thời gian, mặc định mất nanosecond.

## Test (skip until commit 53)

Không có. Đã kiểm tạm 3 điều trong scratchpad (query mặc định, `Status`, nanosecond).

## Quan sát

Chưa chạy live. Thử: `GET /api/invoices/abc` → 400 `validation failed` field `id`; `?createdTo=` → 200, log outbound không có `createdFrom=`/`0001-01-01`; `DELETE` không gửi `hard`, `?hard=true` gửi `hard=true`; `?createdFrom` lớn hơn `createdTo` vẫn 400.

## Câu hỏi trong buổi

- Có cách nào hay hơn `Values()` viết tay? → [05-http-client.md](../go/05-http-client.md) mục Commit 20m.
