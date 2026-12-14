# 07 — PostgreSQL, pgx, goose, sqlc

## Thuật ngữ (đọc trước)

- **pgxpool**: pool kết nối của driver `pgx/v5`: giữ sẵn vài kết nối, request mượn rồi trả. `pgxpool.NewWithConfig` không dial (giống lazy connect của Mongo, xem [06](06-mongodb.md)), nên phải `Ping` để biết server sống.
- **Migration**: file SQL đánh số phiên bản mô tả một thay đổi schema (tạo bảng, thêm cột). Mọi môi trường chạy cùng chuỗi file nên schema giống nhau.
- **goose**: công cụ chạy migration. Mỗi file có `-- +goose Up` (áp dụng) và `-- +goose Down` (hoàn tác). Ở đây dùng như thư viện, gọi `provider.Up(ctx)` lúc khởi động.
- **sqlc**: đọc schema + file query `.sql` rồi sinh code Go có kiểu rõ ràng (`GetProduct(ctx, id) (Product, error)`). Bạn viết SQL, không viết tay phần scan row. Code sinh nằm ở `services/product/internal/db/`, không sửa tay.
- **embed.FS**: kiểu của Go cho phép nhúng file vào binary lúc build (`//go:embed *.sql`). Binary tự mang theo migration, không cần file ngoài. `embed.FS` thỏa interface `fs.FS` mà goose đọc.
- **Session locker**: khóa advisory của Postgres giữ suốt phiên. Hai replica cùng khởi động thì chỉ một bên chạy migration, bên kia chờ.
- **pgtype.Text**: kiểu của pgx cho cột text có thể NULL: `{String, Valid}`. `Valid=false` nghĩa là NULL. Cột `description` nullable nên sqlc sinh kiểu này.

## What I learned

- (commit 21) `libs/postgres.Connect(ctx, cfg)` = `pgxpool.ParseConfig` + `NewWithConfig` + `Ping` trong `context.WithTimeout`; ping lỗi thì `pool.Close()` rồi trả lỗi bọc `%w`.
- `Migrate(ctx, pool, fsys)` bọc pool thành `*sql.DB` (goose nói `database/sql`), chạy `provider.Up` với session locker.
- `main.go` của product: Connect, Migrate, server, shutdown rồi `pool.Close()`. Không dùng `defer` cho pool vì `os.Exit` bỏ qua defer.
- URL chứa mật khẩu nên không log URL.

## So sánh với bản NestJS

- `D:\workspace\einvoice\libs\configuration\src\lib\typeorm.config.ts`: env `TYPEORM_*`, pool max 10 / min 2, `synchronize: false`, snake_case. Go: `libs/postgres/postgres.go`, pool trong URL, migration goose thay cho synchronize.
- `D:\workspace\einvoice\docker-compose.provider.yml`: postgres + pgadmin. Go: chỉ postgres, dùng `make psql` thay pgadmin.

## Core concept

Mỗi service sở hữu database của nó; code kết nối dùng chung nằm trong `libs/`, pool tạo ở `main.go` rồi truyền xuống bằng constructor (xem [architecture](../../.claude/rules/architecture.md), mục Database layout). Schema do migration quyết định, không do code ORM tự đồng bộ.

Quyết định của commit 21:

- Kích thước pool nằm trong URL (`?pool_max_conns=10&pool_min_conns=2`), `pgxpool.ParseConfig` tự đọc. Không thêm env riêng cho từng option.
- goose dạng thư viện, chạy lúc khởi động: một nguồn DSN (`POSTGRES_URL`), schema không lệch code. Không dùng goose CLI vì kéo nhiều driver (ClickHouse, mssql...) vào `go.mod`.
- `price bigint`, `vat_rate integer` (đồng và % nguyên, như invoice dùng `int64`); NestJS dùng `float` sẽ làm tròn sai tiền.
- `id uuid DEFAULT uuidv7()` (Postgres 18 có sẵn).
- sqlc override `uuid` -> `uuid.UUID`, `timestamptz` -> `time.Time` để không phải dùng `pgtype.UUID`. `description` vẫn là `pgtype.Text` (nullable).
- Chạy sqlc bằng `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1` trong Makefile: pin version ở một chỗ, không đổi `go.mod`.

