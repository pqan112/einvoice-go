# PLAN — tiến độ học

Mở file này đầu mỗi buổi để biết: đã làm gì, đang ở đâu, làm gì tiếp. Cập nhật trong skill `commit-finish`.

## Trạng thái hiện tại

- **Commit đang làm:** 20 (xong, chờ commit).
- **Commit tiếp theo:** 20b (list invoice: pagination, filter, search, sort; xem "Việc cần làm ở commit sau") hoặc 21 (Postgres), theo bạn chọn.

## Quyết định chờ lưu

(Quyết định chưa lưu được vào memorygraph vì timeout. Trống = không có.)

- [decision] Commit 19: `libs/mongodb` (`Config` + `Connect` trả `*mongo.Client` của driver v2.11.0, không bọc); `Connect` tự ping vì `mongo.Connect` v2 không dial; `Disconnect` gọi tường minh sau `srv.Shutdown` (không `defer` vì `os.Exit`); compose hạ tầng chung `docker-compose.provider.yml` (mongo:9.0, cổng 27017, volume riêng), Makefile dùng `-f`; readiness check Mongo để commit 55. Tag: einvoice-go, decision.
- [decision] Database layout: Mongo không dùng công cụ migration (repository có `EnsureIndexes` idempotent, timestamps do repository set, không `$jsonSchema`); Postgres: `services/<svc>/db/{migrations,queries}` + `sqlc.yaml` + `internal/db/`. Loại golang-migrate (còn dùng driver Mongo v1) và goose (không có Mongo). Ghi ở architecture.md. Tag: einvoice-go, decision.
- [pitfall] Commit 19: `mongo.Connect` v2 không dial nên URI sai vẫn "thành công" cho đến khi ping; `Connect` lỗi ping phải `Disconnect` để không rò goroutine. Tag: einvoice-go, pitfall.

- [decision] Commit 18f (gộp 18g): `engine.Use(ProcessID, RequestLog, Recover)`, `Recover` tự viết (không `gin.Recovery`, nó nuốt `ErrAbortHandler`) và bỏ ghi 500 khi `c.Writer.Written()`; helper `WriteJSON/WriteError` nhận `*gin.Context`, `filters.Write(w,r)` giữ net/http cho proxy; Gin mode từ `LOG_LEVEL`; middleware dạng struct + method value, không lồng hàm. Tag: einvoice-go, decision.
- [pitfall] Commit 18f: `recover()` chỉ hoạt động khi gọi trực tiếp từ hàm bị `defer`; `c.Writer.Size()` là -1 khi chưa ghi. Tag: einvoice-go, pitfall.

- [decision] Commit 18e: `ProcessID()` là `gin.HandlerFunc` qua `engine.Use`, ID vẫn ở request context (không `c.Set`); docs bff tách thành `docsmodule.Register`. Tag: einvoice-go, decision.
- [pitfall] Commit 18e: `c.Request = WithContext` tạo request mới nên `RequestLog`/`Recover` ngoài engine mất process ID; cầu nối `ProcessIDFor` đọc header response, xóa ở 18f/18g. Tag: einvoice-go, pitfall.

- [decision] Commit 18d: proxy bff chạy trong Gin qua helper `serve(http.Handler)`; `/api/invoices/*` sâu hơn đi qua `NoRoute` vì wildcard cạnh `:id` làm Gin panic; sai method trả 404 (mux trả 405). Tag: einvoice-go, decision.

- [decision] Commit 18c: `health.Register` và `openapi.Register` nhận `gin.IRoutes` (dùng lại được cho group ở 18d), ghi bằng `c.JSON`/`c.Data`; proxy spec invoice ở bff ở lại mux đến 18d. Tag: einvoice-go, decision.

- [decision] Commit 18b: Gin v1.12.0 bọc ServeMux cũ qua `NoRoute` (strangler), middleware cũ bọc engine, `main.go` không đổi; dùng `c.Status(200)` + `mux.ServeHTTP`, không dùng `gin.WrapH(mux)`. Tag: einvoice-go, decision.
- [pitfall] Commit 18b: Gin đặt sẵn status 404 trước `NoRoute`, handler chỉ `Write` không `WriteHeader` sẽ trả body đúng nhưng status 404; build/vet/lint không bắt được. Tag: einvoice-go, pitfall.
- [decision] Cấu trúc module kiểu NestJS (`handler/service/repository/dto/<feature>.go`) ngay từ commit 20, bỏ 20a; Gin tách 18a–18g. Tag: einvoice-go, decision.

