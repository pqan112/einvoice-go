# Commit 03 — Init Go module với một service chạy được

- **Commit:** (chờ commit)
- **Kiến thức:** [go/02 — mục "Commit 03" và Q về go.sum](../go/02-go-modules-and-layout.md), [go/04 — web layer](../go/04-web-layer.md)

## Mục tiêu

Có `go.mod` thật cho cả repo và một service chạy được (`invoice`) bằng `net/http`, có health probe và tắt êm (graceful shutdown). Có hot reload để sửa code là thấy kết quả.

## Đã làm

- `go mod init github.com/pqan/einvoice` → `go.mod` (`go 1.27.4`), một module cho cả repo (không Nx, không `go.work`).
- `services/invoice/cmd/invoice/main.go`: `ServeMux`, `http.Server` cổng `:8081` với `ReadHeaderTimeout`, `slog`, `signal.NotifyContext` + `srv.Shutdown` (timeout 10s).
- `services/invoice/cmd/invoice/health.go`: 3 probe giống `@nestjs/terminus` của bản NestJS: `GET /health/liveness` (heap ≤ 150MB), `/health/readiness` (chưa có dependency, trả ok), `/health/startup`.
- `go get -tool github.com/air-verse/air@v1.67.5` → dòng `tool` trong `go.mod` và `go.sum`; cấu hình `.air.toml`; `tmp/` vào `.gitignore`.
- Docs: `docs/go/02` (thêm phần commit 03 + câu hỏi go.sum), `docs/go/04-web-layer.md` (mới), `docs/setup/windows-dev-environment.md`.

## Quyết định

- Cổng 8081 cho invoice; 8080 để bff (commit 08).
- Health đầy đủ như NestJS (3 probe, shape terminus) thay vì một `/health` tối giản.
- Ghim air bằng `go get -tool`, chấp nhận dependency gián tiếp chung `go.mod`; không `go install` toàn cục.
- Giữ Go 1.27.4, không nâng 1.27.5.
- Không dùng Nx: `go build` đã có cache và build song song; `internal/` đã giữ ranh giới service.

## Pitfall

- Trên Windows air kill tiến trình bằng `TASKKILL /F /T`, nên graceful shutdown không chạy dưới air. Kiểm tra bằng binary build sẵn + Ctrl+C.
- `bin` trong `.air.toml` đã deprecated; dùng `entrypoint`.

## Test (skip until commit 53)

Không có test.

## Quan sát

```text
go build -o bin/invoice.exe ./services/invoice/cmd/invoice
bin/invoice.exe                                  # log: listening addr=:8081; Ctrl+C -> shutting down, stopped
curl http://localhost:8081/health/liveness       # {"status":"ok","info":{"memory_heap":{"status":"up"}},...}
curl http://localhost:8081/health/readiness      # {"status":"ok","info":{},"error":{},"details":{}}
curl http://localhost:8081/health/startup        # {"status":"ok"}
go tool air                                      # hot reload
```

Coder đã xác nhận 3 probe (200) và `POST` → 405. Chưa kiểm chứng: Ctrl+C shutdown và rebuild khi lưu file của air (bạn tự chạy).

## Câu hỏi trong buổi

- Có nhất thiết dùng Nx cho dự án Go không? Không: xem Quyết định ở trên.
- go.sum là gì, tạo thế nào? [go/02](../go/02-go-modules-and-layout.md) (mục Q: go.sum).
