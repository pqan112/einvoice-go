# Commit 22a — Validate `productId` qua product API

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/05-http-client.md](../go/05-http-client.md) (mục "Commit 22a"), [docs/go/07-postgres-sqlc.md](../go/07-postgres-sqlc.md) (mục `= ANY($1::uuid[])`)

## Mục tiêu

`POST /invoices` và `PUT /invoices/:id` từ chối item có `productId` không tồn tại (hoặc đã xóa mềm) trong product service, trả 400 nêu rõ `items[i].productId`. NestJS không có bước này.

## Đã làm

- Product: query sqlc `ListProductsByIDs` (`id = ANY($1::uuid[]) AND deleted_at IS NULL`), `FindByIDs` (repo), `Lookup` (service), `lookup` (controller), route `POST /products/lookup` body `{"ids":[...]}` (`min=1,max=100,dive,uuid`).
- `libs/productapi`: `LookupRequest`, `GetProducts(ctx, ids)`.
- Invoice: `PRODUCT_URL` + `HTTPClient` trong config và `.env.example`; `infra.Infra.Products`; `main.go` dựng client như bff; `service.go` có interface `productReader` (1 method), `checkProducts` (dedupe, một cuộc gọi, so id trả về), gọi ở `Create` và `Edit`; xóa `TODO(commit 22a)`.

## Quyết định

- Sync + **batch endpoint** (bạn chọn), không N call, không `errgroup`. Sau này chuyển sang saga (commit 52).
- `POST /products/lookup`, không `GET ?ids=`: GET dùng chung route list (có `limit` mặc định cắt kết quả), 100 uuid dài ~3.7 KB, POST cho 400 `ids[i]` qua `filters.Bind`.
- Lookup chỉ trả sản phẩm tìm thấy; invoice tự tính id thiếu.
- `name`/`unitPrice`/`vatRate` vẫn lấy từ client (như NestJS, không đổi contract).
- Không tồn tại → 400 (`ErrInvalid`) có chỉ số item trong message; product sập → 500 (`shortcut:` thêm `ErrUnavailable` → 503 sau).
- Bỏ qua: 422, `errors[]` entry `exists` (thêm code), copy name/price từ product (đổi contract, `VATRate` int32 vs int64).

## Pitfall

- Không `%w` lỗi upstream: `httpclient.mapError` đổi 404 → `ErrNotFound`, `filters` kiểm NotFound trước nên invoice trả 404 vì sai `PRODUCT_URL`. Dùng `%v` (+ `//nolint:errorlint`). Reviewer bắt lỗi này ở vòng 1 (cả plan cũng sai).
- Product trả uuid chữ thường, binding `uuid` của invoice nhận chữ hoa: lowercase hai phía khi so.
- `Edit` trên invoice không ở `created` vẫn gọi product trước khi repo trả 409 (tốn một call, kết quả đúng).
- bff chuyển message 400 của invoice dạng text, không có `errors[]`.

## Test (skip until commit 53)

Chưa viết test.

## Quan sát

Chưa chạy live. `make up`, `make run-all`, rồi:
- Tạo product qua `POST /api/products`; `POST /api/invoices` với id đó → 201.
- uuid hợp lệ nhưng lạ → 400 `items[0].productId ...: product not found: invalid input`; xóa mềm product rồi POST lại → 400.
- Cùng id hai lần trong `items` → log outbound chỉ một dòng `POST /products/lookup`, cùng `process_id`.
- Id chữ hoa của product có thật → 201.
- Lookup trực tiếp: 200; `ids` rỗng, 101 id hoặc uuid sai → 400.
- Tắt product, POST invoice → 500, log `unhandled error`. `PUT` với id sai → 400.

## Câu hỏi trong buổi

- Dedupe và N+1 call là gì, microservice thường làm cách nào? [docs/go/05-http-client.md](../go/05-http-client.md) mục "Q: Dedupe và N+1 call".