- [decision] Commit 18: thay decorator NestJS bằng cặp helper `WithProcessID`/`ProcessIDFrom` trong `libs/middlewares`; không viết helper `RequestParam` vì `r.PathValue` đủ và Gin (18a) đổi cách đọc param. Tag: einvoice-go, decision.

- [decision] Commit 17: `X-Process-Id` được gắn ở `processIDTransport` trong `libs/httpclient` (clone request, đọc từ ctx), không ở từng typed client; không tạo DTO request/response kiểu NestJS vì header + context + `dto.Response` đã đủ. Tag: einvoice-go, decision.
- [pitfall] Commit 17: `RoundTripper` không được sửa request của caller, phải `req.Clone` trước `Header.Set`; trước commit này `GET /api/invoices/{id}` qua typed client làm invoice sinh process ID mới. Tag: einvoice-go, pitfall.

- [decision] Commit 15: `libs/httpclient` (`Config` timeout 5s / dial 2s / idle conns 20 + `New`) chỉ lo timeout và transport, không có registry base URL (`INVOICE_URL` vẫn ở config từng service như NestJS); transport clone từ `DefaultTransport`; reverse proxy dùng chung `client.Transport` nhưng không dùng `Client.Timeout` (cắt stream); `Config` là field có tên `HTTPClient` trong bff config. Tag: einvoice-go, decision.

- [decision] Commit 14: typed client `libs/invoiceapi` (thư mục = tên package, không gạch), stdlib `net/http`, nhận `*http.Client` qua constructor; bff `GET /api/invoices/{id}` gọi client và bọc envelope lần hai, route khác vẫn qua proxy; timeout 5s hard-code ở bff (commit 15 chuyển sang `libs/httpclient`); lỗi upstream tạm trả 500 (proxy trả 502), map lỗi để sau; `Invoice{id,data}` là stub dùng chung bff/invoice. Tag: einvoice-go, decision.
- [pitfall] Commit 14: `r.PathValue` đã decode `%2F` nên phải `url.PathEscape(id)` trước `JoinPath`; `GET /api/invoices/{id}` thắng prefix `/api/invoices/` của proxy (mux chọn pattern cụ thể hơn); spec OpenAPI của bff phải ghi `/api/invoices/{id}` (bff không có `servers:`); `make kill` lỗi PowerShell ParserError ở `scripts/kill-ports.ps1` (chưa sửa). Tag: einvoice-go, pitfall.

- [decision] Commit 13: lỗi trả body kiểu NestJS `{message,statusCode,processId}` (dùng `dto.Response`), không RFC 9457; sentinel `libs/apperr` (404/409/400) + `libs/filters` (`Write`, `WriteError`, `Recover`); `Recover` nằm trong `RequestLog`, ném lại `http.ErrAbortHandler`; 5xx không lộ nguyên nhân; `RequestLog` chọn mức log theo status. Tag: einvoice-go, decision.
- [decision] Gỡ Jev/laya khỏi dự án (hook timeout vì model nạp lại ~15s > 10–12s). Tag: einvoice-go, decision.
- [pitfall] Commit 13: `ReverseProxy` dùng panic `http.ErrAbortHandler` có chủ ý, recover phải ném lại; `libs/dto` import `libs/middlewares` nên recover/writer phải ở `libs/filters` để tránh vòng import. Tag: einvoice-go, pitfall.

- [decision] Commit 12a: cấu trúc theo vai trò như NestJS: `libs/{middlewares,dto,config}`, mỗi service `internal/{config,app/app.go,app/modules/<x>}`; `app.New` ráp health, docs, modules và middleware, `main.go` chỉ chạy server. Bỏ `libs/httpx`. Tag: einvoice-go, decision.
- [pitfall] Commit 12a: mỗi thư mục Go là một package, tách thư mục buộc đổi package + import; `golangci-lint fmt` sửa gofumpt. Tag: einvoice-go, pitfall.

