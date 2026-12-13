# 06 — MongoDB (kết nối driver)

## Thuật ngữ (đọc trước)

- **Driver**: thư viện Go nói chuyện với MongoDB qua giao thức riêng của nó. Ở đây là `go.mongodb.org/mongo-driver/v2`, driver chính thức.
- **Lazy connect**: `mongo.Connect` trong v2 chỉ tạo client, chưa mở kết nối nào. Giống đăng ký thẻ thư viện nhưng chưa bước vào thư viện; chỉ khi gọi lệnh đầu tiên mới biết server có sống không.
- **Ping**: lệnh rẻ nhất để chứng minh server trả lời. `client.Ping(ctx, readpref.Primary())` là bước thật sự kiểm tra kết nối.
- **Server selection**: driver tìm một server hợp lệ để gửi lệnh. Hết `ServerSelectionTimeout` mà không tìm được thì báo lỗi "server selection error".
- **authSource**: database chứa user đăng nhập. URI không có đường dẫn db thì mặc định là `admin`, nơi user root của container nằm.
- **Fail fast**: lỗi cấu hình/kết nối thì dừng ngay lúc khởi động, không chờ request đầu tiên mới lỗi.

## What I learned

- (commit 19) `libs/mongodb.Connect(ctx, cfg)` = `mongo.Connect` + `Ping` trong `context.WithTimeout`; ping lỗi thì `Disconnect` rồi trả lỗi bọc `%w`.
- `main.go` gọi Connect sau khi load config, thoát code 1 nếu lỗi; `Disconnect` nằm trong nhánh shutdown, không dùng `defer` vì `os.Exit` bỏ qua defer.
- URI chứa mật khẩu nên chỉ log tên database, không log URI.

## So sánh với bản NestJS

- `D:\workspace\einvoice\libs\configuration\src\lib\mongo.config.ts`: `MongoClient` + connect + close khi shutdown, kèm env pool/socket. Go: `libs/mongodb/mongodb.go`, chỉ giữ một `MONGO_TIMEOUT` (driver mặc định cho pool là đủ).
- `D:\workspace\einvoice\docker-compose.provider.yml`: Go có file cùng tên, hiện chỉ có Mongo (`mongo:9.0`, volume riêng).

## Core concept

Mỗi service sở hữu database của nó; code kết nối dùng chung nằm trong `libs/`, client tạo ở `main.go` rồi truyền xuống bằng constructor (xem [architecture](../../.claude/rules/architecture.md), mục Database layout).

## Architecture

```text
main.go -> mongodb.Connect(ctx, cfg.Mongo) -> *mongo.Client -> (commit 20) repository
```

## Implementation

- `libs/mongodb/mongodb.go`: `Config` (`MONGO_URI`, `MONGO_DB_NAME`, `MONGO_TIMEOUT`) + `Connect`.
- `services/invoice/internal/config/config.go`: field `Mongo mongodb.Config`.
- `docker-compose.provider.yml`: service `mongodb`, port `27017`, volume `mongodb_data`. `make up` / `make down` / `make ps` dùng file này.
- Database layout: Mongo không dùng công cụ migration; repository tự tạo index idempotent (commit 20 trở đi). Postgres dùng goose + sqlc (commit 21).

## Important code

```go
client, err := mongo.Connect(opts)          // không dial
...
err = client.Ping(pingCtx, readpref.Primary()) // dial thật ở đây
```

Kết quả chạy thật:

```text
level=INFO msg="mongodb connected" database=einvoice
# Mongo tắt (make down), thoát code 1 sau 5s:
level=ERROR msg="mongodb connect failed" error="mongodb ping: server selection error: context deadline exceeded, ..."
# MONGO_URI rỗng:
level=ERROR msg="invalid config" error="parse env: env: environment variable \"MONGO_URI\" should not be empty"
```

## Common mistakes

- Tưởng `mongo.Connect` lỗi nghĩa là server chết: nó không dial, phải `Ping`.
- Log nguyên URI: lộ mật khẩu.
- Container NestJS đang giữ port 27017: `docker stop mongodb` trước khi `make up`.

## Interview questions

- Vì sao v2 `Connect` không nhận `ctx`? Vì không còn làm việc blocking.
- `defer client.Disconnect` có an toàn khi `os.Exit`? Không, defer không chạy.

## Things I should remember

- Timeout phải đặt ở mọi lệnh gọi DB; `SetTimeout` ở client là lưới an toàn.
- Index đổi option thì lỗi `IndexKeySpecsConflict`: đổi tên index mới, drop tay index cũ.

## Exercises

- Đổi `MONGO_TIMEOUT=500ms`, tắt Mongo, đo thời gian thoát.
- Sai mật khẩu trong URI: lỗi nào hiện ra ở bước ping?
