# PLAN — tiến độ học

Mở file này đầu mỗi buổi để biết: đã làm gì, đang ở đâu, làm gì tiếp. Cập nhật trong skill `commit-finish`.

## Trạng thái hiện tại

- **Commit đang làm:** chưa có (28 xong, chờ commit).
- **Commit tiếp theo:** 29 (optimize claude refactor skill); từ 28 trở đi mỗi commit đổi route bff cũng cập nhật bff-mobile; 20p hoãn tới khi có Kafka. Auth cho AI agent (OAuth 2.1, DCR, MCP) để commit riêng sau.

## Việc cần làm ở commit sau

- **Podman (chốt khi lập commit 25):** máy đã chuyển từ Docker sang Podman; Makefile/docs đổi `docker compose` thành `podman compose` trong commit 25. Người dùng tự chạy `podman machine start` và kiểm tra provider của `podman compose`.

- **Bảo mật Postgres (chốt khi lập commit 25, `product` xong ở 25a):** trước đó `product` dùng superuser `postgres` và DB `einvoice`; commit **25a** đã chuyển sang DB `product` + tài khoản `product_app` (NOSUPERUSER, owner DB của mình), giống `user_app`. Giữ một container Postgres chung trong `docker-compose.provider.yml`; Dockerfile và compose từng service làm ở commit 60/62. `sslmode=disable` chỉ dùng local; production dùng `verify-full` và secret ngoài compose.

- **Hướng dài hạn (chốt 2026-12-15):** 22a dùng sync + batch endpoint để tránh N call; sau này chuyển phần validate/đặt hàng sang saga (commit 52).

- **List API (pagination, filter, search, sort) cho invoice, product, user, ...:** làm ở commit sau, không thuộc commit 20. Thiết kế chung, viết một lần ở `libs/` (ví dụ `libs/listquery`) rồi mỗi service dùng lại:
  - Phân trang: `page` + `limit` (có giới hạn tối đa); response gồm `items` và `meta {page, limit, total, totalPages}`.
  - Sắp xếp: `sortBy` (chỉ nhận field trong whitelist của từng resource) + `sortOrder` (`asc` | `desc`); field lạ trả 400.
  - Lọc: theo field của từng resource (ví dụ invoice: `status`, khoảng `createdAt`).
  - Tìm kiếm: `q`, escape ký tự regex hoặc dùng text index.
  - Mongo (invoice): `Find` + `Skip/Limit/Sort` + `CountDocuments`, thêm index cho field sort/filter qua `EnsureIndexes`. Postgres (product, user): sqlc query có `LIMIT/OFFSET` + `COUNT`, `ORDER BY` chọn từ whitelist (không nối chuỗi từ input).
  - Vị trí gợi ý: invoice làm ngay sau commit 20 (có thể là commit 20b); product ở commit 22; user ở commit 26.
- **Giảm boilerplate Gin, code dễ đọc hơn (chốt 2026-12-14, áp dụng dần ở các commit sau, mỗi commit một mục):** giữ Gin, không đổi framework (Go không có framework chuẩn như NestJS). Thư viện chưa kiểm version: chạy `go-researcher` trước khi dùng.
  1. Dùng `binding:"..."` tag của Gin (`ShouldBindJSON`, `ShouldBindQuery` với tag `form`, `ShouldBindUri`) thay cho validate tay từng field.
  2. Query string: `google/go-querystring` (tag `url:"page,omitempty"` + `query.Values(req)`) thay cho `.Values().Encode()` set từng key.
  3. Handler trả `error`: `type HandlerFunc func(*gin.Context) error` + `Wrap`, map error ra response ở một chỗ (nối vào `libs/filters`). Thêm `Bind[T]` generic gộp bind + validate.
  4. Tách `doJSON`/`encodeBody` trong `libs/httpclient` theo SRP: `buildRequest`, `send`, `decode` (có nhánh 204), `mapError`. Hoặc thay bằng `go-resty/resty`.
  5. Mỗi module một `routes.go` (mọi method + path + handler + middleware ở một chỗ); mỗi service `consumers.go` / `producers.go` (topic là const ở một chỗ, comment một dòng nói consume gì, làm gì).
  6. `docs/FLOW.md`: luồng invoice → PDF → Cloudinary → Stripe → Kafka → webhook, mỗi bước trỏ tới `file:func`.
  7. Khi tới commit Kafka: thử `ThreeDotsLabs/watermill` (router.AddHandler cho thấy consume và publish trên một dòng). Muốn lifecycle kiểu `@Module`: cân nhắc `uber-go/fx` (repo đang dùng `samber/do`, xem commit 20c).
  Roadmap: các mục trên đã thành commit 20m (1-2), 20n (4), 20o (3, 5 phần routes), 20p (5 phần consumers, 6, 7), 20q (8) trong `commit-specs.md`, trạng thái `todo`.
  8. Để sau cùng, bước lớn: `huma` (adapter `humagin`, handler có kiểu, OpenAPI sinh từ struct) hoặc `oapi-codegen` (spec-first, thay `libs/invoiceapi` viết tay). Không dùng sớm vì che phần Go thuần đang học.