- [decision] Commit 12: envelope `Response[T]` + `WriteJSON` ở `libs/httpx`; chưa có endpoint dùng (commit 20 dùng đầu tiên); bỏ `duration` (RequestLog đã log); health giữ dạng terminus, proxy không bọc lần hai. Tag: einvoice-go, decision.
- [pitfall] Commit 12: header phải set trước `WriteHeader`; `omitempty` bỏ giá trị zero của kiểu cơ bản trong `Data T`. Tag: einvoice-go, pitfall.

- [decision] Commit 11: middleware ở `libs/httpx` (`ProcessID` + `RequestLog`, lồng tay, không `Chain`); process ID UUIDv7 từ package chuẩn `uuid` (Go 1.27.4); tái dùng `X-Process-Id` đến nếu là UUID hợp lệ để ID đi suốt bff → invoice, bff `Rewrite` gắn ID vào request và `ModifyResponse` xóa header trùng; một dòng log cuối request, không log body/query; health log Info. Tag: einvoice-go, decision.
- [pitfall] Commit 11: `ReverseProxy` copy header upstream bằng Add (header bị trùng nếu không xóa); writer bọc cần `Unwrap`; header phải set trước khi ghi response. Tag: einvoice-go, pitfall.

- [decision] Commit 10: docs bff dùng Swagger UI `urls` (dropdown bff | invoice), spec invoice proxy qua `/api/docs/invoice/openapi.yaml`, không gộp spec; log URL docs đầy đủ lúc khởi động ở cả hai service. Tag: einvoice-go, decision.
- [pitfall] Commit 10: dropdown cần `swagger-ui-standalone-preset.js` + `StandaloneLayout`; "Try it out" spec invoice gọi về origin bff (sửa ở commit 20); Git Bash `$!` không phải PID Windows. Tag: einvoice-go, pitfall.

- [decision] Commit 09: OpenAPI spec-first viết tay (`openapi.yaml` + `go:embed`), `libs/openapi.Register`, Swagger UI từ unpkg CDN ghim 5.36.0, `DOCS_ENABLED` mặc định true; bỏ huma v2.41.0 / swaggo v1.16.6 / oapi-codegen v2.9.0; bearer scheme để commit 27; xem lại drift spec ở commit 20. Tag: einvoice-go, decision.
- [pitfall] Commit 09: sửa file bằng python làm LF→CRLF, `grep $'\r'` có thể báo 0 sai, kiểm bằng `wc -c` vs `tr -d '\r' | wc -c`; NestJS `if (appConfig.isDev) return` tắt Swagger ở dev (ngược). Tag: einvoice-go, pitfall.

- [decision] Commit 08: `libs/config` (Base + generic `Load[T]`) dùng chung; PORT ở từng service; bff proxy `/api/invoices...` → invoice `/invoices...` bằng `httputil.ReverseProxy.Rewrite`; `/api` là hằng số bff; health ở `/health/*` gốc; bff chạy `go run`. Tag: einvoice-go, decision.
- [pitfall] Commit 08: coder không được `taskkill` theo tên image (có thể tắt air của user); `Rewrite` khác `Director` ở chỗ xoá `X-Forwarded-*` do client gửi, không phải hop-by-hop. Tag: einvoice-go, pitfall.
- [decision] Quy trình: `commit-finish` tự chạy sau khi coder xong/sửa lỗi xong (CLAUDE.md). Tag: einvoice-go, decision.

- [decision] Commit 07: config typed bằng caarlos0/env v11 + validator v10 + godotenv; mỗi service một `.env` + `.env.example`; env var thật thắng file (`godotenv.Load`); `APP_NAME` bắt buộc; `LOG_LEVEL` chuỗi + oneof; chưa có `libs/config` (chờ bff ở 08); `.env.shared` chỉ thêm khi trùng hạ tầng gây đau (~19–30). Tag: einvoice-go, decision.
- [pitfall] Commit 07: chạy binary ngoài gốc repo không thấy `.env` (đường dẫn tương đối); air `include_ext=["go"]` không theo dõi `.env`; Ctrl+C shutdown không test được qua script trên Windows. Tag: einvoice-go, pitfall.

