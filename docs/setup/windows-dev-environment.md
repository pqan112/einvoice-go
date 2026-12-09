# Cài môi trường Windows cho einvoice-go

## Go

```powershell
winget install GoLang.Go
go version
```

Kiểm tra bản mới nhất tại https://go.dev/dl/ (không đoán số phiên bản). Nâng cấp: `winget upgrade GoLang.Go`, mở terminal mới, chạy lại `go version`.

## Công cụ Go (cài khi tới commit cần dùng)

```powershell
# lint + format (commit 05), cài theo hướng dẫn chính thức của golangci-lint v2
winget install GolangCI.golangci-lint
# hot reload (commit 03): ghim version trong go.mod (Go 1.24+), chạy bằng `go tool air`
go get -tool github.com/air-verse/air@v1.67.5
go tool air
# Lưu ý Windows: air luôn dừng app bằng TASKKILL /F nên graceful shutdown không chạy dưới air.
# Muốn thấy shutdown: go build -o bin/invoice.exe ./services/invoice/cmd/invoice, chạy file, bấm Ctrl+C.
# sau này: buf (commit 40), sqlc + goose (commit 21)
```

## Python + graphify + git hooks

```powershell
uv venv .venv --python 3.13
uv pip install --python .venv/Scripts/python.exe -r requirements.txt
git config core.hooksPath .githooks
```

## Docker

Docker Desktop. Hạ tầng (Mongo, Postgres, Kafka, Redis, Keycloak) thêm vào `docker-compose.yml` ở commit của từng tính năng.