- Các chỗ NestJS còn thiếu: create chưa có auth (commit 31+), chưa có idempotency key, chưa có `supervisorId`/`fileUrl` (các commit sau).

## Roadmap

Roadmap (trạng thái và docs từng commit) nằm ở [commit-specs.md](../.claude/skills/commit-start/references/commit-specs.md) (source of truth). Sau mỗi commit: cập nhật bảng đó trước, rồi đồng bộ "Trạng thái hiện tại" và "Nhật ký" ở đây.

## Nhật ký

- 2026-12-19 — **Commit 28:** `services/bff-mobile` (:8085) có Swagger riêng, `GET /api/products` trả `MobileProduct` (bỏ `description`, `createdAt`, `updatedAt`) qua `libs/productapi` + `listquery`; bootstrap copy từ bff; quy ước bff-mobile cập nhật theo từng commit. `make check` xanh, chưa chạy live.
- 2026-12-19 — **Commit 27:** `services/authorizer` (:8084) tạo/xoá user Keycloak qua Admin REST (`x/oauth2/clientcredentials`); Keycloak 26.8.2 chạy trên Postgres DB `keycloak` + `keycloak_app`, realm import từ `docker/keycloak/realm-einvoice.json`; user `POST /users` nhận `password` (min 3), thứ tự: kiểm email -> tạo Keycloak -> insert `keycloak_id` (goose 00004) -> lỗi insert thì xoá Keycloak một lần (`shortcut:` tới saga 52). `make check` xanh, chưa chạy live. Lesson 27.
- 2026-12-19 — **Commit 26:** user API trong `services/user` (`users`, `user_roles`, goose 00003): create trong một transaction (`pgx.BeginFunc` + `WithTx`), get, list (listquery); email unique `lower(email)` → 409, role lạ → 400; roles = role id, chưa password (commit 27); bff `/api/users` + `libs/userapi` client + `USER_URL`. `make check` xanh, chưa chạy live. Lesson 26.
- 2026-12-19 — **Commit 25a:** `product` chuyển sang DB `product` + role `product_app` (NOSUPERUSER, owner DB của mình, `REVOKE CONNECT FROM PUBLIC`), thêm vào `docker/postgres/init/01-databases.sql`; đổi `POSTGRES_URL` ở `.env.example`/`.env`. Không đổi code Go. Light path. `make check` xanh, chưa chạy live (bạn tự chạy `make db-init` hai lần, `make run-product`). Dữ liệu cũ trong `einvoice` không sang. Lesson 25a.
- 2026-12-18 — **Commit 25:** service `services/user` (cổng 8083, DB riêng `user`, role Postgres `user_app` least privilege); 3 bảng `roles`/`permissions`/`role_permissions`, seed bằng migration (administrator 21, accountant 6); `GET /roles`, `GET /roles/:id` nội bộ, DTO `libs/userapi`; init DB bằng `docker/postgres/init` + `make db-init`; Postgres bind `127.0.0.1`; Docker → Podman. Giữ sqlc (không ORM). `make check` xanh, chưa chạy live. Lesson 25.
- 2026-12-18 — **Commit 24:** typed client map lỗi transport: timeout → `apperr.ErrTimeout` (504), lỗi kết nối → `apperr.ErrUnavailable` (502), message cố định, giữ envelope (không dùng problem+json, RFC 9457 mục 4). Map 4xx đã có từ 20n/22. Upstream 5xx vẫn 500, `checkProducts` giữ nguyên. `make check` xanh, chưa chạy live. Lesson 24.
- 2026-12-15 — **Commit 23:** dọn nhất quán: invoice `Edit` → `Update` ở mọi nơi (kể cả operationId/schema Swagger bff), gom const `middlewares.MaxBodyBytes`, `openapi.DocsPath`, `invoicemodule.InvoicesPath`, `defaultSortKey`, đưa invoice giống product, sửa comment sai. Bỏ qua: server/shutdown lặp ở 3 `main.go`, đổi thứ tự method. Reviewer PASS ngay vòng đầu. `make check` xanh, chưa chạy live. Lesson 23.
- 2026-12-15 — **Commit 22b:** skill `microservice-best-practice` (whitelist nguồn, gọi `go-researcher`, format Pattern/Rule/Source/Here/Trade-off, không nguồn thì "no source"); thêm một dòng vào `go-researcher.md` và `planner.md`. Light path, chỉ tooling. `make check` xanh, chưa thử skill thật. Lesson 22b.
- 2026-12-15 — **Commit 22a:** invoice kiểm `productId` khi tạo/sửa qua product `POST /products/lookup` (batch, sqlc `= ANY($1::uuid[])`, `productapi.GetProducts`), dedupe + một cuộc gọi; name/price vẫn từ client; không tìm thấy → 400 `items[i].productId`, product sập → 500 (`shortcut:`). Bạn chọn batch thay N call, sau này sang saga. Reviewer PASS sau 1 vòng sửa (không `%w` lỗi upstream). `make check` xanh, chưa chạy live. Lesson 22a.
- 2026-12-15 — **Commit 20q:** bff chuyển 10 route sang huma v2.41.0 (`humagin`), OpenAPI sinh từ struct, xóa `openapi.yaml` và `invoice.openapi.yaml` (không còn yaml tay, không còn dropdown). `libs/filters/huma.go` ghi đè lỗi huma về envelope; `errors[]` = `{field, rule, message}` (rule ngắn, bỏ tiền tố `body.`/`query.`/`path.`, message mặc định theo rule; huma không có message tùy chỉnh theo field). Health không còn trong spec. Reviewer PASS sau 1 vòng sửa. `make check` xanh, coder chạy live bff trên 18080. Lesson 20q.
- 2026-12-15 — **Commit 22:** product CRUD + list phân trang (`services/product/internal/modules/product`, sqlc: sort bằng `CASE`, search `strpos`), xóa mềm `deleted_at` + `?hard=true` (migration 00002, unique index một phần trên `sku`), `libs/productapi`, bff `/api/products`, `DoJSON` chuyển sang `libs/httpclient`. `productId` của invoice hoãn sang 22a; OpenAPI vẫn yaml tay, huma (20q) ngay sau. Reviewer PASS sau 1 vòng sửa. `make check` xanh, chưa chạy live. Lesson 22.
- 2026-12-15 — **Commit 21a:** `internal/app/modules/` → `internal/modules/` ở bff và invoice, `internal/app/app.go` giữ lại (wiring); đảo lựa chọn của 12a. Cập nhật `coding.md`, docs go/04-06, comment `infra.go`. `make check` xanh, chưa chạy live, light path (không planner/reviewer). Lesson 21a.
- 2026-12-09 — **Commit 01:** dựng bộ workflow: `CLAUDE.md`, `.claude/` (rules, skills, agents), `.githooks/`, tag memorygraph `einvoice-go`. Stack đề xuất: ServeMux (sau đó Gin ở 18a), mongo-driver v2, pgx + sqlc + goose, franz-go, grpc + buf, slog, DI thủ công.
- 2026-12-09 — **Commit 02:** topic doc `docs/go/02-go-modules-and-layout.md` (modules, `go.mod`, `internal/`, toolchain, lab thật go1.27.4). Chốt module path `github.com/pqan/einvoice`; xoá agent `docs-writer` (coder viết topic doc, main viết lesson + PLAN).