- [decision] Commit 06: giữ checker Python cho commit-msg, không port sang Go; commit chỉ verify + docs, message `docs/...`. Tag: einvoice-go, decision.
- [pitfall] Commit 06: `python -m unittest .githooks/x.py` lỗi `Empty module name`, chạy thẳng file test; rule commitlint thật của NestJS ở `2de44d6`, không phải `a149e73`. Tag: einvoice-go, pitfall.
- [decision] Commit 05: gofumpt + goimports chạy qua `golangci-lint` v2 `formatters` (không cài gofumpt riêng); hook chạy `golangci-lint run` toàn module, sloglint kv-only. Tag: einvoice-go, decision.
- [pitfall] Commit 05: `golangci-lint fmt` không làm gì khi thiếu `.golangci.yml`; `filter-memories.py` copy từ Spring còn `PROJECT_TAG=einvoice-spring`. Tag: einvoice-go, pitfall.

- [decision] Commit 04: lib đầu tiên là `libs/health` (`health.Register(mux)`), 1 người dùng (invoice), bff ở commit 08 là người dùng thứ hai; không dùng `libs/constants` như NestJS. Tag: einvoice-go, decision.

- [decision] Commit 03: invoice dùng cổng 8081 (8080 để bff ở commit 08). Tag: einvoice-go, decision.
- [decision] Commit 03: health giống NestJS terminus: 3 probe `/health/liveness` (heap 150MB), `/readiness` (ping dependency, rỗng lúc này), `/startup`; không dùng `/health` đơn. Tag: einvoice-go, decision.
- [decision] Commit 03: ghim air bằng `go get -tool` (dependency gián tiếp chung go.mod), không `go install` toàn cục. Tag: einvoice-go, decision.
- [decision] Commit 03: giữ Go 1.27.4, không nâng 1.27.5 (supersede mục Review list cũ). Tag: einvoice-go, decision.
- [pitfall] Trên Windows air kill cưỡng bức (TASKKILL /F /T) nên graceful shutdown không chạy dưới air; kiểm tra bằng binary + Ctrl+C. Tag: einvoice-go, pitfall.

- [decision] Module path `github.com/pqan/einvoice` (khớp địa chỉ repo; bỏ `einvoice-go` ngắn). Tag: einvoice-go, decision.
- [decision] Bỏ agent `docs-writer`: coder viết topic doc `docs/go/`, main session viết `docs/lessons/` + PLAN. Tag: einvoice-go, decision.
- [pitfall] `go mod init` trên go1.27.4 ghi `go 1.27.4`, không có dòng `toolchain` (researcher nói sai là 1.26.0). Tag: einvoice-go, pitfall.

## Việc cần làm ở commit sau

- **Commit 22 (product API):** khi tạo invoice phải validate `productId` tồn tại (invoice service gọi product, hoặc kiểm tra qua client). NestJS bỏ qua bước này. Điểm cần làm: `TODO(commit 22)` trong `services/invoice/internal/app/modules/invoice/service.go`.
- **List API (pagination, filter, search, sort) cho invoice, product, user, ...:** làm ở commit sau, không thuộc commit 20. Thiết kế chung, viết một lần ở `libs/` (ví dụ `libs/listquery`) rồi mỗi service dùng lại:
  - Phân trang: `page` + `limit` (có giới hạn tối đa); response gồm `items` và `meta {page, limit, total, totalPages}`.
  - Sắp xếp: `sortBy` (chỉ nhận field trong whitelist của từng resource) + `sortOrder` (`asc` | `desc`); field lạ trả 400.
  - Lọc: theo field của từng resource (ví dụ invoice: `status`, khoảng `createdAt`).
  - Tìm kiếm: `q`, escape ký tự regex hoặc dùng text index.
  - Mongo (invoice): `Find` + `Skip/Limit/Sort` + `CountDocuments`, thêm index cho field sort/filter qua `EnsureIndexes`. Postgres (product, user): sqlc query có `LIMIT/OFFSET` + `COUNT`, `ORDER BY` chọn từ whitelist (không nối chuỗi từ input).
  - Vị trí gợi ý: invoice làm ngay sau commit 20 (có thể là commit 20b); product ở commit 22; user ở commit 26.
