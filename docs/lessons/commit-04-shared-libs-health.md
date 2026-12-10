# Commit 04 — Lib dùng chung đầu tiên: libs/health

- **Commit:** (chờ commit)
- **Kiến thức:** [go/02 — mục "Commit 04: libs/ đầu tiên"](../go/02-go-modules-and-layout.md), [go/04 — web layer](../go/04-web-layer.md) (health check / probe, goroutine, channel, select)

## Mục tiêu

Tạo package đầu tiên trong `libs/` và thấy cách một service import code dùng chung trong repo một module. Code chọn: 3 health probe, vì mọi service sau này đều cần giống hệt.

## Đã làm

- `git mv services/invoice/cmd/invoice/health.go libs/health/health.go` (giữ lịch sử file), đổi sang `package health`.
- Thêm hàm xuất `health.Register(mux *http.ServeMux)`; handler vẫn viết thường (không xuất).
- `services/invoice/cmd/invoice/main.go`: 3 dòng `mux.HandleFunc` thành `health.Register(mux)`.
- Docs: `docs/go/02` (mục Commit 04, glossary exported/unexported), `docs/go/04` (đường dẫn mới, glossary health check/probe, dòng "internal/health quá sớm" bị đảo lại).
- Docs bổ sung từ buổi học: Q về `require`/`// indirect` (go/02), Q về goroutine, channel, select, `make`, buffer (go/04).

## Quyết định

- Lib là `health`, không phải `constants` như NestJS `da10011` (cổng thuộc config từng service, commit 07; package "constants" dễ thành thùng rác).
- Ngoại lệ có chủ ý với luật "lib cần 2+ service": hiện chỉ `invoice` dùng, `bff` (commit 08) là người dùng thứ hai.
- API chỉ một hàm `Register`; readiness chưa nhận tham số check, commit 19 (Mongo) mới thêm.
- Bố cục phẳng `libs/health/health.go`, không `go.mod` riêng cho lib.
- Bỏ: `libs/server` (graceful shutdown) vì hình dạng còn đổi và che mất bài học commit 03; lib rỗng.

## Test (skip until commit 53)

Không có test.

## Quan sát

```text
go list ./...
github.com/pqan/einvoice/libs/health
github.com/pqan/einvoice/services/invoice/cmd/invoice

go build -o bin/invoice.exe ./services/invoice/cmd/invoice
bin/invoice.exe
curl http://localhost:8081/health/liveness   # 200, JSON như commit 03
```

## Câu hỏi trong buổi

- Các dòng trong `require` / `// indirect` là gì? [go/02](../go/02-go-modules-and-layout.md)
- Goroutine, channel, `select` là gì, khi nào dùng? [go/04](../go/04-web-layer.md)
- `make` là gì? [go/04](../go/04-web-layer.md)
- Buffer 1 của channel là sao? [go/04](../go/04-web-layer.md)
