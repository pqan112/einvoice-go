# Commit 25 — Service `user`: role và permission

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/07-postgres-sqlc.md](../go/07-postgres-sqlc.md) (mục "Commit 25" và các thuật ngữ mới ở đầu file).

## Mục tiêu

Dựng service Postgres thứ hai, `services/user` (cổng 8083), có bảng role và permission cho commit 26 (user management) dùng. Bản NestJS (97b3c38) lưu role trong Mongo, không có controller. Bản Go dùng Postgres + HTTP chỉ đọc để quan sát được.

## Đã làm

- `services/user`: copy cấu trúc `services/product`, bỏ list/sort/soft delete/lookup. Module `role` có `GET /roles` và `GET /roles/:id`.
- Migration `00001` tạo `roles`, `permissions`, `role_permissions` (bảng nối, khoá chính ghép, 2 FK `ON DELETE CASCADE`). Migration `00002` seed 21 permission, 2 role (`administrator` 21, `accountant` 6), 27 dòng nối, tìm theo tên.
- `db/queries/role.sql`: một query `LEFT JOIN` + `array_agg ... FILTER ... COALESCE ... ::text[]` lấy role kèm permission; sqlc sinh `[]string`.
- `libs/userapi/role.go`: `Role`, `IDParam`. Chưa có client.
- `docker/postgres/init/01-databases.sql`: tạo role `user_app` và DB `user` bằng `format('%I'/'%L')` + `\gexec`, idempotent. `make db-init` chạy lại file này trên volume cũ.
- Makefile: `COMPOSE := podman compose`, `run-user`, `db-init`, `sqlc` chạy cả hai service. Compose mount thư mục init, port Postgres bind `127.0.0.1`.
- Scripts, `CLAUDE.md`, `README.md`, `docs/setup/windows-dev-environment.md`: Docker → Podman.

## Quyết định

- DB riêng `user` cho mỗi service, không dùng chung `einvoice`: goose giữ một bảng `goose_db_version` cho mỗi database, dùng chung thì `00001` của service sau bị bỏ qua mà không báo lỗi. Tên service và DB là `user`, không phải `user-access` (bạn chọn).
- Chuẩn hoá permission thành 3 bảng, không dùng cột `text[]` (bạn chọn). Đổi lại query phải gom bằng `array_agg`.
- API chỉ nội bộ, bff chưa có route (bạn chọn). Authorizer phải đứng trước ở commit sau.
- Role riêng `user_app` (NOSUPERUSER, owner DB `user`) theo least privilege; `REVOKE CONNECT ... FROM PUBLIC`. `product` vẫn dùng `postgres` và DB `einvoice`; bạn chọn tách việc đổi sang `product_app` + DB `product` thành commit 25a (ghi ở `docs/PLAN.md`). Invoice dùng Mongo nên không liên quan. Postgres giữ một container chung; Dockerfile/compose từng service làm ở commit 60/62.
- Hai nghĩa của "role": role ứng dụng (`administrator`, `accountant`, trong bảng `roles`) khác tài khoản đăng nhập Postgres (`user_app`). Tài khoản DB đặt tên `user_app` (bạn chọn, thay cho `user_svc`), mật khẩu dev `postgres`. Cách chia tài khoản và bảng so sánh nằm ở doc 07, mục "Tài khoản Postgres riêng cho từng service".
- Giữ sqlc + pgx + goose, không dùng ORM (đã tra: GORM đông nhất nhưng che SQL và `Order`/`Raw` dễ injection; stack.md đã chốt "no ORM"). Bản NestJS dùng TypeORM, không phải Drizzle.
- Bỏ: cột `text[]`, route `GET /roles/by-name/:name` (chưa có caller), client trong `libs/userapi`.

## Pitfall

- `user` là từ khoá dành riêng của SQL: tạo DB phải quote tên (`%I`). Biến Makefile đặt `USERSVC` vì `USER` trùng biến shell.
- `make db-init` thiếu `-v ON_ERROR_STOP=1` thì SQL lỗi vẫn thoát mã 0 (reviewer bắt được, đã sửa).
- initdb chỉ chạy khi volume trống: volume Postgres cũ cần `make db-init`. Volume Docker cũ không sang Podman.

## Test (skip until commit 53)

Chưa có test.

## Quan sát

Chưa chạy live (bạn tự chạy). Thứ tự:

- `podman machine start`, `make up`, `make db-init` hai lần (lần hai không lỗi).
- `psql -U user_app -d user` vào được; `user_app` không `CREATE DATABASE` được.
- `make run-user`, `curl localhost:8083/roles` → `administrator` 21 permission, `accountant` 6. `GET /roles/<uuid lạ>` → 404, `/roles/abc` → 400.
- Trong DB `user`: 21 dòng `permissions`, 27 dòng `role_permissions`.
- Chưa kiểm: `\gexec` + `format` trên Postgres thật, `sqlc` sinh `[]string` đã thấy khi `make sqlc`, mount init trên Podman WSL.

## Câu hỏi trong buổi

- Drizzle/TypeORM so với sqlc, có bị SQL injection không → [docs/go/07-postgres-sqlc.md](../go/07-postgres-sqlc.md) mục "ORM và SQL-first".
- `user_app` là gì → mục "Bảo mật SQL" cùng file.
- `sqlc.yaml` là gì, Gin có bắt buộc dùng sqlc không, pgx hay sqlc dễ đọc hơn → mục "Hỏi đáp" cuối doc 07.
