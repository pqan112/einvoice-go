# Commit 22 — Product API (CRUD + list)

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/07-postgres-sqlc.md](../go/07-postgres-sqlc.md), [docs/go/05-http-client.md](../go/05-http-client.md)

## Mục tiêu

Product có CRUD đầy đủ và list có phân trang trong `services/product` (Postgres + sqlc), gọi từ ngoài qua bff `/api/products` bằng typed client `libs/productapi`.

## Đã làm

- `services/product/db/queries/product.sql`: `CreateProduct`, `UpdateProduct`, `SoftDeleteProduct`, `HardDeleteProduct`, `CountProducts`, `ListProducts`; `GetProduct` thêm lọc `deleted_at IS NULL`. Code sinh lại bằng `make sqlc`.
- Migration `00002_product_soft_delete.sql`: cột `deleted_at timestamptz` (NULL = chưa xóa), bỏ constraint `products_sku_key`, thay bằng unique index một phần `products_sku_active_key ... WHERE deleted_at IS NULL`.
- `services/product/internal/modules/product/`: `controller`, `service`, `repo`, `dto`, `routes`, `product.go` (cùng cấu trúc module invoice).
- `libs/productapi`: DTO, request có tag validate, `Client` (Get/List/Create/Update/Delete).
- `libs/httpclient/do.go`: `DoJSON[T]` chuyển từ `libs/invoiceapi/do.go` (giờ có hai client dùng).
- bff: `modules/product` (controller + routes), `PRODUCT_URL`, path `/api/products` trong `openapi.yaml`.
- `scripts/run-all.ps1` chạy thêm product.

## Quyết định

- Sort động bằng `CASE` trong sqlc (whitelist `createdAt|name|price`, tie-breaker `id`), không nối chuỗi SQL. Đổi lại: `ORDER BY CASE` không dùng được index (có comment `shortcut:`).
- Search `strpos(lower(col), lower(search)) > 0` trên `name` và `sku`: không cần escape `%` `_`.
- Count và page là hai query (trang quá cuối vẫn có `total`).
- `sku` unique bằng DB (lỗi `23505` thành 409), không pre-check như NestJS; `name` không unique.
- `PUT` thay toàn bộ, không PATCH. `DELETE` xóa mềm mặc định, `?hard=true` xóa cứng, cùng 204 (giống invoice 20l).
- `productId` của invoice chưa validate: hoãn sang commit 22a; `TODO(commit 22a)` trong `service.go` của invoice.
- OpenAPI vẫn viết yaml tay; huma (20q) làm ngay sau commit này để bỏ yaml tay.
- Giữ interface `productRepo`/`productService` (hơn 3 method) vì là ranh giới giữa các tầng, giống module invoice.

## Pitfall

- Param sqlc tên `q` bị sinh thành `q_` (đụng receiver): dùng `search`.
- `deleted_at` sinh ra `pgtype.Timestamptz` (override `timestamptz` chỉ áp cho cột NOT NULL); chưa dùng nên để nguyên.
- Xóa mềm một dòng đã xóa mềm trả 404.

## Test (skip until commit 53)

Chưa viết test.

## Quan sát

Chưa chạy live. Chạy `make up`, `make run-all`, rồi qua bff `:8080/api/products`:
- POST hợp lệ → 201; cùng sku lần hai → 409; thiếu name / `vatRate` 101 / `price` -1 → 400 có `errors[]`.
- `GET ?sortBy=price&sortOrder=asc&limit=2&page=2` có `meta` đúng; `sortBy=sku` → 400; `q` chứa `%` hoặc `_` không bị hiểu là wildcard.
- `/api/products/not-a-uuid` → 400; uuid lạ → 404; DELETE → 204 rồi GET → 404; sau xóa mềm tạo lại cùng sku được 201; `?hard=true` xóa hẳn.
- Route invoice qua bff vẫn chạy (sau khi chuyển `DoJSON`).

## Câu hỏi trong buổi

- Gin có hỗ trợ OpenAPI không, có cách nào đỡ viết yaml tay? Gin không tự sinh; có swaggo, huma, oapi-codegen. Chọn huma ở commit 20q (làm sau commit này).
