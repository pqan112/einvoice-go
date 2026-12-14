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

## Commit 20: module invoice (layered) và POST/GET /invoices

Thuật ngữ mới:

- **Consumer-defined interface**: interface nằm ở file dùng nó (`controller.go` khai `invoiceService`, `service.go` khai `invoiceRepo`), nhỏ 2 method. Test sau này chỉ cần fake 2 hàm.
- **Minor units**: tiền lưu bằng số nguyên đơn vị nhỏ nhất (`int64`), không dùng `float64` vì sai số làm tròn.
- **Làm tròn half-up bằng số nguyên**: `(total*rate + 50) / 100`.

Cấu trúc `services/invoice/internal/app/modules/invoice/`:

```text
controller.go  Gin: bind JSON -> service -> WriteJSON (201 create, 200 get)
service.go     tính total/totalAmount/vatAmount, set status=created; không import http/gin
repo.go        document bson, collection "invoice", EnsureIndexes {status:1}, Insert, FindByID
dto.go         CreateInvoiceRequest (tag binding) + toResponse -> libs/invoiceapi.Invoice
invoice.go     New (repo -> service -> handler, chạy EnsureIndexes) + Register
```

Quyết định:

- Repository set `_id` + `createdAt`/`updatedAt` (cắt về ms vì Mongo chỉ lưu ms, nếu không POST và GET lệch nhau). `status` do service set (luật nghiệp vụ, không phải lưu trữ).
- Server luôn tính lại `total = unitPrice*quantity`; field `total` client gửi (tương thích NestJS) bị bỏ qua. NestJS tin `total` của client nên sửa được giá.
- Id sai định dạng -> `apperr.ErrInvalid` (400); không có -> `apperr.ErrNotFound` (404). NestJS ném 500.
- Typed client `invoiceapi.GetInvoice` map 404/400 của invoice sang `apperr`, bff trả đúng 404/400.
- Bff không có code mới cho POST: proxy `/api/invoices` đã chuyển tiếp.
- **TODO(commit 22)**: tạo invoice phải kiểm tra `productId` tồn tại (NestJS bỏ qua bước này); xem `docs/PLAN.md`.

Quan sát: `make up`, chạy invoice + bff; Swagger chỉ ở bff: `http://localhost:8080/api/docs` (chọn spec invoice ở dropdown). Invoice chỉ phục vụ spec thô `http://localhost:8081/openapi.yaml`, không có trang `/docs`.

## Exercises

- Đổi `MONGO_TIMEOUT=500ms`, tắt Mongo, đo thời gian thoát.
- Sai mật khẩu trong URI: lỗi nào hiện ra ở bước ping?

### Q: `EnsureIndexes` để làm gì, và nên index field nào? (câu hỏi của bạn trong buổi học)

`EnsureIndexes` (`services/invoice/.../repo.go`) chạy lúc khởi động và tạo index `status`. Chạy lại nhiều lần vẫn an toàn vì cùng một spec thì Mongo bỏ qua. Index làm query lọc/sắp xếp theo field đó nhanh hơn, nhưng mỗi index làm ghi chậm hơn và tốn RAM. Quy tắc: chỉ index field xuất hiện trong filter hoặc sort của query thường xuyên. Index `status` giữ lại, sẽ dùng khi có list/filter (commit 20b).

### Cách xem và drop index

**MongoDB** (trong `mongosh`):

```js
db.invoice.getIndexes()          // xem tên index, ví dụ "status_1" (tên mặc định = field_hướng)
db.invoice.dropIndex("status_1") // drop một index theo tên
db.invoice.dropIndexes()         // drop tất cả, trừ _id
```

Trong Go driver: `coll.Indexes().DropOne(ctx, "status_1")`. Lưu ý: nếu `EnsureIndexes` còn index đó thì lần khởi động sau service **tạo lại**. Muốn bỏ hẳn thì xóa khỏi code trước, rồi mới drop trong Mongo.

**PostgreSQL** (trong `psql`; áp dụng từ commit 22):

```sql
\di                                      -- liệt kê index
DROP INDEX idx_product_sku;             -- lỗi nếu không tồn tại
DROP INDEX IF EXISTS idx_product_sku;
DROP INDEX CONCURRENTLY IF EXISTS idx_product_sku; -- không khóa bảng, không chạy được trong transaction
```

