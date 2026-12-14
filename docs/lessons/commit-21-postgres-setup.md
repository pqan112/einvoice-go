# Commit 21 — Setup PostgreSQL với pgx, goose, sqlc

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/07-postgres-sqlc.md](../go/07-postgres-sqlc.md)

## Mục tiêu

Có Postgres chạy bằng compose, service `services/product` (port 8082) nối bằng pool `pgxpool`, tự chạy migration goose lúc khởi động, và có code query do sqlc sinh. Chưa có API product (commit 22).

## Đã làm

- `libs/postgres/postgres.go`: `Config{URL, Timeout}`, `Connect` (ParseConfig, NewWithConfig, Ping), `Migrate` (goose như thư viện, session locker).
- `services/product`: `cmd/product/main.go`, `internal/config`, `internal/app/app.go` (health + middleware, chưa có module), `.env.example`.
- `services/product/db/migrations/00001_create_products.sql` + `migrations.go` (`go:embed`).
- `services/product/db/queries/product.sql` (`GetProduct`), `sqlc.yaml`, code sinh ở `internal/db/`.
- `docker-compose.provider.yml`: service `postgres` (`postgres:18-alpine`) + volume `postgres_data`.
- Makefile: `run-product`, `sqlc`, `psql`; product trong `bins`; cổng 8082 trong `PORTS`.
- Dependency mới: `pgx/v5` v5.13.0, `goose/v3` v3.30.2, `google/uuid` v1.6.0. sqlc v1.31.1 chạy qua `go run`, không vào `go.mod`.

## Quyết định

- Tạo bảng `products` + query `GetProduct` ngay ở commit này (goose và sqlc cần ít nhất một migration và một query).
- `price bigint`, `vat_rate integer`: cùng kiểu int64 với invoice, không dùng `float` như NestJS.
- Migration chạy lúc service khởi động (một DSN `POSTGRES_URL`), không dùng goose CLI (kéo nhiều driver vào `go.mod`).
- Không thêm pgadmin: dùng DBeaver nối `localhost:5432` (user/password `postgres`, db `einvoice`) hoặc `make psql`.
- Named volume `postgres_data`, mount ở `/var/lib/postgresql` (Postgres 18).
- Bỏ network compose `einvoice` do coder tự thêm: không có trong plan, chưa service nào cần.

## Pitfall

- Postgres 18: mount `/var/lib/postgresql`, không phải `/var/lib/postgresql/data`.
- `Connect` trả lỗi cố định khi parse URL lỗi (không `%w`), vì lỗi pgx có thể in lại mật khẩu.
- Lần đầu `make sqlc` build khoảng 6 phút.

## Test (skip until commit 53)

Chưa viết test.

## Quan sát

```text
make up
make run-product
# log: kết nối Postgres, migration version 1 được áp dụng, listening :8082
make psql
\dt
\d products
```

`\dt` phải thấy `products` và `goose_db_version`. Chạy `make run-product` lần hai: không áp dụng lại migration. DBeaver nối `localhost:5432`, db `einvoice` cũng thấy bảng.

## Câu hỏi trong buổi

- Chạy migration bằng lệnh nào? Không có lệnh riêng: `make run-product`, service tự chạy khi khởi động (Quyết định).
