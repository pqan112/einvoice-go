# 07 — PostgreSQL, pgx, goose, sqlc

## Thuật ngữ (đọc trước)

- **pgxpool**: pool kết nối của driver `pgx/v5`: giữ sẵn vài kết nối, request mượn rồi trả. `pgxpool.NewWithConfig` không dial (giống lazy connect của Mongo, xem [06](06-mongodb.md)), nên phải `Ping` để biết server sống.
- **Migration**: file SQL đánh số phiên bản mô tả một thay đổi schema (tạo bảng, thêm cột). Mọi môi trường chạy cùng chuỗi file nên schema giống nhau.
- **goose**: công cụ chạy migration. Mỗi file có `-- +goose Up` (áp dụng) và `-- +goose Down` (hoàn tác). Ở đây dùng như thư viện, gọi `provider.Up(ctx)` lúc khởi động.
- **sqlc**: đọc schema + file query `.sql` rồi sinh code Go có kiểu rõ ràng (`GetProduct(ctx, id) (Product, error)`). Bạn viết SQL, không viết tay phần scan row. Code sinh nằm ở `services/product/internal/db/`, không sửa tay.
- **embed.FS**: kiểu của Go cho phép nhúng file vào binary lúc build (`//go:embed *.sql`). Binary tự mang theo migration, không cần file ngoài. `embed.FS` thỏa interface `fs.FS` mà goose đọc.
- **Session locker**: khóa advisory của Postgres giữ suốt phiên. Hai replica cùng khởi động thì chỉ một bên chạy migration, bên kia chờ.
- **pgtype.Text**: kiểu của pgx cho cột text có thể NULL: `{String, Valid}`. `Valid=false` nghĩa là NULL. Cột `description` nullable nên sqlc sinh kiểu này.
- **Join table (bảng nối)**: bảng chỉ chứa các cặp khoá để biểu diễn quan hệ nhiều-nhiều (`role_permissions`: một role có nhiều permission và ngược lại).
- **Foreign key (FK)**: cột `REFERENCES` bảng khác; Postgres từ chối giá trị không có ở bảng kia, nên không có dòng mồ côi.
- **`ON DELETE CASCADE`**: xoá dòng cha thì các dòng con trỏ tới nó tự xoá (xoá role thì dòng nối của nó mất theo).
- **Composite primary key**: khoá chính gồm nhiều cột `(role_id, permission_id)`; cặp giá trị phải duy nhất.
- **`array_agg`**: hàm gom nhiều dòng thành một mảng; dùng với `GROUP BY`. `FILTER (WHERE ...)` chọn dòng nào được gom.
- **initdb**: thư mục `/docker-entrypoint-initdb.d` của image Postgres; file `.sql` trong đó chỉ chạy khi volume trống (lần khởi tạo đầu).
- **`\gexec`**: lệnh của psql (không phải SQL): chạy từng dòng kết quả của câu `SELECT` trước nó như một câu SQL.
- **Reserved keyword**: từ SQL dành riêng (`user`, `table`...) không dùng được làm tên nếu không quote bằng dấu `"`.
- **SQL injection**: kẻ tấn công đưa dữ liệu mà bị nối vào chuỗi SQL nên chạy như lệnh SQL.
- **Parameterized query**: SQL và giá trị gửi riêng (`WHERE id = $1`); giá trị không bao giờ được parse như SQL.
- **Least privilege**: mỗi tài khoản chỉ có quyền tối thiểu cần dùng (service chỉ là owner database của nó, không phải superuser).
- **`%I` / `%L`**: trong `format()` của Postgres, `%I` quote một identifier (`"user"`), `%L` quote một literal chuỗi (`'abc'`).
- **Transaction (giao dịch)**: nhóm nhiều câu SQL chạy như một khối: hoặc tất cả được lưu (commit), hoặc không câu nào (rollback). Tạo user rồi gán role là hai bước, lỗi ở bước hai không được để lại user nửa vời.
- **Rollback**: huỷ mọi thay đổi của transaction đang chạy. `pgx.BeginFunc` tự rollback khi hàm bên trong trả `error`, tự commit khi trả `nil`.
- **Foreign key violation (`23503`)**: mã lỗi Postgres khi chèn giá trị trỏ tới dòng không tồn tại (role id lạ trong `user_roles`). Map thành 400 `unknown role id`.
- **Expression index**: index trên một biểu thức, không phải cột thô. `UNIQUE INDEX ON users (lower(email))` coi `A@x.com` và `a@x.com` là một email.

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