Với Postgres không drop tay: viết một file migration goose (`-- +goose Up` / `-- +goose Down`) để mọi môi trường đổi giống nhau. `DROP INDEX CONCURRENTLY` cần thêm dòng `-- +goose NO TRANSACTION` ở đầu file (nên kiểm tra lại với tài liệu goose lúc làm commit 22).

### Q: `ProductID` nên validate kiểu gì? (câu hỏi của bạn trong buổi học)

Theo nơi lưu `id`: document Mongo thì `id` là **ObjectID** (24 ký tự hex, kiểm tra bằng `bson.ObjectIDFromHex`); bảng Postgres thì `id` là **uuid** (`binding:"uuid"`). Product nằm ở Postgres (NestJS `BaseEntity` dùng uuid v7), nên `productId` của invoice phải là uuid, không phải ObjectID. Còn `GET /invoices/:id` dùng id của invoice (Mongo) nên là ObjectID. Việc siết validate nằm ở commit 20g.

## Commit 20b: danh sách invoice (Find, Count, index, regex)

### Thuật ngữ (đọc trước)

- **Phân trang offset (pagination):** client gửi `page` và `limit`; server bỏ qua `skip = (page-1)*limit` document rồi lấy `limit` document. Dễ dùng, nhưng `skip` lớn thì Mongo vẫn phải đi qua từng document bị bỏ, nên trang sâu chậm. Cách khác (cursor pagination) không dùng `skip`, chưa cần ở quy mô này.
- **`Find` / `SetSkip` / `SetLimit` / `SetSort`:** `coll.Find(ctx, filter, options.Find()...)` trả một cursor. `options.Find()` là builder: mỗi `Set...` trả lại chính builder nên nối được. Thứ tự áp dụng luôn là sort, rồi skip, rồi limit.
- **Cursor và `cursor.All`:** cursor đọc kết quả từng lô từ server. `All(ctx, &slice)` đọc hết, decode vào slice và đóng cursor.
- **`CountDocuments`:** đếm document khớp filter. Dùng cùng filter với `Find` để `total` đúng với danh sách.
- **Index:** cấu trúc phụ giúp tìm/sắp xếp theo field nhanh hơn, đổi lại ghi chậm hơn và tốn RAM (xem mục `EnsureIndexes` ở trên). Mỗi query list nên có index cho field sort/filter chính.
- **Tie-breaker `_id`:** nhiều invoice có cùng `createdAt` hoặc `totalAmount`; nếu sort chỉ theo field đó thì thứ tự giữa chúng không cố định và một document có thể xuất hiện ở hai trang. Thêm `_id` (duy nhất) vào cuối sort để thứ tự ổn định.
- **Whitelist sort:** client chỉ gửi tên API (`createdAt`, `updatedAt`, `totalAmount`); server tra trong một map để ra tên field Mongo. Tên lạ là 400. Không bao giờ đưa chuỗi của client thẳng vào `bson.D`.
- **Regex injection / ReDoS:** nếu đưa chuỗi `q` của client vào regex, client có thể gửi `(` làm query lỗi hoặc một pattern phức tạp làm Mongo chạy rất lâu (ReDoS). `regexp.QuoteMeta` biến mọi ký tự đặc biệt thành chữ thường, nên `.*` chỉ khớp đúng chuỗi `.*`.

### Làm gì

- `repo.List(ctx, filter, sort, skip, limit)`: `CountDocuments` rồi `Find` (tuần tự, không song song; count và trang có thể lệch 1 nếu có insert xen giữa, chấp nhận được).
- `buildFilter`: chỉ thêm điều kiện cho field client có gửi. `status` khớp bằng; `createdFrom`/`createdTo` thành `$gte`/`$lte` (cả hai đều gồm biên); `q` thành `$or` của hai regex không phân biệt hoa thường trên `client.name` và `client.email`.
- Index mới `createdAt: -1` (sort mặc định + lọc khoảng ngày). `updatedAt`/`totalAmount` chưa có index: đủ nhanh ở quy mô học; thêm khi dữ liệu lớn.
- Regex không neo đầu chuỗi (`ann` khớp `Hannah`) nên quét cả collection. Comment `shortcut:` trong code ghi giới hạn này; nâng lên text index hoặc Atlas Search khi dữ liệu lớn. Không dùng `$text` vì nó chỉ khớp theo từ, không khớp một phần từ.

