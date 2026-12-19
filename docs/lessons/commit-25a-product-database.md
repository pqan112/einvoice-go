# Commit 25a — `product` dùng DB và tài khoản riêng

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/07-postgres-sqlc.md](../go/07-postgres-sqlc.md) (mục "Tài khoản Postgres riêng cho từng service").

## Mục tiêu

`product` thôi dùng superuser `postgres` và DB `einvoice` chung; dùng DB `product` và role `product_app` như `user_app` ở commit 25.

## Đã làm

- `docker/postgres/init/01-databases.sql`: thêm role `product_app`, DB `product` (owner `product_app`), `REVOKE CONNECT ... FROM PUBLIC`. Cùng mẫu `\gexec` + `%I`/`%L`, chạy lại không lỗi.
- `services/product/.env.example` và `.env`: `POSTGRES_URL` trỏ `product_app` / DB `product`.
- Không đổi code Go, Makefile, compose.

## Quyết định

- `postgres` superuser chỉ còn cho init, `make db-init`, `make psql` (vẫn mở DB `einvoice` mặc định của container).
- Một container Postgres chung; Dockerfile và compose từng service để commit 60/62.
- Dữ liệu product cũ trong `einvoice` không chuyển sang; goose chạy lại migration trên DB `product`.

## Pitfall

- Volume cũ: initdb không chạy lại, phải `make db-init`.

## Test (skip until commit 53)

Chưa có test.

## Quan sát

Chưa chạy live (bạn tự chạy):

- `make db-init` hai lần, lần hai không lỗi.
- `psql -U product_app -d product` vào được; `-d user` và `-d einvoice` bị từ chối; `CREATE DATABASE x` bị `permission denied`.
- `psql -U user_app -d product` bị từ chối.
- `make run-product`, `\dt` trong DB `product` thấy `products` và `goose_db_version`.

## Câu hỏi trong buổi

Chưa có.