- 2026-12-09 — **Commit 03:** `go.mod` (`github.com/pqan/einvoice`, `go 1.27.4`), `go.sum`, service `services/invoice/cmd/invoice` (ServeMux, 3 probe `/health/liveness|readiness|startup` giống NestJS terminus, graceful shutdown), air ghim bằng `go get -tool`. Giữ Go 1.27.4.
- 2026-12-10 — **Commit 04:** `libs/health` (`health.Register(mux)`) chuyển từ `services/invoice/cmd/invoice/health.go`, hành vi không đổi; ngoại lệ luật 2+ service (bff ở commit 08). Docs: Q về require/indirect, goroutine/channel/select, make, buffer.

- 2026-12-10 — **Commit 05:** `.golangci.yml` (gofumpt + goimports + linters thêm, sloglint kv-only), pre-commit chạy `golangci-lint run` (chặn), sửa `PROJECT_TAG` trong `filter-memories.py`. Không cần cài gofumpt riêng.

- 2026-12-10 — **Commit 06:** kiểm tra và ghi tài liệu hook `commit-msg` (Python checker, rule NestJS `2de44d6`); không đổi code hook. Diff chỉ có docs.

- 2026-12-10 — **Commit 07:** config typed cho invoice (`services/invoice/internal/config`, caarlos0/env + validator + godotenv), `.env.example`, fail fast trong `main.go`; topic doc `docs/go/03-configuration.md`. Mỗi service một `.env`; chưa tách `libs/config`.