## Commit 22: CRUD và list với sqlc

- **Soft delete:** migration `00002` thêm `deleted_at timestamptz` (NULL = chưa xóa). Mọi query Get/List/Count/Update/SoftDelete lọc `deleted_at IS NULL`; hard delete không lọc nên xóa được cả dòng đã soft-delete.
- **Partial unique index:** `UNIQUE (sku)` bị thay bằng `CREATE UNIQUE INDEX ... ON products (sku) WHERE deleted_at IS NULL`, để sku của sản phẩm đã xóa dùng lại được. Lỗi trùng vẫn là mã `23505`, repo đổi thành `apperr.ErrConflict` (409).
- **Sort động không nối chuỗi:** `ORDER BY CASE WHEN sort_field = 'name' AND NOT sort_desc THEN name END ASC, ...`. Mỗi cột cho phép có một cặp ASC/DESC; chỉ nhánh khớp mới khác NULL. `id` là tie-breaker. Đánh đổi: `ORDER BY CASE` không dùng được index.
- **Search:** `strpos(lower(name), lower(search)) > 0` thay cho `ILIKE '%...%'`, nên `%` và `_` không cần escape. Tên tham số là `search`, không phải `q` (sqlc đổi `q` thành `q_` vì trùng receiver).
- **Count và page là hai query** cùng WHERE; `count(*) OVER()` mất tổng khi trang vượt quá cuối.
- **`emit_pointers_for_null_types: true`:** cột nullable `description` thành `*string` thay vì `pgtype.Text`, map thẳng sang JSON `omitempty`. `deleted_at` vẫn là `pgtype.Timestamptz` (override `timestamptz` chỉ áp cho cột NOT NULL).
- **`:execrows`:** query trả số dòng bị ảnh hưởng; 0 dòng nghĩa là 404.
- **Lỗi Postgres:** `errors.As(err, &pgErr)` với `*pgconn.PgError` đọc `Code`.

## Commit 22a: `= ANY($1::uuid[])`

Query `ListProductsByIDs` lấy nhiều dòng theo danh sách id:

```sql
SELECT * FROM products WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND deleted_at IS NULL;
```

- **Tham số mảng**: `$1::uuid[]` là một mảng Postgres; `id = ANY(mảng)` đúng nếu `id` bằng một phần tử bất kỳ. sqlc sinh `ListProductsByIDs(ctx, ids []uuid.UUID)`: override `db_type: uuid` áp cho cả phần tử mảng, và pgx mã hoá mảng đó (đã đọc source pgx v5.13.0; chưa chạy live).
- **Vì sao không `IN (...)`**: `IN` cần số tham số cố định lúc sinh code, mà số id thay đổi theo request. Một tham số mảng với `ANY` giải quyết việc đó.
- Id thiếu hoặc đã soft-delete (`deleted_at IS NOT NULL`) đơn giản không có trong kết quả; thứ tự không được đảm bảo (không có `ORDER BY`).

## Commit 25: service Postgres thứ hai — database riêng, RBAC chuẩn hoá, seed bằng migration

Service `user` (cổng 8083, `services/user`) có database riêng `user`, 3 bảng RBAC (`roles`, `permissions`, `role_permissions`) và API chỉ đọc nội bộ `GET /roles`, `GET /roles/:id`. Chưa có route ở bff (commit 26).

### Mỗi service một database

- goose giữ **một** bảng `goose_db_version` cho mỗi database. `product` đã ghi version 1 và 2 trong `einvoice`; nếu `user` dùng chung database, file `00001` của `user` bị coi là đã chạy và bị bỏ qua, không có lỗi nào. Vì vậy `user` có database riêng, cùng container Postgres.
- Không dùng chung database + đổi tên bảng version: thêm cấu hình mà vẫn để hai service đọc bảng của nhau.