- Các chỗ NestJS còn thiếu: create chưa có auth (commit 31+), chưa có idempotency key, chưa có `supervisorId`/`fileUrl` (các commit sau).

## Roadmap

Chi tiết từng commit: [commit-specs.md](../.claude/skills/commit-start/references/commit-specs.md). Cùng số thứ tự với bản Spring Boot.

| # | Trạng thái | Doc |
| - | ---------- | --- |
| 01 | xong, chờ commit | [commit-01](lessons/commit-01-setup-tooling.md) |
| 02 | xong, chờ commit | [commit-02](lessons/commit-02-go-modules-basics.md), [go/02](go/02-go-modules-and-layout.md) |
| 03 | xong | [commit-03](lessons/commit-03-init-go-module.md), [go/02](go/02-go-modules-and-layout.md), [go/04](go/04-web-layer.md) |
| 04 | xong, chờ commit | [commit-04](lessons/commit-04-shared-libs-health.md), [go/02](go/02-go-modules-and-layout.md), [go/04](go/04-web-layer.md) |
| 05 | xong | [commit-05](lessons/commit-05-git-hooks-lint.md), [go/02](go/02-go-modules-and-layout.md) |
| 06 | xong | [commit-06](lessons/commit-06-commit-msg-hook.md), [go/02](go/02-go-modules-and-layout.md) |
| 07 | xong | [commit-07](lessons/commit-07-typed-config.md), [go/03](go/03-configuration.md), [go/02](go/02-go-modules-and-layout.md) |
| 08 | xong | [commit-08](lessons/commit-08-bff-shared-config.md), [go/03](go/03-configuration.md), [go/04](go/04-web-layer.md), [go/02](go/02-go-modules-and-layout.md) |
| 09 | xong | [commit-09](lessons/commit-09-openapi-docs.md), [go/04](go/04-web-layer.md) |
| 10 | xong | [commit-10](lessons/commit-10-bff-docs-aggregate.md), [go/04](go/04-web-layer.md) |
| 11 | xong | [commit-11](lessons/commit-11-http-middleware.md), [go/04](go/04-web-layer.md) |
| 12 | xong | [commit-12](lessons/commit-12-response-envelope.md), [go/04](go/04-web-layer.md) |
| 12a | xong | [commit-12a](lessons/commit-12a-folder-structure.md), [go/04](go/04-web-layer.md) |
| 13 | xong | [commit-13](lessons/commit-13-error-handler.md), [go/04](go/04-web-layer.md) |
| 14 | xong | [commit-14](lessons/commit-14-typed-client.md), [go/05](go/05-http-client.md) |
| 15 | xong | [commit-15](lessons/commit-15-httpclient.md), [go/05](go/05-http-client.md) |
| 16 | xong | [commit-16](lessons/commit-16-log-http-calls.md), [go/05](go/05-http-client.md) |
| 17 | xong | [commit-17](lessons/commit-17-process-id-propagation.md), [go/05](go/05-http-client.md) |
| 18 | xong | [commit-18](lessons/commit-18-context-helpers.md), [go/04](go/04-web-layer.md) |
| 18a | xong, chờ commit | [commit-18a](lessons/commit-18a-gin-from-scratch-guide.md), [setup/gin](setup/gin-from-scratch.md) |
| 18b | xong, chờ commit | [commit-18b](lessons/commit-18b-gin-engine.md), [go/04](go/04-web-layer.md) |
| 18c | xong, chờ commit | [commit-18c](lessons/commit-18c-gin-health-docs.md), [go/04](go/04-web-layer.md) |
| 18d | xong, chờ commit (chưa curl thật) | [commit-18d](lessons/commit-18d-gin-invoice-routes.md), [go/04](go/04-web-layer.md) |
| 18e | xong, chờ commit | [commit-18e](lessons/commit-18e-gin-processid.md), [go/04](go/04-web-layer.md) |
| 18f | xong, chờ commit (đã gộp 18g) | [commit-18f](lessons/commit-18f-gin-requestlog-recover.md), [go/04](go/04-web-layer.md) |
| 19 | xong, chờ commit | [commit-19](lessons/commit-19-mongodb-driver.md), [go/06](go/06-mongodb.md) |
| 20 | xong, chờ commit | [commit-20](lessons/commit-20-create-invoice-api.md), [go/06](go/06-mongodb.md) |
| 20a | bỏ | gộp vào 20: tách handler / service / repository ngay từ đầu, theo cấu trúc module NestJS |
| 21 | chưa làm |  |
| 22 | chưa làm |  |
| 23 | chưa làm |  |
| 24 | chưa làm |  |
| 25 | chưa làm |  |
| 26 | chưa làm |  |
| 27 | chưa làm |  |
| 28 | chưa làm |  |
| 29 | chưa làm |  |
| 30 | chưa làm |  |
| 31 | chưa làm |  |
| 32 | chưa làm |  |
| 33 | chưa làm |  |
| 34 | chưa làm |  |
| 35 | chưa làm |  |
| 36 | chưa làm |  |
| 37 | chưa làm |  |
| 38 | chưa làm |  |
| 39 | chưa làm |  |
| 40 | chưa làm |  |
| 41 | chưa làm |  |
| 42 | chưa làm |  |
| 43 | chưa làm |  |
| 44 | chưa làm |  |
| 45 | chưa làm |  |
| 46 | chưa làm |  |
| 47 | chưa làm |  |
| 48 | chưa làm |  |
| 49 | chưa làm |  |
| 50 | chưa làm |  |
| 51 | chưa làm |  |
| 52 | chưa làm |  |
| 53 | chưa làm |  |
| 54 | chưa làm |  |
| 55 | chưa làm |  |
| 56 | chưa làm |  |
| 57 | chưa làm |  |
| 58 | chưa làm |  |
| 59 | chưa làm |  |
| 60 | chưa làm |  |
| 61 | chưa làm |  |
| 62 | chưa làm |  |