- 2026-12-10 — **Commit 08:** `libs/config` dùng chung (Base + `Load[T]`), service `bff` (cổng 8080) với `httputil.ReverseProxy` chuyển `/api/invoices...` sang invoice. Docs go/02, 03, 04. Thêm quy tắc tự chạy `commit-finish` vào CLAUDE.md.

- 2026-12-10 — **Commit 09:** OpenAPI 3.1 viết tay mỗi service (`internal/apidocs`, `go:embed`), `libs/openapi.Register` (`/openapi.yaml` + `/docs` Swagger UI qua CDN), `DOCS_ENABLED`. Không thêm dependency Go; bỏ huma/swaggo/oapi-codegen.

- 2026-12-10 — **Commit 10:** `libs/openapi.Register` nhận thêm `Link`; trang `/api/docs` của bff có dropdown bff | invoice (spec invoice proxy qua `/api/docs/invoice/openapi.yaml`); log URL docs lúc khởi động ở bff và invoice.

- 2026-12-10 — **Commit 11:** `libs/httpx` (`ProcessID` + `RequestLog`) trong cả invoice và bff; process ID UUIDv7 đi suốt bff → invoice qua header `X-Process-Id` (bff proxy gắn ID, xóa header trùng ở response); một dòng log mỗi request. Không thêm dependency.
- 2026-12-14 — **Commit 20f:** tiền bằng `int64` cents: `calcAmounts` (hàm thuần) làm tròn VAT theo đơn giá (half up, `shopspring/decimal` `DivRound`) rồi nhân quantity, `item.total` là gross, `totalAmount` gồm VAT, thêm `subtotal` (tính ở `toResponse`, không lưu), nên Stripe `unit_amount = total/quantity` khớp tổng. Không migration; bỏ debug log "client total ignored". Docs go/06 + lesson 20f.
- 2026-12-14 — **Commit 20l:** `PUT /invoices/:id` (`EditInvoiceRequest`, không có PATCH) và `DELETE` (xóa mềm mặc định, `?hard=true` xóa hẳn, 204), chỉ khi `created` (else 409); một filter guard + `classifyMiss`; bff gọi qua `doJSON` trong `libs/invoiceapi`. Cuối buổi chuyển cả `POST` sang typed client (`CreateInvoice`, `doJSON` nhận 201); proxy chỉ còn cho `NoRoute`. Docs go/05, go/06 + lesson 20l. Chưa chạy live.
- 2026-12-12 — **Commit 18c:** health và docs đăng ký lên Gin (`gin.IRoutes`, `c.JSON`/`c.Data`), mux chỉ còn route invoice và proxy. Docs go/04 + lesson 18c.
- 2026-12-12 — **Commit 18b:** `gin.New()` bọc mux cũ qua `NoRoute` ở bff và invoice (gin v1.12.0); gặp pitfall NoRoute đặt sẵn status 404. Docs go/04 + lesson 18b.
- 2026-12-12 — **Commit 18a:** docs hướng dẫn Gin từ đầu (`docs/setup/gin-from-scratch.md`), trả lời `internal/` ở go/02; tách Gin thành 18a–18g, bỏ 20a (layered ngay ở 20).
- 2026-12-12 — **Commit 18:** thêm `WithProcessID` cạnh `ProcessIDFrom` (context helper có kiểu, thay decorator NestJS). Docs go/04 + lesson 18.
- 2026-12-12 — **Commit 17:** `processIDTransport` trong `libs/httpclient` gắn `X-Process-Id` từ context vào mọi call đi ra, nên typed client giữ cùng process ID bff → invoice. Docs go/05 + lesson 17.
- 2026-12-12 — **Commit 16:** `loggingTransport` (RoundTripper) trong `libs/httpclient`, log mỗi call đi ra của bff. Docs go/05 + lesson 16.
- 2026-12-12 — **Commit 15:** `libs/httpclient` (`Config` + `New`, timeout/dial/pool qua env), bff tạo client một lần, typed client và reverse proxy dùng chung Transport. Docs go/05 + lesson 15.