### `user` là từ khoá SQL

- `CREATE DATABASE user` là lỗi cú pháp. Trong SQL phải quote: `"user"`. Trong URL (`.../5432/user?...`) và `psql -d user` thì không phải SQL, không cần quote.
- Bẫy khi học: `SELECT user` trả về **role hiện tại**, không phải database.

### initdb, `\gexec`, `make db-init`

File `docker/postgres/init/01-databases.sql` tạo role `user_app` và database `user`. Nó được mount vào `/docker-entrypoint-initdb.d`, nhưng image Postgres chỉ chạy thư mục này khi volume **trống** (lần init đầu). Volume đã có dữ liệu thì không chạy lại, nên có `make db-init` chạy lại đúng file đó bằng `psql -f`. File phải idempotent (chạy nhiều lần không lỗi).

`CREATE ROLE` và `CREATE DATABASE` không có `IF NOT EXISTS`, và `CREATE DATABASE` không chạy được trong `DO` block. Cách làm:

```sql
SELECT format('CREATE DATABASE %I OWNER %I', 'user', 'user_app')
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'user')
\gexec
```

`SELECT` dựng câu lệnh (chỉ khi database chưa có), `\gexec` (lệnh của psql, không phải SQL) chạy từng dòng kết quả như một câu SQL. `format('%I')` quote identifier thành `"user"`.

Podman: chuyển từ Docker sang Podman thì volume cũ không mang sang; volume Postgres mới là volume trống nên initdb tự chạy. Makefile dùng `podman compose`; thư mục `docker/` chỉ là tên đường dẫn.

### Bảng nối, khoá ngoại, composite PK

```sql
CREATE TABLE role_permissions (
    role_id       uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_id uuid NOT NULL REFERENCES permissions (id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);
CREATE INDEX role_permissions_permission_id_idx ON role_permissions (permission_id);
```

- Quan hệ nhiều-nhiều (một role có nhiều permission, một permission thuộc nhiều role) cần bảng nối. Mỗi dòng là một cặp.
- Composite PK `(role_id, permission_id)` chặn cặp trùng và tự tạo index bắt đầu bằng `role_id`. Index thứ hai trên `permission_id` phục vụ tra ngược và `ON DELETE CASCADE` từ `permissions`.
- FK (`REFERENCES`) bắt Postgres từ chối dòng trỏ vào role/permission không tồn tại. `ON DELETE CASCADE`: xoá role thì các dòng nối của nó tự xoá.
- `name` có `UNIQUE` và `CHECK (name <> '')` để không có tên rỗng hay trùng.
- Chọn bảng chuẩn hoá thay vì cột `text[]`: có FK toàn vẹn, và permission có dòng riêng cho authorizer về sau. Đánh đổi: nhiều bảng hơn, query phải JOIN.

### Một query lấy role kèm permission

```sql
SELECT r.id, r.name, r.description, r.created_at, r.updated_at,
       COALESCE(array_agg(p.name ORDER BY p.name) FILTER (WHERE p.name IS NOT NULL), '{}')::text[] AS permissions
FROM roles r
LEFT JOIN role_permissions rp ON rp.role_id = r.id
LEFT JOIN permissions p ON p.id = rp.permission_id
GROUP BY r.id
ORDER BY r.name;
```

- `LEFT JOIN` giữ role không có permission nào (INNER JOIN sẽ làm role đó biến mất).
- `array_agg(...)` gom nhiều dòng thành một mảng. Role không có permission cho một dòng `p.name = NULL`, nên `FILTER (WHERE p.name IS NOT NULL)` bỏ NULL đó; nếu không, kết quả là `{NULL}`.
- `COALESCE(..., '{}')`: khi không còn dòng nào, `array_agg` trả NULL; đổi thành mảng rỗng.
- `::text[]` cho sqlc một kiểu cụ thể. Thiếu cast, sqlc sinh `interface{}`; có cast, sqlc sinh `Permissions []string`.
- `GROUP BY r.id` đủ vì `id` là khoá chính của `roles`, mọi cột khác của `r` phụ thuộc vào nó.
- Một query cho cả list lẫn get, không bị N+1 (một query phụ cho mỗi role). Mapper vẫn đổi slice nil thành `[]string{}` để JSON không bao giờ là `null`.