## Nhật ký

- 2026-12-09 — **Commit 01:** copy bộ workflow từ `einvoice-spring-boot` sang Go: `CLAUDE.md`, `.claude/` (rules, skills, agents), `.githooks/`, tag memorygraph `einvoice-go`. Stack đề xuất: ServeMux (sau đó Gin ở 18a), mongo-driver v2, pgx + sqlc + goose, franz-go, grpc + buf, slog, DI thủ công.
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
- 2026-12-12 — **Commit 18c:** health và docs đăng ký lên Gin (`gin.IRoutes`, `c.JSON`/`c.Data`), mux chỉ còn route invoice và proxy. Docs go/04 + lesson 18c.
- 2026-12-12 — **Commit 18b:** `gin.New()` bọc mux cũ qua `NoRoute` ở bff và invoice (gin v1.12.0); gặp pitfall NoRoute đặt sẵn status 404. Docs go/04 + lesson 18b.
- 2026-12-12 — **Commit 18a:** docs hướng dẫn Gin từ đầu (`docs/setup/gin-from-scratch.md`), trả lời `internal/` ở go/02; tách Gin thành 18a–18g, bỏ 20a (layered ngay ở 20).
- 2026-12-12 — **Commit 18:** thêm `WithProcessID` cạnh `ProcessIDFrom` (context helper có kiểu, thay decorator NestJS). Docs go/04 + lesson 18.
- 2026-12-12 — **Commit 17:** `processIDTransport` trong `libs/httpclient` gắn `X-Process-Id` từ context vào mọi call đi ra, nên typed client giữ cùng process ID bff → invoice. Docs go/05 + lesson 17.
- 2026-12-12 — **Commit 16:** `loggingTransport` (RoundTripper) trong `libs/httpclient`, log mỗi call đi ra của bff. Docs go/05 + lesson 16.
- 2026-12-12 — **Commit 15:** `libs/httpclient` (`Config` + `New`, timeout/dial/pool qua env), bff tạo client một lần, typed client và reverse proxy dùng chung Transport. Docs go/05 + lesson 15.

## Review list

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
