# Commit 12a — Cấu trúc thư mục giống NestJS

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 — mục "Commit 12a: cấu trúc thư mục"](../go/04-web-layer.md)

## Mục tiêu

Dễ đọc, dễ tìm, dễ bảo trì: thư mục chia theo vai trò như NestJS (`libs/middlewares`, `libs/config`, `app/app.module.ts`, `app/modules/<x>`). Không đổi hành vi.

## Đã làm

- `libs/httpx` tách thành `libs/middlewares` (`ProcessID`, `RequestLog`) và `libs/dto` (`Response[T]`, `WriteJSON`).
- `libs/config` và `internal/config` giữ tên `config` (cả bff và invoice).
- `dto.Write(w, status, body)` ghi JSON không bọc envelope; `dto.WriteJSON` bọc `Response[T]` rồi gọi `Write`. `health` dùng `dto.Write`, bỏ `writeJSON` riêng (trước đó trùng 3 dòng).
- Mỗi service có `internal/app/app.go`: `New(cfg, logger) http.Handler` đăng ký health, docs, modules rồi bọc middleware. Đoạn này trước đây lặp ở hai `main.go`.
- `internal/apidocs` → `internal/app/modules/docs`; bff `internal/proxy` → `internal/app/modules/invoice`.
- `main.go` chỉ còn: nạp config, tạo logger, `app.New`, chạy server, shutdown.

## Quyết định

- Đánh số 12a (như 18a, 20a) để commit 13 vẫn là error handler.
- `dto.Response[T]` thay vì `response.Response[T]` (tránh lặp tên).
- Package mới `filters`, `interceptors` của NestJS sẽ có chỗ riêng ở commit 13 (`libs/filters`...), chưa tạo thư mục rỗng.
- Gộp `writeJSON` của health vào `dto.Write` thay vì giữ hai bản; không tạo `libs/utils` (coding.md cấm).
- Loại: tách `libs/httpx` thành thư mục con của cùng một package (Go không cho, mỗi thư mục là một package).

## Pitfall

- Mỗi thư mục Go là một package, nên "tách file" thành "tách thư mục" buộc đổi tên package và import ở mọi nơi gọi.
- `golangci-lint fmt` sửa lỗi gofumpt (dòng trống thừa trong `main.go` sau khi xóa code).

## Test (skip until commit 53)

Chưa có test. `make check` pass (build, vet, lint 0 issues). Chưa chạy service để quan sát.

## Quan sát

`make dev` (invoice) và `go run ./services/bff/cmd/bff`: `GET /health/liveness`, `GET /api/invoices` qua bff phải cho kết quả như trước.

## Câu hỏi trong buổi

(không có)