### Reference data là migration

`00002_seed_roles.sql` chèn 21 permission và 2 role (`administrator` có cả 21, `accountant` có 6) bằng `INSERT ... ON CONFLICT DO NOTHING`, nối bằng tên (`SELECT r.id, p.id ... WHERE r.name = ...`) thay vì uuid cố định. Dữ liệu tham chiếu (cần để hệ thống chạy) nằm trong migration; không có seed demo. Down xoá 2 role (cascade xoá dòng nối) rồi xoá 21 permission theo tên.

### Bảo mật SQL

**SQL injection** là khi dữ liệu người dùng bị nối vào *chuỗi SQL*, nên Postgres hiểu nó là lệnh. Phòng bằng **parameterized query**: câu SQL (`WHERE id = $1`) và giá trị gửi riêng; Postgres không bao giờ parse giá trị như SQL.

- sqlc sinh code gọi `pool.Query(ctx, sql, args...)`: giá trị đi qua `$n`, không bị nối chuỗi. Trong `services/` không có `fmt.Sprintf` hay `+` dựng SQL. Sort động dùng `CASE` (whitelist cột trong query), không đưa input vào text SQL.
- Quy tắc: mọi **giá trị** đi qua `$n`; **identifier** (tên cột, bảng) chỉ lấy từ whitelist trong query hoặc `format('%I')` (identifier) / `format('%L')` (literal chuỗi) trong SQL init. Không bao giờ dựng SQL bằng `fmt.Sprintf` hay `+`.
- `01-databases.sql` là chỗ SQL động duy nhất của commit này; mọi đầu vào là hằng số và được quote bằng `%I`/`%L`. `make db-init` chạy một file cố định, không nhận input.
- **Least privilege** (quyền tối thiểu): `user` kết nối bằng role `user_app` (`LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE`), chỉ là owner của database `user`, và `REVOKE CONNECT ... FROM PUBLIC` nên role khác không vào được. Lộ `POSTGRES_URL` của `user` chỉ lộ database `user`, không lộ cả server. Mật khẩu trong file init là mật khẩu dev; môi trường thật dùng secret thật.
- Cổng Postgres publish `127.0.0.1:5432:5432` (chỉ máy local), không phải mọi interface.
- Lỗi DB: repo đổi `pgx.ErrNoRows` thành `apperr.ErrNotFound`; lỗi khác trả thông báo cố định (500), không bao giờ trả text của pgx. Không log `POSTGRES_URL` (có mật khẩu).
- API `/roles` chưa có xác thực (nội bộ, chưa có route ở bff, cổng 8083 chỉ để service gọi). Authorizer ở commit sau phải đứng trước nó.
- (commit 25a) `product` cũng đã chuyển sang `product_app` + DB `product`. Chưa sửa (ghi ở `docs/PLAN.md`): `invoice` (Mongo) chưa có xác thực riêng; `sslmode=disable` chỉ cho local (môi trường thật dùng `verify-full`); mật khẩu trong `docker-compose.provider.yml` là giá trị dev.

### ORM (TypeORM/Drizzle) và SQL-first (sqlc)

| | ORM (TypeORM, Drizzle) | SQL-first (sqlc + goose) |
| --- | --- | --- |
| Bạn viết | Code TypeScript mô tả entity/schema và query bằng builder | SQL thật (schema, migration, query) |
| SQL sinh ra | ORM sinh SQL lúc chạy từ code | Không sinh; SQL là nguồn |
| Code sinh ra | Migration (diff schema), type | Code Go có kiểu từ SQL của bạn |
| Join table, FK, `ON DELETE CASCADE`, composite PK | Khai báo bằng decorator/schema; Drizzle hỗ trợ, TypeORM cũng | Viết thẳng bằng SQL trong migration |
| `array_agg`, `FILTER`, `\gexec`, `initdb` | Thường phải dùng raw SQL (escape hatch) | Viết thẳng, không cần escape hatch |
| SQL injection | An toàn khi dùng builder tham số hoá; lỗi khi nối chuỗi trong raw SQL | An toàn khi dùng `$n`; lỗi khi nối chuỗi bằng `Sprintf` |
| Đánh đổi | Ít SQL tay, nhưng SQL thật bị che; migration tự sinh vẫn cần đọc lại | Thấy rõ SQL, nhưng tự viết migration và query |