## Review list

- Commit 27: chưa chạy live (Podman tắt). Cần: `make db-init` (volume cũ không chạy lại init, thiếu DB `keycloak`), `make up`, rồi kiểm tay: realm import, token `client_credentials`, create user 201 + `Location`, trùng 409, delete 204 rồi 404, Keycloak boot với `KC_DB=postgres`. Dạng JSON service account trong realm file và user-profile mặc định của Keycloak 26 (có thể đòi field) chưa kiểm. `make keycloak-reset` chưa chạy. Lỗ hổng: authorizer timeout sau khi Keycloak đã tạo user thì user mồ côi, retry gặp 409. `.claude/agent-memory/planner/*` bị sửa (planner tự ghi nhớ).

- Commit 26: chưa chạy live (các bước ở mục Quan sát lesson 26). Chưa kiểm: goose áp 00003, rollback khi role lạ, 409 với email khác hoa/thường, `roles: []`, `sortBy` lạ → 400. `.claude/agent-memory/planner/*` bị sửa (planner tự ghi nhớ).

- Commit 25: chưa chạy live (bạn tự chạy, các bước ở mục Quan sát lesson 25). Chưa kiểm: `\gexec` + `format('%I'/'%L')` trong `01-databases.sql`, `user_app` tạo bảng được bằng goose, mount `/docker-entrypoint-initdb.d` trên Podman WSL, `podman compose` dùng provider nào. `.claude/agent-memory/planner/*` bị sửa (planner tự ghi nhớ).

- Commit 24: chưa chạy live. Invoice dừng → `GET /api/invoices/<24-hex>` 502; `INVOICE_URL=http://10.255.255.1:8080` → 504 sau ~2s; mỗi lần chỉ một dòng log `outbound http call failed`; id lạ vẫn 404; route proxy khi invoice dừng vẫn 502.

- Commit 23: chưa chạy live. Kiểm `PUT /api/invoices/{id}` 200, `/api/openapi.yaml` có `updateInvoice` + `UpdateInvoiceRequest`, `/api/docs` ra Swagger UI, lỗi PUT có prefix `update invoice:` (chưa rõ có lộ ra message 4xx không).

- Commit 22b: chưa thử skill thật. Lần đầu `planner` gặp câu hỏi kiến trúc (commit 52 saga), kiểm nó gọi skill, `go-researcher` (haiku) đọc được các trang whitelist và trả đủ URL.

- Commit 22a: chưa chạy live (các bước curl ở mục Quan sát của lesson 22a). Chưa kiểm: query `= ANY($1::uuid[])` trên Postgres thật, id chữ hoa, route `/products/lookup` không đụng `/products/:id`, `//nolint:errorlint` ở `checkProducts`.

- Commit 20q: chưa mở Swagger UI trên trình duyệt ("Try it out" với `servers: /api`). Chưa kiểm: POST bỏ `description` sản phẩm (pointer + `required:"false"`), lớp nào trả 413 (huma hay `BodyLimit`). Bảng map message huma ở `libs/filters/huma.go` phải kiểm lại khi nâng huma. `.claude/agent-memory/planner/*` bị sửa (planner tự ghi nhớ), commit riêng hoặc cùng.

