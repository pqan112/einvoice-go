# Commit 26 — User management API

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/07-postgres-sqlc.md](../go/07-postgres-sqlc.md) (mục "Commit 26" và các thuật ngữ mới ở đầu file).

## Mục tiêu

Thêm user (có nhiều role) vào `services/user`: tạo, lấy một, liệt kê có phân trang. bff mở ra `/api/users`. Bản NestJS (d7b06d7) chỉ có create và bỏ password; bản Go thêm get + list để quan sát và để làm mục "List API" cho user.

## Đã làm

- Migration `00003_create_users.sql`: bảng `users` (uuidv7, first_name, last_name, email), bảng nối `user_roles` (FK tới `users` và `roles`, `ON DELETE CASCADE`), unique index `lower(email)`.
- `services/user/db/queries/user.sql` + code sqlc: `CreateUser`, `AddUserRoles`, `GetUser`, `CountUsers`, `ListUsers` (sort whitelist bằng `CASE`, search `strpos`, roles gom bằng `array_agg(...)::uuid[]`).
- `services/user/internal/modules/user/`: controller, service, repo, dto. Create chạy trong một transaction (`pgx.BeginFunc` + `queries.WithTx`). Lỗi `23505` → 409, `23503` → 400.
- `libs/userapi`: DTO `User`, `CreateUserRequest` và `Client` (`CreateUser`, `GetUser`, `ListUsers`).
- bff: module `user` (huma), config `USER_URL`, route `/api/users`.

## Quyết định

- Chưa có password: thông tin đăng nhập thuộc Keycloak (commit 27). Từ chối: lưu hash bcrypt (trùng vai trò Keycloak).
- `roles` là role id (uuid), như NestJS. Từ chối: tên role.
- Email trùng → 409 qua unique index, không `exists()` rồi insert (có race). NestJS trả 400.
- Chỉ create/get/list, chưa update/delete (NestJS cũng không có).
- `CreateUser` chỉ `RETURNING id`, repo đọc lại bằng `GetUser` trong cùng tx để có `roles`.
- Không thêm `USER_URL` vào `services/bff/.env` (file đó không có `PRODUCT_URL`; default `http://localhost:8083`).

## Pitfall

- `user` là từ khoá SQL, bảng tên `users`.
- Cần cast `::uuid[]` để sqlc sinh đúng kiểu, không ra `interface{}`.
- Không log body request (email là dữ liệu cá nhân).

## Test (skip until commit 53)

Chưa có unit test. `make check` xanh; chưa chạy live.

## Quan sát

Qua bff `:8080/api` sau `make up` và `make run-all`:
- `POST /api/users` với 1 role id hợp lệ → 201, `roles` chứa id đó.
- Cùng email khác hoa/thường → 409. Role uuid lạ → 400 và `SELECT count(*) FROM users` không tăng (rollback).
- Email sai, firstName rỗng, role không phải uuid, role id trùng → 400.
- `GET /api/users/{id}` 200; uuid lạ 404; `abc` 400.
- `GET /api/users?q=<một phần email>&sortBy=email&sortOrder=asc&page=1&limit=2` → `items` + `meta`; `sortBy=password` → 400. User không có role có `roles: []`.
- `/api/openapi.yaml` có 3 operation của user.

## Câu hỏi trong buổi

- Keycloak có còn phù hợp, có lựa chọn nào khác không (Auth0, Clerk, Zitadel, Ory, Authentik...)? Chưa chốt, quyết ở commit 27.