Cả hai đều chỉ bị injection khi **nối chuỗi** hoặc dùng raw escape hatch sai; việc viết SQL tay không tự gây ra lỗi này. Drizzle cũng hỗ trợ join table, FK, cascade và composite PK, nên lý do chọn sqlc ở dự án này là nhìn rõ SQL và Go không có ORM chuẩn, không phải vì ORM thiếu tính năng. Dự án giữ sqlc + goose (`.claude/guides/stack.md`: không dùng ORM).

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
- (commit 25) Mỗi service một database (goose một bảng version mỗi DB); `user` phải quote; initdb chỉ chạy trên volume trống; mọi giá trị qua `$n`, identifier qua whitelist hoặc `%I`.
- (commit 25a) Mỗi service Postgres một role `<svc>_app` + một DB; thêm service = thêm 3 khối vào `01-databases.sql` (role, DB, REVOKE) rồi `make db-init`. Đổi DB thì goose chạy lại từ đầu, dữ liệu cũ không sang.

## Exercises

1. Thêm migration `00002` thêm cột `is_active boolean NOT NULL DEFAULT true`, chạy `make run-product`, kiểm tra bằng `make psql` và `\d products`.
2. Thêm query `ListProducts :many`, chạy `make sqlc`, đọc hàm sinh ra.
3. Đổi `POSTGRES_URL` sai mật khẩu, xem log lỗi có lộ mật khẩu không.

### Tài khoản Postgres riêng cho từng service (commit 25)

**Trước giờ:** mọi service nối bằng `postgres/postgres`. `postgres` là **superuser**: đọc, sửa, xoá mọi database, tạo tài khoản mới, cả chạy lệnh trên máy chủ DB. Một service bị lỗi hoặc bị khai thác là mất toàn bộ.

**Best practice** (nguyên tắc *least privilege* và *database per service*): mỗi service có tài khoản DB riêng, chỉ có quyền trong database của mình. Ở đây chỉ làm tới mức đó; còn tách thêm tài khoản chỉ chạy migration (`user_migrate`) là bước sau, chưa làm.

| | Trước | Sau (commit 25 cho `user`, 25a cho `product`) |
|---|---|---|
| Tài khoản | `postgres` (superuser) | `user_app`, `product_app` (`NOSUPERUSER NOCREATEDB NOCREATEROLE`) |
| Database | `einvoice` dùng chung | `user`, `product` (mỗi service một DB) |
| Service A vào DB của B | được | không (`REVOKE CONNECT ... FROM PUBLIC`) |
| `postgres` dùng cho | mọi thứ | chỉ init DB (`make db-init`) và `make psql` |

Tên `user_app` = tài khoản DB mà ứng dụng `user` dùng. Đây không phải role của người dùng cuối (`administrator`, `accountant` nằm trong bảng `roles`). Postgres gọi cả tài khoản đăng nhập lẫn nhóm quyền là "role", nên chữ này có hai nghĩa.

**Mật khẩu:** dev dùng `postgres` cho cả `user_app` và `product_app` (bạn chọn, tiện học). Nó nằm trong `docker/postgres/init/01-databases.sql` và `.env.example`, nên chỉ hợp local. Môi trường thật: mỗi tài khoản một mật khẩu dài, ngẫu nhiên, lấy từ secret manager hoặc biến môi trường, không commit.

**Tự thử sau khi `make up` và `make db-init`:**

```text
podman compose -f docker-compose.provider.yml exec postgres psql -U user_app -d user          # vào được
podman compose -f docker-compose.provider.yml exec postgres psql -U user_app -d einvoice      # bị từ chối (REVOKE / không có quyền)
podman compose -f docker-compose.provider.yml exec postgres psql -U user_app -d user -c "CREATE DATABASE x"   # permission denied
```