- Commit 22: chưa chạy live. Các bước curl ở mục Quan sát của lesson 22. Chưa kiểm: migration 00002 trên Postgres thật (tên constraint `products_sku_key`), `ORDER BY CASE` + `strpos`, `openapi.yaml` hợp lệ (chưa parse), route invoice sau khi chuyển `DoJSON` (error prefix đổi thành `httpclient:`). `deleted_at` sinh `pgtype.Timestamptz`.

- Commit 21: chưa chạy live. Chạy `make up`, `make run-product` (log migration version 1), `make psql` rồi `\dt` thấy `products` + `goose_db_version`; chạy lần hai không áp dụng lại; tắt Postgres rồi chạy product phải thoát lỗi; `make sqlc` hai lần không diff. Chưa kiểm: bind mount hay named volume cho `postgres_data` (đang dùng named volume).

- Commit 20o: chưa chạy live (`make run-all`): POST `{}` → 400 có `errors`; `GET /api/invoices/abc` → 400; id lạ → 404; DELETE → 204 không body; body > 1 MiB → 413.
- Commit 20n: chưa chạy live (`make run-all`): GET 200, GET id lạ 404, POST 201, PUT trên SENT 409, DELETE 204, log outbound còn `process_id`.

- Commit 20m: chưa chạy live: `GET /api/invoices/abc` → 400 field `id`; `?createdTo=` rỗng không gửi `0001-01-01`; DELETE không gửi `hard`; id viết hoa nay 400.

- Commit 20g: chưa chạy live. Kiểm: POST body > 1 MiB qua bff (nhánh 413 của proxy `invoice.go`), tên field `items[0].productId` trong `errors`, `client.name` `"   "` -> rule `notblank`, GET route lạ -> envelope, `golangci-lint` không báo `_ = c.Error(err)` (đã xanh).

- Commit 20l: chưa chạy live (Docker tắt): PUT recompute, 400/404/409, DELETE 204, xóa mềm ẩn khỏi get/list/`meta.total`, `?hard=true` xóa cả doc đã xóa mềm. Kiểm `bson.M{"deletedAt": nil}` khớp doc cũ không có field. POST qua bff: tạo phải ra 201 và body bff giống trước (typed client thay proxy). Sau reviewer FAIL chỉ sửa comment + `c.Status(204)` nên chưa chạy lại reviewer. `.claude/agents/planner.md` đã sửa từ trước, đừng add chung với 20l.

- Commit 20f: chưa chạy live (Docker tắt): drop collection `invoice` rồi POST `unitPrice 1000, vatRate 10, quantity 3` -> `3300/300/3000`, `unitPrice 999` -> `3297/300/2997`; PUT cùng số; `subtotal` hiện ở Swagger của bff. Đọc `calcAmounts` trong `service.go`.

- Commit 20j: chưa chạy live (`make run-all` + curl ở mục Quan sát của lesson). Chưa kiểm `?createdTo=` rỗng không lọc nhầm.

- Commit 20h: chưa kiểm tay: sửa `.env` khi `make dev` chạy, air có restart không; reviewer chưa chạy (light path).

- Commit 20k: tự chạy `make run-all`, curl POST/GET xem màu; Ctrl+C có dừng cả hai service không (chưa kiểm); `make kill` hết lỗi parse. Reviewer/planner chưa chạy cho commit này.

- Commit 20b: chưa kiểm tay: Swagger "Try it out" của GET list, restart invoice lần 2 (EnsureIndexes idempotent), biên inclusive của `createdFrom`/`createdTo`.

- Commit 20i: tự chạy `go run ./services/invoice/cmd/invoice` (không air) và bff: POST/GET, xem log vẫn có `service=...` và `process_id` (logger mặc định), Ctrl+C ("shutting down" → "stopped"). Chưa chạy live; reviewer chưa chạy cho phần bỏ logger param.

