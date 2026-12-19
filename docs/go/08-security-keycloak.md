# 08 — Keycloak và authorizer

(Commit 27: tạo user trong Keycloak. Token verify / login thêm ở commit sau.)

## Thuật ngữ (đọc trước)

- **Keycloak**: server quản lý danh tính (identity): lưu user, mật khẩu, cấp token. Ta không tự lưu mật khẩu trong Postgres.
- **Realm**: một "không gian" độc lập trong Keycloak (user, client, role riêng). Ở đây realm `einvoice`.
- **Client (confidential client)**: ứng dụng đăng ký với Keycloak. "Confidential" = có `client secret` (giữ bí mật ở server). `authorizer` là client này.
- **Service account**: user ẩn gắn với client, để chính service đăng nhập (không có người). Được gán role `manage-users`, `view-users` của `realm-management`.
- **`client_credentials`**: kiểu cấp token cho máy-với-máy: gửi `client_id` + `client_secret`, nhận `access token`, không có user nhập mật khẩu.
- **Access token**: chuỗi có hạn dùng, gửi trong header `Authorization: Bearer <token>`. `golang.org/x/oauth2/clientcredentials` tự lấy, cache và làm mới.
- **Admin REST API**: API quản trị của Keycloak (`/admin/realms/{realm}/users`): tạo/xoá user. Tạo user trả 201 + header `Location` chứa id.
- **Realm import**: Keycloak đọc `docker/keycloak/realm-einvoice.json` lúc start (`--import-realm`). Bị BỎ QUA nếu realm đã tồn tại, nên sửa JSON thì phải `make keycloak-reset`.
- **Compensation (bù trừ)**: bước hoàn tác khi một bước sau thất bại. Keycloak và Postgres không chung transaction, nên nếu insert row lỗi ta xoá user Keycloak vừa tạo.
- **Saga**: chuỗi bước qua nhiều service, mỗi bước có bước hoàn tác riêng; thay cho transaction chung (chi tiết ở commit 52).
- **Outbox**: ghi sự kiện vào bảng cùng transaction với dữ liệu, rồi một tiến trình gửi đi sau; không mất tin khi service chết (commit 52).
- **Context / `context.WithoutCancel`**: xem [04](04-web-layer.md). `WithoutCancel(ctx)` giữ giá trị nhưng bỏ tín hiệu huỷ, nên bước bù trừ vẫn chạy khi client ngắt kết nối.
- **Location header**: header của câu trả lời 201 chứa URL tài nguyên mới (`.../users/<id>`); ta lấy id từ phần cuối.
- **TLS**: mã hoá HTTPS giữa client và server; `start-dev` của Keycloak chạy HTTP thường nên chỉ dùng local.
- **Hostname**: tên miền công khai Keycloak dùng để tạo URL/issuer của token; production phải đặt đúng.
- **Idempotent**: gọi lại nhiều lần cho cùng kết quả. `DELETE` coi 404 là thành công nên bù trừ gọi lại được.

## What I learned

- Mật khẩu chỉ đi tới Keycloak; Postgres chỉ giữ `users.keycloak_id` (nullable: user cũ từ commit 26 chưa có).
- Hai hệ thống không có transaction chung: thứ tự an toàn là kiểm email trong Postgres -> tạo Keycloak -> insert row -> lỗi thì xoá Keycloak.
- Token của oauth2 giữ `ctx` truyền vào `Config.Client` cho mọi lần refresh: dùng `context.Background()`, không dùng ctx của request.

## So sánh với bản NestJS

| NestJS (`D:\workspace\einvoice`) | Go |
| --- | --- |
| `apps/authorizer/.../keycloak/services/keycloak-http.service.ts` | `services/authorizer/internal/modules/keycloak/client.go` |
| `apps/authorizer/.../keycloak/controllers/keycloak.controller.ts` | `.../keycloak/controller.go`, `routes.go` |
| `apps/user-access/.../user/services/user.service.ts` (exists -> tạo Keycloak -> create) | `services/user/internal/modules/user/service.go` (thêm bù trừ) |
| `docker-compose.provider.yml` (keycloak 25, `KEYCLOAK_ADMIN`) | keycloak 26.8.2, `KC_BOOTSTRAP_ADMIN_*`, Postgres DB riêng |

## Core concept

Luồng tạo user:

```text
client -> bff POST /api/users -> user service POST /users
  1. Postgres: email đã có? -> 409
  2. authorizer POST /keycloak/users -> Keycloak Admin REST (token client_credentials) -> id
  3. Postgres: insert users + user_roles (keycloak_id = id)
  4. insert lỗi -> authorizer DELETE /keycloak/users/{id} (bù trừ, một lần, không retry)
```

## Architecture

- `libs/authorizerapi`: contract + client HTTP (như `productapi`).
- `services/authorizer` (cổng 8084): module `keycloak` = controller -> service -> `client.go` (client Keycloak đóng vai repo).
- Keycloak dùng Postgres DB `keycloak` + role `keycloak_app` (`docker/postgres/init/01-databases.sql`), tự tạo bảng, không goose.

## Implementation

- `client.go`: `clientcredentials.Config{...}.Client(ctx)` trả `*http.Client` tự gắn Bearer token; base client của ta (timeout, log, X-Process-Id) đưa qua `oauth2.HTTPClient`.
- `compensate` chạy trên `context.WithoutCancel(ctx)` + timeout 5s: client ngắt kết nối cũng không bỏ qua bước hoàn tác.
- `shortcut:` nếu DELETE lỗi thì chỉ log `orphan keycloak user`; nâng cấp lên saga/outbox ở commit 52.

## Important code

`services/user/internal/modules/user/service.go` (`Create`, `compensate`) và `services/authorizer/internal/modules/keycloak/client.go`.

## Common mistakes

- Sửa realm JSON mà không `make keycloak-reset`: import bị bỏ qua.
- Init SQL không chạy lại trên volume Postgres cũ: DB `keycloak` phải tạo bằng `make db-init`.
- Truyền ctx của request vào `Config.Client`: token refresh sau đó lỗi `context canceled`.
- Log `Password` hoặc `KEYCLOAK_CLIENT_SECRET`.

## Interview questions

- Vì sao không retry `POST` tạo user? (không idempotent, retry có thể tạo trùng)
- Vì sao bù trừ phải idempotent? (chính nó có thể lỗi và được gọi lại)

## Things I should remember

- `start-dev` chỉ dùng cho local; production cần `start` + hostname + TLS.
- Secret `authorizer-dev-secret` chỉ để dev.

## Exercises

- Dừng authorizer rồi `POST /api/users`: kỳ vọng 502, không có row Postgres.
- Gửi role uuid lạ: kỳ vọng 400 và user Keycloak bị xoá.
