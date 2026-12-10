# Commit 10 — Trang docs của bff liệt kê mọi service

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — mục "Commit 10: docs của mọi service qua bff"](../go/04-web-layer.md)

## Mục tiêu

Trang `/api/docs` của bff có dropdown chọn spec: bff và invoice. Bản NestJS `f57f2d4` chỉ sửa lỗi `isDev` bị đảo và thêm log khởi động; phạm vi của commit này lấy từ roadmap ("bff Swagger UI lists all services").

## Đã làm

- `libs/openapi/openapi.go`: kiểu `Link{Name, URL}`, `Register(..., more ...Link)`. Trang Swagger UI dùng `urls` + `swagger-ui-standalone-preset.js` + `layout: "StandaloneLayout"`. html/template ghi danh sách `urls` thành JSON.
- `services/bff/cmd/bff/main.go`: một `invoiceProxy` dùng lại; route `GET /api/docs/invoice/openapi.yaml` proxy sang invoice `/openapi.yaml` (`http.StripPrefix`); chỉ đăng ký khi `DOCS_ENABLED=true`.
- Log khởi động `api docs available` kèm URL đầy đủ, ở cả hai service (chỉ khi docs bật):
  - invoice: `http://localhost:<PORT>/docs`
  - bff: `http://localhost:<PORT>/api/docs`
- Không thêm dependency.

## Quyết định

- Dropdown nhiều spec (`urls`), không gộp một spec: gộp cần thư viện YAML và viết lại path.
- Spec invoice đi qua bff tại `/api/docs/invoice/openapi.yaml`, không đặt dưới `/api/invoices` để không lẫn docs với route nghiệp vụ. Trình duyệt chỉ cần biết bff, không cần CORS.
- Chấp nhận giới hạn "Try it out" của spec invoice, sửa ở commit 20.
- Log URL đầy đủ để bấm mở ngay sau mỗi lần chạy.

## Pitfall

- "Try it out" trên spec invoice mở từ bff gọi về origin của bff, nên probe health đập vào bff, không vào invoice.
- Dropdown chỉ hiện khi có cả preset script và `StandaloneLayout`.
- Git Bash `$!` không phải PID Windows: kill theo PID thật từ `tasklist`.

## Test (skip until commit 53)

Không có test Go. Coder chạy thật trên 18080/18081: `/api/docs/invoice/openapi.yaml` 200 `application/yaml`; `/api/docs` có `urls` hai spec; invoice dừng thì 502; `DOCS_ENABLED=false` thì hai route docs 404, `/api/invoices` vẫn proxy; POST 405.

## Quan sát

Chạy invoice và bff, đọc log `api docs available`, mở `http://localhost:8080/api/docs` (cần internet cho CDN), đổi spec bằng dropdown.

## Câu hỏi trong buổi

(không có)