## Hỏi đáp (commit 25)

### Q: `sqlc.yaml` là gì, sao service trước cũng có? (câu hỏi của bạn trong buổi học)

Cấu hình cho sqlc: `schema` đọc migration goose, `queries` đọc file `.sql`, `out` là thư mục code sinh ra (`internal/db`, không sửa tay). Mỗi service Postgres có một file riêng (`services/product/sqlc.yaml`, `services/user/sqlc.yaml`) vì migration, query và output khác nhau. `make sqlc` chạy cả hai.

### Q: Gin có bắt buộc dùng sqlc không? pgx hay sqlc dễ đọc hơn? (câu hỏi của bạn trong buổi học)

Không. Gin chỉ lo HTTP, không có lớp DB (Echo, Fiber, chi cũng vậy). sqlc sinh code gọi pgx, nên không phải hai lựa chọn thay nhau: pgx thuần phải tự viết chuỗi SQL và `Scan` từng cột (sai cột lỗi lúc chạy), sqlc để chỗ gọi chỉ còn `q.GetRole(ctx, id)` và báo sai lúc `make sqlc`. Tra ngày 2026-12-18: GORM ~40k sao (đông nhất nhưng che SQL; `Order`/`Raw`/`Select` với input người dùng bị injection theo gorm.io/docs/security.html), sqlc ~18.6k, sqlx ~17.8k, ent ~17.3k, pgx ~14.6k. Go Developer Survey 2025 không có dữ liệu ORM. Chốt: giữ sqlc + pgx + goose; bản NestJS dùng TypeORM.

## Commit 26: API user — transaction, role id, email duy nhất

Service `user` thêm 3 route: `POST /users`, `GET /users/:id`, `GET /users` (phân trang như product). bff có `/api/users` gọi qua `libs/userapi.Client`. Bản NestJS (d7b06d7) chỉ có create; get và list thêm để quan sát kết quả.

**Không có password.** NestJS nhận `password` rồi bỏ đi; mật khẩu thật nằm ở Keycloak (commit 27). Một trường không làm gì chỉ gây hiểu nhầm, nên request không có `password`. bff (huma) từ chối thuộc tính lạ, nên gửi `password` qua bff là 400.

**Hai bảng** (`00003_create_users.sql`): `users` (tên bảng số nhiều vì `user` là từ khoá) và `user_roles` (bảng nối, giống `role_permissions`). `roles` trên wire là danh sách role id, `[]` khi chưa có role.

**Email duy nhất, không phân biệt hoa thường:** `CREATE UNIQUE INDEX ... ON users (lower(email))`. Chèn trùng thì Postgres trả `23505`, repo map thành 409. Không "kiểm tra tồn tại rồi mới chèn" (hai request cùng lúc vẫn lọt qua giữa hai bước).

**Tạo user = một transaction** (`repo.go`):

```go
err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
    txQueries := r.queries.WithTx(tx) // Queries chạy trên transaction, không phải pool
    // CreateUser, AddUserRoles, GetUser ...
    return nil // nil = commit, error = rollback
})
```

Role id không tồn tại làm `AddUserRoles` vi phạm khoá ngoại (`23503`): transaction rollback, bảng `users` không có dòng mới, trả 400. Map lỗi pg làm sau `BeginFunc` vì `errors.As` nhìn xuyên qua các lớp `%w`.

**Một query lấy user kèm role:** `COALESCE(array_agg(ur.role_id ...) FILTER (WHERE ur.role_id IS NOT NULL), '{}')::uuid[]`. Phải có `::uuid[]` nếu không sqlc sinh `interface{}`. Cách này giống `role.sql`, không bị N+1.

**Tự thử** (sau `make up`, `make run-all`): lấy role id bằng `GET :8083/roles`, rồi `POST :8080/api/users` với `roles` có id đó (201); gửi lại email viết hoa khác (409); role uuid lạ (400, `SELECT count(*) FROM users` không tăng).
