# Commit 19 — kết nối MongoDB

- **Commit:** (chờ commit)
- **Kiến thức:** [go/06 — MongoDB](../go/06-mongodb.md)

## Mục tiêu

Invoice kết nối MongoDB lúc khởi động (kết nối + ping, lỗi thì thoát), ngắt kết nối khi tắt êm. Hạ tầng dùng chung chuyển sang `docker-compose.provider.yml`. Chốt quy ước database layout. Chưa có repository hay route (commit 20).

## Đã làm

- `libs/mongodb/mongodb.go`: `Config` (`MONGO_URI`, `MONGO_DB_NAME`, `MONGO_TIMEOUT`) và `Connect`, trả `*mongo.Client` của driver v2.11.0.
- `services/invoice/internal/config/config.go`: field `Mongo mongodb.Config`; `.env.example` có 3 biến mới.
- `services/invoice/cmd/invoice/main.go`: tạo signal context trước, `Connect`, log "mongodb connected" (chỉ tên database), `Disconnect` sau `srv.Shutdown`.
- `docker-compose.provider.yml`: `mongo:9.0`, cổng 27017, volume `mongodb_data`. `Makefile`: biến `COMPOSE` với `-f` cho `up/down/ps/logs`.
- `.claude/rules/architecture.md`: mục "Docker Compose layout" và "Database layout".

## Quyết định

- `mongo.Connect` ở v2 không dial, nên `Connect` tự ping; ping lỗi thì `Disconnect` rồi trả lỗi.
- Không bọc client bằng struct riêng: trả thẳng `*mongo.Client`.
- `Disconnect` gọi tường minh, không `defer`, vì `os.Exit` bỏ qua defer.
- Mongo không dùng công cụ migration: index tạo bằng `EnsureIndexes` trong repository (commit 20). Loại golang-migrate (còn dùng driver v1) và goose (không hỗ trợ Mongo).
- Postgres (commit 21): `services/<svc>/db/migrations` (goose), `db/queries` (sqlc).
- Readiness check của Mongo để commit 55; không seed dữ liệu.

## Pitfall

- URI sai vẫn "kết nối được" cho đến khi ping, vì driver v2 kết nối lười.
- Cổng 27017 trùng container Mongo của NestJS: phải dừng `docker stop mongodb` trước `make up`.

## Test (skip until commit 53)

Chưa có test. `make check` pass (0 issues).

## Quan sát

`make up` rồi `make ps` thấy `einvoice-go-provider-mongodb-1`. `make run-invoice` log `mongodb connected database=einvoice`. `make down` rồi chạy lại: thoát mã 1 sau 5 giây với `mongodb ping: server selection error`. `MONGO_URI` rỗng: `invalid config`, thoát mã 1. **Chưa kiểm tra:** Ctrl+C ngắt kết nối (chạy `make run-invoice`, bấm Ctrl+C, không dùng air).

## Câu hỏi trong buổi

- Layout database chuẩn cho Mongo và SQL: [architecture.md](../../.claude/rules/architecture.md), mục "Database layout".