- Xác nhận stack Go trước commit 03 (sqlc vs GORM, franz-go vs kafka-go). Đã chốt: Go thuần (ServeMux) trước, commit 18a đổi sang Gin, không dùng Fiber.
- Commit 09: mở `http://localhost:8081/docs` và `http://localhost:8080/api/docs` trên trình duyệt (cần internet), bấm "Try it out" liveness; dán YAML vào editor.swagger.io; coder chưa kiểm hai việc này. Air của bạn đang giữ 8081 nên kiểm `DOCS_ENABLED=false` chạy trên 18081.
- Commit 10: mở `http://localhost:8080/api/docs` trên trình duyệt, đổi spec bằng dropdown; "Try it out" của spec invoice gọi về bff (giới hạn đã biết, sửa ở commit 20). Coder chưa kiểm dropdown trên trình duyệt.
- Commit 11: chạy `curl -i http://localhost:8080/api/invoices` với bff + invoice đang chạy, xem một header `X-Process-Id` và cùng `process_id` ở log hai service; coder kiểm trên 18080/18081 vì air của bạn đang giữ 8080/8081. Client vẫn chọn được UUID hợp lệ làm process ID (chấp nhận; siết sau nếu cần).
- Go giữ 1.27.4 (quyết định ở commit 03, không nâng 1.27.5).
- Commit 08: restart air nếu invoice bị tắt (coder `taskkill` theo tên); tự kiểm `curl -i localhost:8080/api/invoices` → 404 khi invoice chạy; đoạn server + shutdown lặp ở hai `main.go`.
- Commit 03: bạn tự chạy thử `go tool air` (sửa `main.go`, lưu, xem build lại) và `bin/invoice.exe` + Ctrl+C (xem log `shutting down`, `stopped`); coder chưa kiểm chứng được hai việc này.
- 2026-12-13 — **Commit 18d:** route invoice và proxy bff chuyển sang Gin (group `/api`, `:id`, `NoRoute` cho path sâu), xóa ServeMux khỏi cả hai service. Chưa curl thật. Docs go/04 + lesson 18d.
- 2026-12-13 — **Commit 18e:** ProcessID thành Gin middleware (`engine.Use`), cầu nối `ProcessIDFor` cho RequestLog/Recover, tách `docsmodule.Register` khỏi bff `app.go`. Đã curl thật. Docs go/04 + lesson 18e.
- 2026-12-13 — **Commit 18f (gộp 18g):** RequestLog và Recover thành Gin middleware, helper nhận `*gin.Context`, Gin mode từ `LOG_LEVEL`, xóa `ProcessIDFor` và `statusRecorder`. Đã curl thật kể cả panic. Docs go/04 + lesson 18f.
- 2026-12-13 — **Commit 19:** `libs/mongodb` (Connect + ping), invoice kết nối Mongo lúc khởi động, `docker-compose.provider.yml`, quy ước database layout trong architecture.md. Đã chạy thật (up, kết nối, Mongo tắt, URI rỗng); Ctrl+C chưa kiểm tra tay. Docs go/06 + lesson 19.
- 2026-12-13 — **Commit 20:** module invoice layered (controller/service/repo/dto), `POST /invoices` + `GET /invoices/:id` trên Mongo, server tự tính tiền (int64), typed client map 404/400 sang `apperr`, Swagger chỉ còn trang bff (`RegisterSpec`). Đã thử tay trên Swagger; chưa có test. Docs go/06 + lesson 20.
- 2026-12-13 — **Commit 20c (bỏ):** thử `samber/do/v2` cho invoice + bff, hoàn tác vì +217/-42 dòng so với ~10 dòng wiring tay (`do` không auto-wire). Giữ wiring tay; ghi trong rules, go/04 và lesson 20c.
- 2026-12-13 — **Commit 20b:** `libs/listquery` (Params, Page[T], ResolveSort) + `GET /invoices` (page/limit, sort whitelist, filter status/ngày, search `q` escape regex, index `createdAt`); thêm `StatusSent`/`StatusPaid`; bff pass-through (typed client dời sang 20j). Đã curl thật; `make check` xanh. Docs go/04, go/06 + lesson 20b.
- 2026-12-13 — **Commit 20i:** struct `infra.Infra{Logger, DB}` + `invoice.New(ctx, deps)`, thay 20c; Go +35/−13 (so với +217/−42 của samber/do). `make check` xanh, chưa chạy thật. Docs go/04 + lesson 20i.
- 2026-12-14 — **Commit 20i (bổ sung):** bỏ tham số `logger` ở mọi tầng (invoice, bff, `libs/filters`, `libs/middlewares`, `libs/httpclient`): `main.go` gọi `slog.SetDefault(logger)`, file gọi thẳng `slog.*`; `Infra` chỉ còn `DB`; bỏ attr `component`, chỗ cần thêm `"at"`; đổi `coding.md`. `make check` xanh, chưa chạy live. Docs go/04 (mục "Cập nhật 20i") + lesson 20i.
- 2026-12-14 — **Commit 20j:** bff `GET /api/invoices` qua `invoiceapi.ListInvoices` + handler riêng (bind/validate ở bff), `ListQuery` dùng chung ở `libs/invoiceapi`, `getJSON[T]` generic; POST vẫn proxy. Tách 20l cho PUT/PATCH/DELETE. `make check` xanh, chưa chạy live. Docs go/04, go/05 + lesson 20j.
- 2026-12-14 — **Commit 20h:** `dto.Response.Data` bỏ `omitempty` (giữ `0`/`false`/`""`; data nil ra `null`), `.air.toml` thêm `env` vào `include_ext`. Docs go/04 mục 20h.
- 2026-12-14 — **Commit 20k:** `make run-all` (`scripts/run-all.ps1` + `color-go.ps1`) chạy invoice + bff cùng lúc, log tô màu theo level/service; thêm log DEBUG `invoice.service`/`invoice.repo`; sửa `kill-ports.ps1` (= 20d). `make check` xanh, chưa chạy live. Lesson 20k.
- 2026-12-14 — **Commit 20g:** một đường lỗi: handler `_ = c.Error(err)`, middleware `filters.Errors()` ghi envelope (`WriteError` thành unexported); `BindJSON`/`BindQuery`; lỗi validate 400 có `errors:[{field,rule}]`; NoRoute 404 trả envelope; validator `notblank`; `BodyLimit` 1 MiB (413); thêm max length và `productId` uuid. Reviewer PASS sau 1 vòng sửa. `make check` xanh, chưa chạy thật. Docs go/04 + lesson 20g.
- 2026-12-14 — **Commit 20m:** `go-querystring v1.2.0` thay `ListQuery.Values()` và `?hard=true` viết tay; `invoiceapi.IDParam` + `filters.BindURI` (tag `uri`, `mongodb`) ở bff và invoice; `CreatedFrom/To` thành `time.Time`; rule mới no-magic trong `coding.md`. Reviewer PASS sau 1 vòng sửa (hằng tag name). `make check` xanh, chưa chạy live. Lesson 20m.
- 2026-12-14 — **Commit 20n:** tách `doJSON` trong `libs/invoiceapi/do.go` thành `buildRequest`, `send`, `decode[T]`, `mapError`; hành vi không đổi. Bỏ resty (không generic, thêm dependency), code ở lại `invoiceapi` (helper chung ở `httpclient` khi có productapi, commit 22). Reviewer PASS sau 1 vòng sửa (`ctx` cho `send`, 3 comment). `make check` xanh, chưa chạy live. Lesson 20n.
- 2026-12-14 — **Commit 20o:** `libs/filters/handler.go`: `HandlerFunc`, `Wrap`, một `Bind[T]` nhận method value (thay `BindJSON/URI/Query`); controller invoice và bff trả `error`; `routes.go` ở hai module, bff `Register(r, client)`. bff giữ closure factory. Reviewer PASS sau 1 vòng sửa (comment). `make check` xanh, chưa chạy live. Lesson 20o.
- 2026-12-14 — **Commit 21:** `libs/postgres` (Connect: pgxpool + Ping; Migrate: goose thư viện + embed.FS + session locker), service `services/product` (cổng 8082, chưa có module), migration `products` + query `GetProduct` (sqlc v1.31.1 qua `go run`), `postgres:18-alpine` trong compose, Makefile `run-product`/`sqlc`/`psql`. Quyết định: migration chạy lúc khởi động, `price bigint`, không pgadmin (DBeaver). Coder tự thêm network compose `einvoice` ngoài plan, đã bỏ. Reviewer PASS sau 1 vòng sửa. `make check` xanh, chưa chạy live. Lesson 21.
