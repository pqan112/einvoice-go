# Commit 27 — Authorizer + Keycloak

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/08-security-keycloak.md](../go/08-security-keycloak.md) (thuật ngữ Keycloak, luồng tạo user, bù trừ).

## Mục tiêu

Tạo service `authorizer` nói chuyện với Keycloak, và để `POST /users` tạo luôn user trong Keycloak (có mật khẩu). Bản NestJS (9ae5bfb) cũng tách app `authorizer`, nhưng không có bước bù trừ khi lưu DB lỗi.

## Đã làm

- `services/authorizer` (:8084): `POST /keycloak/users` → 201 `{id}`, `DELETE /keycloak/users/:id` → 204 (Keycloak trả 404 vẫn coi là thành công). Module `keycloak`: controller → service → `client.go`.
- Client Keycloak: `golang.org/x/oauth2/clientcredentials` + `net/http`, token tự cache và làm mới. `httpclient.send` đổi thành `Send` để dùng lại map lỗi 502/504.
- `libs/authorizerapi`: DTO + `Client`, cùng kiểu `libs/productapi`.
- Keycloak 26.8.2 trong `docker-compose.provider.yml`, lưu trên Postgres (DB `keycloak`, account `keycloak_app` trong `01-databases.sql`), realm `einvoice` import từ `docker/keycloak/realm-einvoice.json` (client `authorizer` + service account).
- User service: `POST /users` nhận `password` (`min=3,max=128`, không lưu, không log). Thứ tự: kiểm email → tạo Keycloak → insert row (`keycloak_id`, goose `00004`, nullable) → lỗi insert thì xoá Keycloak một lần.
- Makefile: `run-authorizer`, cổng 8084, `keycloak-reset`; `run-all.ps1` chạy 5 service.

## Quyết định

- Keycloak trên Postgres, không dùng dev-file (dev-file chỉ để dev; dự án cũ dùng dev-file). Từ chối: giữ dev-file rồi đổi ở commit containerization.
- `x/oauth2/clientcredentials` + net/http. Từ chối: `gocloak` (API rộng cho 2 lời gọi, che mất HTTP), tự viết token cache.
- Bù trừ một lần, trên `context.WithoutCancel` + timeout 5s, không retry (POST create không idempotent). Lỗi bù trừ chỉ log id mồ côi (`shortcut:`), nâng lên saga/outbox ở commit 52.
- Không kiểm role id trước: role lạ làm insert lỗi (400) và kích hoạt bù trừ.
- `keycloak_id` nullable để giữ row của commit 26. Mật khẩu `min=3` theo yêu cầu (chỉ để dev), không đặt password policy trong realm.
- Route `/keycloak/users` giống NestJS; không có route ở bff (API nội bộ).

## Pitfall

- `Config.Client(ctx)` của oauth2 giữ `ctx` cho mọi lần refresh token: dùng `context.Background()`, không dùng ctx của request.
- Realm import bị bỏ qua nếu realm đã tồn tại; sửa JSON phải `make keycloak-reset`.
- Volume Postgres cũ không chạy lại init: tạo DB `keycloak` bằng `make db-init`.
- Authorizer timeout sau khi Keycloak đã tạo user: không có id để bù trừ, user mồ côi, retry gặp 409.
- Không log `Password` và `KEYCLOAK_CLIENT_SECRET`; không `%+v` struct request.

## Test (skip until commit 53)

Chưa có unit test. `make check` xanh; chưa chạy live.

## Quan sát

Sau `make db-init`, `make up`, `make run-all`:
- Keycloak console http://localhost:8180 (admin/admin): realm `einvoice` có client `authorizer`.
- `GET :8084/health` → 200.
- `POST :8080/api/users` có `password` → 201; user xuất hiện trong Keycloak, `users.keycloak_id` có giá trị.
- Cùng email → 409, không có user Keycloak thứ hai. Role uuid lạ → 400, log authorizer có DELETE, user Keycloak biến mất.
- Dừng authorizer → `POST /api/users` → 502, không có row Postgres.
- Sai `KEYCLOAK_CLIENT_SECRET` → 502, secret không xuất hiện trong log.

## Câu hỏi trong buổi

- Keycloak nên dùng Postgres riêng hay dev-file khi làm chuẩn / deploy VPS? Làm chuẩn dùng DB ngoài; đã làm ngay ở commit này.