### Output thật (invoice cổng 18081, 7 invoice)

```text
GET /invoices                      -> 200 meta {page:1,limit:20,total:7,totalPages:1}
GET /invoices?limit=2&page=2       -> 200 totalPages 4
GET /invoices?page=99              -> 200 items: []
sortBy=totalAmount&sortOrder=asc   -> 100 1000 2000 3000 4000 5000 6000
sortBy=password                    -> 400 "sortBy "password" not allowed"
q=ann (khớp Hannah và Ann)         -> total 2
q=.* hoặc q=(                      -> 200, 0 item (không phải 500)
createdFrom > createdTo            -> 400
getIndexes()                       -> _id_, status_1, createdAt_-1
```

### Cần nhớ

- `var items []Invoice` rỗng được JSON hóa thành `null`; dùng `[]Invoice{}` để ra `[]`.
- Trang vượt quá cuối trả 200 với `items: []`, không phải 404.
- Dùng `mongosh` kiểm tra: `db.invoice.getIndexes()`.

## Commit 20l: update, soft delete, update có điều kiện

### Thuật ngữ (đọc trước)

- **Soft delete (xoá mềm):** không xoá document, chỉ ghi `deletedAt` (thời điểm xoá). Mọi query đọc thêm điều kiện "chưa xoá" nên document biến mất khỏi API nhưng vẫn còn trong Mongo. Đổi lại: phải nhớ thêm điều kiện ở mọi query. Hard delete (`DeleteOne`) xoá hẳn.
- **Guard filter (filter bảo vệ):** filter của lệnh ghi chứa luôn điều kiện nghiệp vụ (`status: created`, chưa xoá). Kiểm tra và ghi là một thao tác nguyên tử của Mongo, nên không có khe hở giữa "đọc status" và "ghi" để request khác chen vào. Cách kém: `FindByID` rồi `UpdateOne` (status có thể đổi giữa hai lệnh).
- **`FindOneAndUpdate` + `options.After`:** tìm một document theo filter, sửa, và trả document về trong cùng một lệnh. Mặc định trả bản TRƯỚC khi sửa; `SetReturnDocument(options.After)` trả bản SAU. Không khớp thì `Decode` trả `mongo.ErrNoDocuments`.
- **Filter `nil` khớp field thiếu:** `bson.M{"deletedAt": nil}` khớp cả document có `deletedAt: null` lẫn document không có field đó. Nên document cũ (trước commit này) không cần backfill. Field Go là con trỏ `*time.Time` với tag `omitempty`: `nil` thì không ghi field.
- **409 Conflict / 204 No Content:** 409 = request đúng dạng nhưng xung đột với trạng thái hiện tại (invoice đã `sent`). 204 = thành công, không có body (DELETE).

### Làm gì

- `repo.Update`: một lệnh `FindOneAndUpdate` với filter `{_id, status: "created", deletedAt: nil}`, `$set` client, items, totalAmount, vatAmount, updatedAt.
- `repo.SoftDelete`: `UpdateOne` cùng guard filter, `$set deletedAt` + `updatedAt`. `MatchedCount == 0` nghĩa là không khớp.
- `repo.HardDelete`: `DeleteOne` với `{_id, status: "created"}`, cố ý KHÔNG có `deletedAt: nil` để dọn được cả invoice đã xoá mềm.
- `classifyMiss`: khi lệnh ghi không khớp gì, tra lại `findOne` để phân loại: không có (hoặc đã xoá mềm) là `ErrNotFound` (404), có nhưng status khác `created` là `ErrConflict` (409). Id sai dạng được chặn trước bởi `parseID` (400).
- `FindByID` và `buildFilter` (list + count) thêm `deletedAt: nil`, nên get/list/`meta.total` không thấy invoice đã xoá mềm.

### Cần nhớ

- Xoá mềm lần hai trên cùng invoice là 404 (đã "không tồn tại" với API).
- Chưa có index cho `deletedAt`: đủ ở quy mô học (comment trong plan, thêm khi dữ liệu lớn).
- Kiểm tra: `db.invoice.find({deletedAt: {$exists: true}})` trong `mongosh`. Chưa chạy được ở lần viết doc này (không có Mongo), xem phần chưa kiểm chứng trong report.
