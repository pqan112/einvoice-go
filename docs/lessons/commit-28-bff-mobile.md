# Commit 28 — bff-mobile

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/04-web-layer.md](../go/04-web-layer.md) (mục "Commit 28: BFF theo từng client").

## Mục tiêu

Thêm BFF thứ hai cho client mobile. Mỗi loại client có backend riêng, trả đúng field client cần. Bản NestJS (a620fb5) tạo `apps/bff-mobile` với `GET /product` bỏ `description`.

## Đã làm

- `services/bff-mobile` (:8085): cùng cách nối dây với `services/bff` (middleware, huma, graceful shutdown), chỉ có module `product` và `docs`.
- `GET /api/products` gọi product qua `libs/productapi`, giữ `listquery` (phân trang, tìm kiếm, sắp xếp), map `Product` → `MobileProduct`.
- `MobileProduct` chỉ có `id, name, sku, unit, price, vatRate`. Bỏ `description`, `createdAt`, `updatedAt`. Struct không có field nên JSON và spec OpenAPI đều không có.
- Swagger riêng: `/api/docs`, `/api/openapi.yaml`.
- Makefile: `run-bff-mobile`, cổng 8085 trong `PORTS` (`make kill`), `bins`. `run-all.ps1` `-j6`. `color-go.ps1` nhánh `bff-mobile` đặt trước `bff`.

## Quyết định

- Service riêng, không phải route group trong bff: mỗi client một binary, một spec, một chu kỳ release.
- Giữ `listquery`, không trả mảng thẳng: trả mảng không giới hạn cần thêm endpoint "list all" ở product.
- Copy bootstrap của bff, không tách `libs/bootstrap`: mọi service đã có `main.go` riêng, tách là refactor ngoài phạm vi.
- `MobileProduct` nằm trong bff-mobile, không ở `libs/` (chỉ một nơi dùng).
- Chỉ `GET /products`. Chưa có auth (commit 30–33).
- Quy ước từ nay: commit nào thêm/đổi route ở bff thì cũng cập nhật bff-mobile (bản rút gọn field, có Swagger). NestJS làm vội nên thiếu.

## Pitfall

- Pattern `service=bff` trong `color-go.ps1` cũng khớp `service=bff-mobile`: nhánh `bff-mobile` phải đứng trước.
- `.env` bị gitignore; `APP_NAME` bắt buộc, thiếu thì service không chạy. Copy từ `.env.example`.

## Test (skip until commit 53)

Chưa có unit test. `make check` xanh (0 issues); chưa chạy live.

## Quan sát

Sau `make up`, `make run-product`, `make run-bff-mobile`:
- `GET :8085/api/products?limit=2` → 200, không item nào có `description`, `createdAt`, `updatedAt`.
- `GET :8080/api/products` (bff) vẫn có `description`.
- `GET :8085/api/docs` chỉ có `GET /products`, schema `MobileProduct` không có `description`.
- `GET :8085/api/invoices` → 404 envelope.
- `make kill` dừng cả cổng 8085.

## Câu hỏi trong buổi

- Không có câu hỏi kiến thức; các quyết định phạm vi ở mục Quyết định.
