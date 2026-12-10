# Commit 08 — bff service và libs/config dùng chung

- **Commit:** (chờ commit)
- **Kiến thức:** [go/03 — mục "Commit 08"](../go/03-configuration.md), [go/04 — mục "Commit 08: bff và httputil.ReverseProxy"](../go/04-web-layer.md), [go/02 — mục "Commit 08"](../go/02-go-modules-and-layout.md)

## Mục tiêu

Thêm service thứ hai `bff` (cổng vào công khai, cổng 8080) và gom phần config hai service cùng lặp vào `libs/config`. bff chuyển `/api/invoices...` sang invoice bằng `httputil.ReverseProxy`. Bản NestJS: `d7e7816` (`baseEnvSchema.extend`).

## Đã làm

- `libs/config/config.go`: struct `Base` (`APP_NAME`, `LOG_LEVEL`, `SHUTDOWN_TIMEOUT`), hàm generic `Load[T any](envFile)`, `Base.SlogLevel()`.
- `services/invoice/internal/config/config.go`: nhúng `sharedconfig.Base` + `Port`; `main.go` không đổi.
- `services/bff/`: `internal/config` (thêm `INVOICE_URL *url.URL`), `internal/proxy` (`Rewrite` + `SetURL` + `SetXForwarded`, `ErrorHandler` ghi slog và trả 502), `cmd/bff/main.go`, `.env.example`.
- bff dùng lại `libs/health` (người dùng thứ hai).
- Docs: thêm mục commit 08 vào `docs/go/02`, `03`, `04`.

## Quyết định

- `/api/invoices...` → invoice `/invoices...` (chỉ bỏ `/api`), không giữ tên service trong URL.
- `/api` là hằng số trong bff, không phải env `GLOBAL_PREFIX` như NestJS.
- Proxy làm ngay ở commit này (theo spec), không dời sang commit 10 như bản Spring.
- `PORT` nằm trong struct từng service (default khác nhau: 8080 / 8081), không ở `Base`.
- Health ở `/health/*` gốc, không dưới `/api`.
- bff chạy bằng `go run`, `.air.toml` vẫn chỉ cho invoice.
- Chưa tách đoạn server + shutdown lặp ở hai `main.go` (chờ service thứ ba).
- Bỏ: `NewSingleHostReverseProxy` (dựa `Director`, cũ), `libs/config` đổi tên, `APP_ENV`.

## Pitfall

- Hai package cùng tên `config`: import lib với alias `sharedconfig`.
- Lệnh `taskkill //IM invoice.exe` giết mọi tiến trình theo tên, có thể tắt invoice đang chạy dưới air của bạn. Chỉ dừng đúng PID đã khởi động.
- Cổng 8081 đang do air giữ thì không chạy thêm invoice thứ hai được.

## Test (skip until commit 53)

Không có test Go. Coder đã chạy thật: `/health/liveness` bff 200; `/invoices` (không prefix) 404 từ bff; invoice tắt → `/api/invoices` 502 + log `proxy error`; `INVOICE_URL=::bad` và `LOG_LEVEL=verbose` → exit 1. Chưa kiểm sạch: invoice chạy riêng → `/api/invoices` 404 từ invoice (lúc test 8081 do air giữ); log khởi động invoice so với commit 07.

## Quan sát

```text
go run ./services/invoice/cmd/invoice     # terminal 1, :8081
go run ./services/bff/cmd/bff             # terminal 2, :8080 (cần services/bff/.env)
curl -i localhost:8080/health/liveness    # 200
curl -i localhost:8080/api/invoices       # 404 từ invoice; tắt invoice thì 502
```

## Câu hỏi trong buổi

- Không có.
