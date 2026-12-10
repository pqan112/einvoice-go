# Commit 07 — Typed config từ env và .env

- **Commit:** (chờ commit)
- **Kiến thức:** [go/03 — Configuration](../go/03-configuration.md), [go/02 — mục "Vì sao go.mod có hai khối require" và "go vet"](../go/02-go-modules-and-layout.md)

## Mục tiêu

Bỏ giá trị hard-code (`addr`, `shutdownTimeout`) trong `main.go`. Service đọc cấu hình từ env var (và file `.env` khi chạy ở máy dev) vào một struct có kiểu, kiểm tra hợp lệ, sai thì thoát ngay (fail fast). Bản NestJS: `ConfigModule.forRoot` + Joi (`78a59f8`).

## Đã làm

- `services/invoice/internal/config/config.go`: struct `Config` (`APP_NAME` bắt buộc, `PORT` 8081, `LOG_LEVEL` info, `SHUTDOWN_TIMEOUT` 10s), `Load(envFile)` = nạp `.env` → `env.ParseAs` → `validator`, `SlogLevel()`.
- `services/invoice/cmd/invoice/main.go`: load config trước, lỗi thì log stderr và `os.Exit(1)`; logger, cổng, timeout lấy từ config.
- `services/invoice/.env.example` (commit); `.env` thật bị git ignore.
- `go.mod`/`go.sum`: `caarlos0/env/v11` v11.4.2, `validator/v10` v10.30.6, `godotenv` v1.5.1 (từ indirect thành direct).
- Topic doc mới `docs/go/03-configuration.md`.

## Quyết định

- Mỗi service một `.env` + `.env.example` (đúng ranh giới microservice, quyền tối thiểu). Service khác chỉ cần *địa chỉ* của nhau (`INVOICE_URL`), không cần biến của nhau. Khi trùng hạ tầng chung thật sự đau (Mongo, Kafka, Redis, khoảng commit 19–30) mới thêm `.env.shared` nạp sau file riêng.
- `APP_NAME` bắt buộc, không default: để thấy fail fast.
- Đường dẫn `.env` cố định `services/invoice/.env` (tính từ gốc repo), không có `ENV_FILE`.
- `LOG_LEVEL` là chuỗi + `oneof` (thấy rõ validator), không dùng `slog.Level`.
- Env var thật thắng `.env` (`godotenv.Load`, không `Overload`): khớp cách Docker truyền cấu hình.
- Chưa tách `libs/config`: chờ bff (commit 08) là người dùng thứ hai.
- Bỏ: `viper` (quá nhiều magic), `envconfig` (lâu không phát hành).

## Pitfall

- Chạy binary từ thư mục khác gốc repo thì không thấy `.env` (đường dẫn tương đối).
- Air chưa theo dõi `.env` (`include_ext = ["go"]`): sửa `.env` thì restart air tay.
- `go build` ở gốc repo báo `no Go files`: dùng `go build ./...`.

## Test (skip until commit 53)

Không có test Go. Đã chạy thật: có `.env` → 8081 trả 200; thiếu `APP_NAME`, `PORT=abc`, `LOG_LEVEL=verbose`, `PORT=0 SHUTDOWN_TIMEOUT=0s` → exit 1; `PORT=9090` thật thắng `.env`. Chưa kiểm: Ctrl+C shutdown (code không đổi từ commit 03).

## Quan sát

```text
go run ./services/invoice/cmd/invoice            # từ gốc repo, cần services/invoice/.env
curl http://localhost:8081/health/liveness
PORT=9090 go run ./services/invoice/cmd/invoice  # nghe 9090
LOG_LEVEL=verbose go run ./services/invoice/cmd/invoice   # exit 1, lỗi oneof
```

## Câu hỏi trong buổi

- Vì sao `go.mod` có hai khối `require`? [go/02](../go/02-go-modules-and-layout.md)
- `go vet` là gì? [go/02](../go/02-go-modules-and-layout.md)
- Monorepo có cần `.env` riêng mỗi service không? [go/03 — Vì sao mỗi service một .env](../go/03-configuration.md)
