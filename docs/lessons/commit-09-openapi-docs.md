# Commit 09 — OpenAPI docs cho từng service

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — mục "Commit 09: OpenAPI"](../go/04-web-layer.md)

## Mục tiêu

Mỗi service tự phục vụ spec OpenAPI 3.1 và trang Swagger UI. Bản NestJS: `ae9b3e5` (`@nestjs/swagger`, chỉ bff).

## Đã làm

- `libs/openapi/openapi.go`: `Register(mux, prefix, title, spec)` thêm `GET {prefix}/openapi.yaml` và `GET {prefix}/docs` (html/template, Swagger UI `swagger-ui-dist@5.36.0` từ unpkg).
- `services/{invoice,bff}/internal/apidocs/`: `openapi.yaml` viết tay (3 health probe) + `apidocs.go` nhúng bằng `//go:embed`.
- `libs/config/config.go`: `Base.DocsEnabled` (`DOCS_ENABLED`, mặc định `true`); hai `main.go` chỉ gọi `Register` khi bật.
- `.air.toml`: `include_ext` thêm `yaml`. `.env.example` hai service thêm `DOCS_ENABLED`.
- invoice: `/openapi.yaml`, `/docs`. bff: `/api/openapi.yaml`, `/api/docs`.

## Quyết định

- Spec-first viết tay + `go:embed`, không thêm dependency Go. Bỏ: huma v2.41.0 (đổi kiểu handler, chiếm bài commit 12/13/18a), swaggo v1.16.6 (chỉ Swagger 2.0, sinh code), oapi-codegen v2.9.0 (sinh code).
- Đổi lại spec có thể lệch code; xem lại ở commit 20.
- Swagger UI qua CDN (cần internet khi xem `/docs`), không vendor file.
- Chưa có bearer JWT scheme; thêm ở commit 27 (Keycloak).
- `DOCS_ENABLED` mặc định `true`, prod tắt sau. Không copy lỗi `isDev` ngược của NestJS.
- Spec bff chưa có route proxy `/api/invoices`; commit 10 gộp spec invoice vào docs bff.

## Pitfall

- Sửa file bằng python làm LF thành CRLF; kiểm bằng `wc -c` so với `tr -d '\r' | wc -c` (grep có thể báo 0 sai).
- Cổng 8081 do air của bạn giữ: coder kiểm `DOCS_ENABLED=false` trên PORT=18081.

## Test (skip until commit 53)

Không có test Go. Coder chạy thật: `/openapi.yaml` 200 `application/yaml`; `/docs` 200 HTML; bff `/api/docs` 200, `/docs` 404; `POST /docs` 405; `DOCS_ENABLED=false` → 404, health vẫn 200. Chưa kiểm: xem `/docs` trên trình duyệt, "Try it out", editor.swagger.io.

## Quan sát

```text
go run ./services/invoice/cmd/invoice
curl -si localhost:8081/openapi.yaml     # 200 application/yaml
# mở http://localhost:8081/docs  (cần internet)
go run ./services/bff/cmd/bff
# mở http://localhost:8080/api/docs
```

## Câu hỏi trong buổi

Không có.
