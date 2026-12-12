# Commit 18a — Hướng dẫn Gin từ đầu

- **Commit:** (chờ commit)
- **Kiến thức:** [setup/gin-from-scratch](../setup/gin-from-scratch.md), [go/02](../go/02-go-modules-and-layout.md) (Q về `internal/`)

## Mục tiêu

Học Gin trước khi chuyển repo (18b–18g): cách tạo project, thư viện, extension, và Gin không phải MVC.

## Đã làm

- `docs/setup/gin-from-scratch.md` (mới): cài máy, `go mod init`, `go get gin`, route, param, group, binding, middleware, chạy đúng, bảng NestJS ↔ Gin.
- `docs/setup/windows-dev-environment.md`: một dòng link tới guide.
- `docs/go/02-go-modules-and-layout.md`: trả lời `internal/`.

## Quyết định

- Chỉ docs, không đổi code. Extension duy nhất cần: Go (`golang.go`).
- Gin ghim v1.12.0 theo researcher; chưa chạy `go list` kiểm bản mới nhất.

## Pitfall

- Code mẫu trong guide chưa được biên dịch và chạy thử trong commit này (chưa có project mẫu); kiểm khi làm 18b.

## Test (skip until commit 53)

Không có code.

## Quan sát

Làm theo guide trong thư mục bất kỳ: `go run .` rồi `curl -i localhost:8080/ping` trả `{"message":"pong"}`.

## Câu hỏi trong buổi

- Gin có theo MVC không? Trả lời trong [guide mục 9](../setup/gin-from-scratch.md).
- `internal/` để làm gì? [go/02](../go/02-go-modules-and-layout.md).