## Architecture

```text
main.go -> postgres.Connect(ctx, cfg.Postgres) -> *pgxpool.Pool
        -> postgres.Migrate(ctx, pool, migrations.FS)   (goose, embed, session lock)
        -> (commit 22) db.New(pool) -> sqlc Queries -> service
```

## Implementation

- `libs/postgres/postgres.go`: `Config` (`POSTGRES_URL`, `POSTGRES_TIMEOUT`), `Connect`, `Migrate`.
- `services/product/internal/config/config.go`: field `Postgres postgres.Config`, `PORT` mặc định 8082.
- `services/product/db/migrations/00001_create_products.sql` + `migrations.go` (embed).
- `services/product/db/queries/product.sql` (`GetProduct :one`), `services/product/sqlc.yaml`, code sinh ở `services/product/internal/db`.
- `docker-compose.provider.yml`: service `postgres` (`postgres:18-alpine`), volume `postgres_data`.
- Makefile: `make sqlc`, `make psql`, `make run-product`.

## Important code

```go
pool, err := pgxpool.NewWithConfig(ctx, poolCfg) // không dial
...
err = pool.Ping(pingCtx)                         // dial thật ở đây
```

```go
db := stdlib.OpenDBFromPool(pool)        // *sql.DB cho goose; db.Close() không đóng pool
locker, err := lock.NewPostgresSessionLocker()
provider, err := goose.NewProvider(goose.DialectPostgres, db, fsys, goose.WithSessionLocker(locker))
results, err := provider.Up(ctx)
```

```sql
-- +goose Up
CREATE TABLE products (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    ...
    price       bigint       NOT NULL DEFAULT 0 CHECK (price >= 0),
    vat_rate    integer      NOT NULL DEFAULT 0 CHECK (vat_rate BETWEEN 0 AND 100),
    ...
);
-- +goose Down
DROP TABLE products;
```

```sql
-- name: GetProduct :one
SELECT * FROM products WHERE id = $1;
```

## Common mistakes

- Postgres 18: mount volume ở `/var/lib/postgresql`, không phải `/var/lib/postgresql/data` (đường dẫn cũ không giữ dữ liệu).
- `stdlib.OpenDBFromPool` trả `*sql.DB` mà `Close()` **không** đóng pool; pool đóng riêng ở `main.go` (`pool.Close()`).
- Lỗi parse URL của pgx có thể in lại URL (có mật khẩu), nên `Connect` trả lỗi cố định, không bọc `%w`.
- Lần đầu `make sqlc` build rất lâu (vài phút), các lần sau dùng cache.
- Sửa tay file trong `internal/db`: lần `make sqlc` sau ghi đè mất.

## Interview questions

- Vì sao `Connect` phải `Ping` sau `NewWithConfig`?
- Vì sao chạy migration trong binary thay vì CLI? Session locker giải quyết vấn đề gì khi có nhiều replica?
- Vì sao tiền dùng `bigint` thay vì `float`?
- `sqlc` khác ORM (TypeORM) ở điểm nào?

## Things I should remember

- Pool size nằm trong URL; `Connect` ping để fail fast.
- Migration embed vào binary, chạy lúc khởi động, có session lock.
- `db.Close()` của adapter không đóng pool.
- Code trong `internal/db` là sinh tự động, sửa SQL rồi chạy `make sqlc`.
- Cột nullable thành `pgtype.Text`, trừ khi override.

## Exercises

1. Thêm migration `00002` thêm cột `is_active boolean NOT NULL DEFAULT true`, chạy `make run-product`, kiểm tra bằng `make psql` và `\d products`.
2. Thêm query `ListProducts :many`, chạy `make sqlc`, đọc hàm sinh ra.
3. Đổi `POSTGRES_URL` sai mật khẩu, xem log lỗi có lộ mật khẩu không.
