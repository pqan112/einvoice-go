# PLAN — tiến độ học

Mở file này đầu mỗi buổi để biết: đã làm gì, đang ở đâu, làm gì tiếp. Cập nhật trong skill `commit-finish`.

## Trạng thái hiện tại

- **Commit đang làm:** chưa có (20 đã commit `db8c93e`).
- **Commit tiếp theo:** 20c (DI bằng `samber/do/v2`, làm sớm), rồi 20b (list invoice) hoặc 21 (Postgres), theo bạn chọn. Xem "Việc cần làm ở commit sau".

## Việc cần làm ở commit sau

- **Commit 22 (product API):** khi tạo invoice phải validate `productId` tồn tại (invoice service gọi product, hoặc kiểm tra qua client). NestJS bỏ qua bước này. Điểm cần làm: `TODO(commit 22)` trong `services/invoice/internal/app/modules/invoice/service.go`.
- **Chuyển wiring sang `samber/do/v2` (commit riêng, đề xuất 20c, sớm):** một service sau này có nhiều dependency nên `New` viết tay sẽ rối. Chốt: dùng `github.com/samber/do/v2` (v2.1.0, 2026-07-20, generics, không sinh code). Loại: `google/wire` (archived 2025-08-25), `uber-go/fx` và `dig` (reflection, `fx` kéo thêm zap trong khi repo dùng slog). Trước khi code: `go-researcher` kiểm tra API, Go version, dependency của `samber/do/v2` (chưa kiểm). Commit đó phải sửa mục "Why not: DI framework" trong `.claude/rules/architecture.md` và quy tắc "Dependency injection by constructor ... no DI framework" trong `.claude/rules/coding.md`; constructor `newX(deps...)` giữ nguyên, chỉ đổi phần nối ở `invoice.New` và `main.go`.
- **List API (pagination, filter, search, sort) cho invoice, product, user, ...:** làm ở commit sau, không thuộc commit 20. Thiết kế chung, viết một lần ở `libs/` (ví dụ `libs/listquery`) rồi mỗi service dùng lại:
  - Phân trang: `page` + `limit` (có giới hạn tối đa); response gồm `items` và `meta {page, limit, total, totalPages}`.
  - Sắp xếp: `sortBy` (chỉ nhận field trong whitelist của từng resource) + `sortOrder` (`asc` | `desc`); field lạ trả 400.
  - Lọc: theo field của từng resource (ví dụ invoice: `status`, khoảng `createdAt`).
  - Tìm kiếm: `q`, escape ký tự regex hoặc dùng text index.
  - Mongo (invoice): `Find` + `Skip/Limit/Sort` + `CountDocuments`, thêm index cho field sort/filter qua `EnsureIndexes`. Postgres (product, user): sqlc query có `LIMIT/OFFSET` + `COUNT`, `ORDER BY` chọn từ whitelist (không nối chuỗi từ input).
  - Vị trí gợi ý: invoice làm ngay sau commit 20 (có thể là commit 20b); product ở commit 22; user ở commit 26.
- Các chỗ NestJS còn thiếu: create chưa có auth (commit 31+), chưa có idempotency key, chưa có `supervisorId`/`fileUrl` (các commit sau).

## Roadmap

Roadmap (trạng thái và docs từng commit) nằm ở [commit-specs.md](../.claude/skills/commit-start/references/commit-specs.md) (source of truth). Sau mỗi commit: cập nhật bảng đó trước, rồi đồng bộ "Trạng thái hiện tại" và "Nhật ký" ở đây.

## Nhật ký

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
