# Web layer: net/http, health probe, graceful shutdown

> Commit 03 viết: ServeMux, `http.Server`, goroutine + channel, `signal.NotifyContext`, `Shutdown`, air, 3 health probe. Commit 04: chuyển 3 probe sang `libs/health`. Các phần khác bổ sung ở commit sau.

## Thuật ngữ (đọc trước)

- **ServeMux**: bộ định tuyến của `net/http`, map "method + đường dẫn" tới handler. Giống bảng chỉ dẫn ở quầy lễ tân.
- **Handler**: hàm `func(w http.ResponseWriter, r *http.Request)` xử lý một request.
- **Goroutine**: hàm chạy song song, rất nhẹ, tạo bằng `go f()`. Giống thêm một nhân viên làm việc riêng.
- **Channel**: ống truyền giá trị giữa goroutine. `errCh` là ống chuyển lỗi của server về `main`. Buffered (dung lượng 1) nghĩa là gửi xong không phải chờ ai nhận.
- **`select`**: `switch` dành cho channel: chờ nhiều channel cùng lúc, chạy `case` của channel nào sẵn sàng trước. Giống đứng chờ nhiều hộp thư, hộp nào có thư trước thì mở hộp đó.
- **`make`**: hàm built-in tạo và khởi tạo slice, map, channel (xem mục Q bên dưới).
- **Context**: giá trị mang tín hiệu "huỷ" / hạn chót đi qua các hàm.
- **Graceful shutdown**: ngừng nhận request mới, đợi request đang chạy xong rồi mới thoát. Giống đóng cửa quán: khách đang ăn ăn nốt.
- **Slowloris**: kiểu tấn công gửi header cực chậm để giữ kết nối mở; `ReadHeaderTimeout` chặn nó.
- **Health check / probe** (commit 04): endpoint mà hạ tầng gọi để hỏi "service còn ổn không?". Cùng một ý tưởng; "probe" là từ của Kubernetes (nghĩa đen: "đầu dò"). Giống bác sĩ đo mạch: không mổ ra xem, chỉ hỏi nhanh một chỉ số.
- **Liveness / readiness / startup probe**: 3 câu hỏi của hạ tầng (Docker, Kubernetes): process còn sống không? Sẵn sàng nhận traffic chưa (dependency ổn chưa)? Đã khởi động xong chưa?

## Implementation

Code: `services/invoice/cmd/invoice/main.go` (wiring, shutdown) và `libs/health/health.go` (3 probe; commit 03 để ở `services/invoice/cmd/invoice/health.go`, commit 04 chuyển bằng `git mv`, hành vi không đổi). `main.go` chỉ gọi một dòng `health.Register(mux)`.

- **ServeMux method pattern** (Go 1.22+): `mux.HandleFunc("GET /health/liveness", h)`. Sai method trả `405` kèm `Allow` tự động.
- **`http.Server` tường minh** thay vì `http.ListenAndServe`: cần giá trị server để gọi `Shutdown`, và đặt `ReadHeaderTimeout: 5s`.
- **Goroutine + errCh**: `ListenAndServe` chặn, nên chạy trong goroutine, lỗi gửi vào `errCh`. `main` `select` giữa `ctx.Done()` (tín hiệu) và `errCh` (server lỗi). Goroutine có chủ (`main`) và đường dừng (`Shutdown` làm `ListenAndServe` trả `http.ErrServerClosed`, ta bỏ qua lỗi này bằng `errors.Is`).
- **`signal.NotifyContext`**: trả context bị huỷ khi nhận Ctrl+C (`os.Interrupt`) hoặc `SIGTERM` (Docker gửi khi dừng container). Gọn hơn `signal.Notify` + channel.
- **`srv.Shutdown(ctx)`** với timeout 10s: quá hạn thì trả lỗi.
- Cổng cố định `:8081` (8080 dành cho bff); config từ env ở commit 07.

### Ba health probe (theo NestJS `@nestjs/terminus`)

| Endpoint | Ý nghĩa | Hiện tại |
| --- | --- | --- |
| `GET /health/liveness` | heap `HeapAlloc` <= 150 MB, key `memory_heap` | `up`; quá giới hạn thì 503 `status:"error"` |
| `GET /health/readiness` | ping dependency | chưa có dependency: trả ok, `details` rỗng; sau này thêm Mongo/Postgres/Redis/Kafka |
| `GET /health/startup` | khởi động xong | `{"status":"ok"}` |

Shape theo terminus: `{"status":"ok","info":{...},"error":{},"details":{...}}`.

### Hot reload với air

`go tool air` đọc `.air.toml`, build vào `tmp/invoice.exe` và chạy lại khi lưu file `.go`. Trên Windows air dừng app bằng `TASKKILL /F /T` (ép buộc), nên log "shutting down" không xuất hiện dưới air. Muốn kiểm graceful shutdown: build ra `bin/invoice.exe`, chạy, bấm Ctrl+C.

## So sánh với bản NestJS

| NestJS | Go |
| --- | --- |
| `apps/bff/src/app/modules/health` (terminus: 3 probe) | `libs/health/health.go` (3 handler, cùng shape JSON, dùng chung cho mọi service) |
| `NestFactory` + `app.listen(port)` | `http.Server` + `ListenAndServe` trong goroutine |
| `app.enableShutdownHooks()` (nếu bật) | `signal.NotifyContext` + `Shutdown` viết tay |
| `nx serve` (watch) | `go tool air` |

## Lựa chọn đã bỏ

- `errgroup`: chưa có goroutine thứ hai, thêm dependency không cần.
- ~~Gói `internal/health`: quá sớm, handler ngắn; probe đầy đủ ở commit 55.~~ Bị thay thế ở commit 04: `internal/health` trong invoice là riêng tư và chỉ có 1 người dùng nên quá sớm. `libs/health` hợp lý vì bff (commit 08) là người dùng thứ hai và mọi service sau đều đăng ký đúng 3 route này. Probe đầy đủ (ping dependency thật) vẫn ở commit 19+/55.
- Gin: commit 18a.

## Goroutine, channel, select (bổ sung theo buổi học, commit 03)

### Q: Goroutine và channel là gì? Khi nào dùng? (câu hỏi của bạn trong buổi học)

**Goroutine** là hàm chạy song song với code còn lại, tạo bằng `go f()`. Rất nhẹ (vài KB) nên chạy hàng nghìn cái được.

**Channel** là ống truyền giá trị an toàn giữa các goroutine:

```go
ch := make(chan int)  // ống kiểu int
ch <- 5               // gửi (chặn đến khi có người nhận, nếu không buffered)
v := <-ch             // nhận (chặn đến khi có giá trị)
```

**`select`** chỉ nhận `case` là thao tác gửi/nhận channel. Trong `main` của commit 03, hai `case` là `<-errCh` (goroutine server báo lỗi) và `<-ctx.Done()` (`ctx.Done()` cũng là channel, đóng lại khi nhận Ctrl+C hoặc `SIGTERM`). `main` chờ hai việc cùng lúc, việc nào xảy ra trước thì xử lý việc đó.

| Dùng goroutine khi | Dùng channel khi |
| ------------------ | ---------------- |
| việc chặn mà `main` vẫn phải làm việc khác (`ListenAndServe`, consumer Kafka, worker nền) | một goroutine báo kết quả/lỗi cho goroutine khác (`errCh`) |
| gọi nhiều dịch vụ độc lập cùng lúc rồi gộp kết quả | báo hiệu dừng/xong (`ctx.Done()`) |
| (mỗi HTTP request đã được `net/http` tự chạy trong goroutine riêng, không cần tự tạo) | chuyển việc cho một nhóm worker |

**Không dùng khi:**

- việc tuần tự đơn giản: gọi hàm bình thường;
- chỉ bảo vệ một biến dùng chung: `sync.Mutex` đơn giản hơn channel;
- goroutine không có chủ và không có đường dừng: đó là goroutine leak.

### Q: `make` là gì? (câu hỏi của bạn trong buổi học)

`make` là hàm built-in tạo và khởi tạo ba kiểu: slice, map, channel. Nó trả về chính giá trị đó (không phải con trỏ).

```go
ch := make(chan error, 1)   // channel buffer 1 (như errCh trong main.go)
s  := make([]int, 0, 10)    // slice độ dài 0, dung lượng 10
m  := make(map[string]int)  // map rỗng, ghi vào được ngay
```

Ba kiểu này cần cấu trúc bên trong mà giá trị zero chưa có. `var m map[string]int` cho `nil` map, ghi vào sẽ panic; `make` dựng sẵn cấu trúc. `new(T)` khác: cấp bộ nhớ cho mọi kiểu, trả `*T` trỏ tới giá trị zero, ít dùng (với struct viết `&T{}`).

### Q: `make(chan error, 1)`, buffer 1 là sao? (câu hỏi của bạn trong buổi học)

Buffer 1 nghĩa là ống chứa được 1 giá trị mà chưa cần ai nhận.

- **Không buffer** (`make(chan error)`): gửi bị chặn đến khi có goroutine khác nhận. Giống đưa đồ tận tay.
- **Buffer 1**: gửi 1 giá trị xong đi tiếp ngay, giá trị nằm chờ trong ống. Giống hộp thư chứa 1 thư. Gửi lần 2 khi hộp còn đầy mới bị chặn.

**Vì sao `errCh` cần buffer 1.** Goroutine server làm `errCh <- srv.ListenAndServe()`. Nếu `main` thoát nhánh `ctx.Done()` rồi không ai đọc `errCh`, goroutine server không buffer sẽ bị chặn mãi ở lệnh gửi (goroutine leak). Có buffer 1, nó gửi vào hộp rồi kết thúc. Goroutine chỉ gửi đúng 1 lần nên buffer 1 là đủ.

## Commit 08: bff và httputil.ReverseProxy

### Thuật ngữ mới

- **BFF (Backend For Frontend):** service công khai duy nhất, client chỉ nói chuyện với nó; nó chuyển tiếp vào service nội bộ. Giống quầy lễ tân tòa nhà: khách không tự đi vào từng phòng.
- **Reverse proxy:** server nhận request thay cho server khác rồi chuyển tiếp và trả lời lại. Giống lễ tân chuyển cuộc gọi: người gọi không biết máy nội bộ nào nghe.
- **API prefix:** tiền tố chung của đường dẫn công khai (`/api`). Ở đây là hằng số trong bff, vì chỉ bff là cổng công khai và giá trị không đổi.
- **`X-Forwarded-For/Host/Proto`:** header cho service phía sau biết IP, host, giao thức gốc của client (vì nó chỉ thấy kết nối từ bff). `SetXForwarded()` thêm chúng.
- **502 Bad Gateway:** proxy không nói chuyện được với service phía sau (tắt, từ chối kết nối). Khác 404 (service trả lời "không có route").
- **Hop-by-hop header:** header chỉ có nghĩa giữa hai nút liền kề (ví dụ `Connection`); `ReverseProxy` xoá chúng ở cả hai chế độ. Khác biệt thật của `Rewrite` so với `Director` cũ: `Rewrite` xoá sẵn `Forwarded`, `X-Forwarded-For/Host/Proto` do client gửi lên (chống giả mạo), còn `Director` cho chúng đi qua nên client có thể giả `X-Forwarded-For`.

### Cách hoạt động

`services/bff/cmd/bff/main.go`:

- `http.StripPrefix("/api", proxy)` bỏ `/api`; `/api/invoices` thành `/invoices` khi tới invoice.
- Đăng ký hai pattern: `/api/invoices` (đúng) và `/api/invoices/` (mọi đường dẫn con).
- `services/bff/internal/proxy/proxy.go`: `httputil.ReverseProxy{Rewrite: ...}` gọi `pr.SetURL(target)` + `pr.SetXForwarded()`; `ErrorHandler` ghi log bằng slog và trả 502 (handler mặc định dùng package `log`, lệch phong cách slog).
- Health vẫn ở `/health/*` (không có `/api`): hạ tầng gọi thẳng từng container.
- Transport mặc định (có timeout dial/TLS, không có timeout tổng); `libs/httpclient` sẽ lo sau.

### Output thật

```text
$ curl -si localhost:8080/health/liveness
HTTP/1.1 200 OK
{"status":"ok","info":{"memory_heap":{"status":"up"}},...}

# invoice đang chạy (chưa có route invoice): 404 do invoice trả về
$ curl -si localhost:8080/api/invoices
HTTP/1.1 404 Not Found
404 page not found

# không có tiền tố: 404 do chính bff
$ curl -si localhost:8080/invoices
HTTP/1.1 404 Not Found

# invoice tắt: bff trả 502
$ curl -si localhost:8080/api/invoices
HTTP/1.1 502 Bad Gateway
```

Log bff khi 502:

```text
level=ERROR msg="proxy error" method=GET path=/invoices target=http://localhost:8081 error="dial tcp [::1]:8081: connectex: No connection could be made because the target machine actively refused it."
```

`path=/invoices` chứng minh `/api` đã bị bỏ trước khi chuyển tiếp.

### Lựa chọn đã bỏ

- `/api/invoice/...` (tên service trong URL): lộ cấu trúc nội bộ.
- `httputil.NewSingleHostReverseProxy`: dựa trên `Director`, cũ.
- Biến `GLOBAL_PREFIX` như NestJS: một cài đặt không ai đổi.

### Cần nhớ

- Khối server + graceful shutdown giờ lặp ở hai `main.go`; chưa tách (cân nhắc khi có service thứ 3).
- Air chỉ theo dõi invoice; bff chạy bằng `go run ./services/bff/cmd/bff`.

## Commit 09: OpenAPI

### Thuật ngữ (đọc trước)

- **OpenAPI**: một file (YAML/JSON) mô tả API: đường dẫn, tham số, response. Giống bản vẽ của một ngôi nhà: máy đọc được.
- **Swagger UI**: trang web đọc file OpenAPI và cho bấm thử ("Try it out"). Giống `@nestjs/swagger` ở bản NestJS.
- **Spec-first**: viết file spec bằng tay trước, code theo sau. Ngược lại là code-first (sinh spec từ code).
- **`go:embed`**: chỉ thị biên dịch, nhúng file vào binary. Chạy xong không cần file ngoài, không lỗi "file not found" lúc runtime.
- **`html/template`**: template của thư viện chuẩn, tự escape giá trị theo ngữ cảnh (HTML, JS).
- **YAML**: định dạng văn bản dùng thụt đầu dòng thay cho ngoặc `{}`. Dễ đọc và dễ viết tay hơn JSON, nên spec viết bằng YAML.
- **`components.schemas`**: kho chứa các mô tả kiểu dữ liệu dùng chung trong spec (ví dụ `HealthResponse`). Giống khai báo `struct` một lần, dùng nhiều chỗ.
- **`$ref`**: con trỏ tới một mục trong spec, ví dụ `$ref: "#/components/schemas/HealthResponse"`. Giống gọi tên một kiểu đã khai báo thay vì chép lại.
- **CDN (unpkg)**: server công cộng host sẵn file JS/CSS; trình duyệt tải từ đó.

### Làm gì

- `libs/openapi.Register(mux, prefix, title, spec)` thêm `GET <prefix>/openapi.yaml` và `GET <prefix>/docs`.
- Mỗi service có `internal/apidocs/openapi.yaml` + `apidocs.go` (`//go:embed openapi.yaml`). Spec mô tả 3 health probe với `components.schemas` và `$ref`.
- invoice: `/openapi.yaml`, `/docs`. bff: `/api/openapi.yaml`, `/api/docs`.
- `DOCS_ENABLED` (mặc định `true`) trong `libs/config.Base`; `main.go` chỉ gọi `Register` khi bật.
- `.air.toml`: thêm `yaml` vào `include_ext` vì YAML được nhúng lúc build, sửa file phải build lại.

### Kết quả (tóm tắt)

```text
$ curl -si localhost:8081/openapi.yaml
HTTP/1.1 200 OK
Content-Type: application/yaml

openapi: 3.1.0

$ curl -si localhost:8081/docs     # 200 text/html, chứa:
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.36.0/swagger-ui.css">
SwaggerUIBundle({url: "/openapi.yaml", dom_id: "#swagger-ui"});

$ curl -si localhost:8080/api/openapi.yaml   -> 200 application/yaml
$ curl -si localhost:8080/api/docs           -> 200
$ curl -si localhost:8080/docs               -> 404 (docs chỉ dưới /api)
$ curl -si -X POST localhost:8081/docs       -> 405

DOCS_ENABLED=false: openapi.yaml 404, docs 404, health/liveness 200
```

### Lựa chọn đã bỏ

- **huma v2**: code-first giống `@nestjs/swagger`, nhưng là framework: đổi kiểu handler, tự lo validation và lỗi, chiếm bài của commit 12, 13, 18a.
- **swaggo/swag**: chỉ ra Swagger 2.0, cần comment + `swag init` (sinh code, ngoài quy tắc).
- **oapi-codegen**: sinh code từ spec; handler interface cạnh tranh với commit 18a.
- Nhúng file swagger-ui-dist vào repo (~1.5 MB): không cần.

### So với NestJS

- NestJS dùng decorator, spec sinh từ code, không bao giờ lệch. Go bản này viết tay: dễ lệch, không có gì kiểm tra. Xem lại ở commit 20 (DTO thật).
- Guard `if (appConfig.isDev) return` của NestJS bị ngược (tắt Swagger ở dev); commit 10 của họ sửa. Ở đây không sao chép lỗi đó.
- Chưa có bearer security scheme: thêm ở commit 27 (Keycloak).

### Cần nhớ

- Trang `/docs` cần internet (CDN); `/openapi.yaml` thì không.
- Optional editor.swagger.io check: chưa làm; chưa xem trong trình duyệt.

## Commit 10: docs của mọi service qua bff

### Thuật ngữ (đọc trước)

- **Topbar / `urls` (Swagger UI)**: thanh trên cùng của Swagger UI có ô chọn "Select a definition". Option `urls: [{name, url}]` là danh sách spec trong ô đó. Giống một cuốn sách có nhiều mục lục: bấm tên để mở spec tương ứng.
- **Preset và layout**: preset là gói plugin dựng sẵn của Swagger UI; layout là bố cục trang. Topbar chỉ có trong `StandaloneLayout` (cần `SwaggerUIStandalonePreset`). `swagger-ui-bundle.js` đứng một mình dùng `BaseLayout`, không có topbar nên option `urls` bị bỏ qua.
- **Ngữ cảnh JS của `html/template`**: template biết giá trị đang nằm trong thẻ `<script>`, nên tự mã hóa slice struct thành JSON (theo json tag) và escape an toàn. Không cần tự ghép chuỗi JS.
- **Variadic (`more ...Link`)**: tham số cuối nhận 0 hay nhiều giá trị. invoice không truyền gì nên `main.go` của invoice không đổi chữ ký gọi.
- **CORS**: trình duyệt chặn trang ở `localhost:8080` gọi sang `localhost:8081` nếu server không cho phép.

### Làm gì

- `libs/openapi`: thêm type `Link{Name, URL}` (json tag `name`, `url`) và `Register(mux, prefix, title, spec, more ...Link)`. Trang luôn render với `urls` và `StandaloneLayout`, kể cả khi chỉ có một spec. Spec của chính service đứng đầu danh sách, nên là spec mặc định.
- bff `main.go`: tạo `invoiceProxy` một lần, dùng cho `/api/invoices...` và cho route docs. Trong `if cfg.DocsEnabled`: `Register(..., openapi.Link{"eInvoice invoice API", "/api/docs/invoice/openapi.yaml"})` và `GET /api/docs/invoice/openapi.yaml` đi qua `http.StripPrefix("/api/docs/invoice", invoiceProxy)` để tới invoice dưới dạng `/openapi.yaml`.
- Log khởi động (cả bff và invoice, chỉ khi `DOCS_ENABLED=true`): `api docs available url=http://localhost:<PORT>/api/docs` (bff) và `.../docs` (invoice).

### Vì sao bff proxy spec của invoice

Trình duyệt chỉ nói chuyện với bff. Trong Docker chỉ bff public, trình duyệt không với tới `invoice:8081`. Gọi thẳng sang cổng khác còn cần CORS. Nên bff chuyển tiếp file spec bằng reverse proxy đã có từ commit 08.

### Kết quả thật (invoice cổng 18081, bff cổng 18080)

```text
level=INFO msg="api docs available" url=http://localhost:18081/docs
level=INFO msg="api docs available" url=http://localhost:18080/api/docs

$ curl -si localhost:18080/api/docs/invoice/openapi.yaml
HTTP/1.1 200 OK
Content-Type: application/yaml
openapi: 3.1.0
info:
  title: eInvoice invoice API

$ curl -s localhost:18080/api/docs      # phần script, html/template render:
<script src="https://unpkg.com/swagger-ui-dist@5.36.0/swagger-ui-standalone-preset.js"></script>
urls: [{"name":"eInvoice bff API","url":"/api/openapi.yaml"},{"name":"eInvoice invoice API","url":"/api/docs/invoice/openapi.yaml"}],
layout: "StandaloneLayout"

$ curl -s localhost:18081/docs
urls: [{"name":"eInvoice invoice API","url":"/openapi.yaml"}],

POST /api/docs/invoice/openapi.yaml            -> 405
tắt invoice, GET /api/docs/invoice/openapi.yaml -> 502
bff DOCS_ENABLED=false: /api/docs 404, /api/docs/invoice/openapi.yaml 404, /api/invoices vẫn proxy (404 từ invoice)
```

Chưa xem trong trình duyệt (cần internet cho CDN): hãy mở `http://localhost:8080/api/docs` và đổi ô dropdown giữa hai spec.

### Lựa chọn đã bỏ

- **Gộp hai spec thành một lúc runtime**: cần thư viện YAML, viết lại path (`/invoices` thành `/api/invoices`), xử lý trùng `components`. Quá nhiều cho bài này.
- **Chép tay path của invoice vào spec của bff**: invoice chưa có route nghiệp vụ tới commit 20, và hai bản sẽ lệch nhau.
- **`<select>` HTML tự viết**: thêm JS tự bảo trì, trong khi Swagger UI có sẵn.
- **`urls: [{url: "http://localhost:8081/openapi.yaml"}]`**: hỏng trong Docker và bị CORS chặn.

### Pitfall

- **"Try it out" của spec invoice trên trang bff gọi nhầm bff**: spec invoice không có `servers`, nên Swagger UI gọi origin của trang, tức `localhost:8080/health/liveness` (health của bff, không phải của invoice). Đã sửa ở commit 20: spec invoice có `servers: [{url: ../..}]` (URL tương đối so với URL của spec; Swagger UI tính ra `/api` trên trang bff và `/` trên trang invoice). Còn lại: health của invoice qua trang bff trả 404 vì bff không proxy `/api/health`.
- Nếu invoice có `DOCS_ENABLED=false`, entry invoice trong dropdown báo "Failed to load API definition" (invoice trả 404). Invoice tắt hẳn thì bff trả 502.
- `DOCS_ENABLED` của bff cũng tắt luôn route proxy spec.

### So với NestJS

- Commit tương ứng `f57f2d4` chỉ sửa guard `isDev` bị ngược trong `apps/bff/src/bootstrap/setup-swagger.ts` và thêm log "Document is running on". Go đã tránh lỗi đó từ commit 09 nhờ `DOCS_ENABLED`.
- NestJS: bff có controller riêng nên một `SwaggerModule` document là đủ (xem `libs/config/src/lib/swagger.config.ts`, `setupSwagger(app, title)` ở `<prefix>/docs`). Go: route invoice nằm ở service invoice, nên bff phải hiển thị thêm spec của invoice. Đây là phần riêng của Go.

## Commit 11: middleware (process ID + request log)

### Thuật ngữ (đọc trước)

- **Middleware**: hàm bọc quanh một handler, chạy code trước và sau handler. Trong Go: `func(http.Handler) http.Handler`. Ví dụ đời thường: bàn bảo vệ ở cửa tòa nhà, mọi khách đều qua bàn đó trước và sau khi vào văn phòng.
- **Context (`context.Context`)**: đã giải thích ở phần trên. Phần mới: nó mang được giá trị gắn với một request (`context.WithValue`), giống tờ giấy nhớ dán lên request.
- **Context key**: nhãn của tờ giấy nhớ đó. Dùng kiểu private (`type ctxKey struct{}`) để package khác không đọc hay ghi đè nhầm được.
- **Process ID / request ID / correlation ID**: ID duy nhất cho mỗi request, để tìm mọi dòng log của một request bằng một lần search. NestJS gọi là `processId`.
- **UUIDv7**: UUID có 48 bit đầu là thời gian (mili giây), nên ID sắp xếp được theo thời gian.
- **ResponseWriter wrapper (status recorder)**: `http.ResponseWriter` không cho biết status đã ghi, nên ta bọc nó để nhớ status và số byte.
- **`Unwrap` / `http.ResponseController`**: cho code chuẩn (vd `httputil.ReverseProxy` khi Flush) chạm tới writer thật nằm dưới lớp bọc.

### Làm gì

- `libs/httpx/processid.go`: middleware `ProcessID` và getter `ProcessIDFrom(ctx)`.
- `libs/httpx/requestlog.go`: `statusRecorder` và middleware `RequestLog(logger)`.
- Cả hai `main.go` (invoice, bff): bọc từng bước: `handler := logMiddleware(mux)` rồi `handler = httpx.ProcessID(handler)`.
- `services/bff/internal/proxy/proxy.go`: trong `Rewrite` đặt header `X-Process-Id` của request gửi sang invoice.

### Cách hoạt động

```text
request -> ProcessID -> RequestLog -> mux (health, docs, proxy) -> handler
                          |                                          |
 (đặt ID vào context+header)   (đo thời gian, bọc writer)      (ghi status, body)
response <- ProcessID <- RequestLog  (sau khi handler xong: ghi 1 dòng log)
```

- `ProcessID` ở ngoài cùng, nên `RequestLog` đã thấy ID trong context. Thứ tự do ta tự lồng trong `main.go`, không có helper `Chain`.
- Header response `X-Process-Id` được đặt trước khi `next` chạy, vì header bị đóng băng sau lần ghi đầu tiên.
- Mỗi request ghi đúng một dòng log ở cuối: method, path, status, bytes, duration, process_id. Không log body, không log query string (sau này query có thể chứa bí mật).
- Mọi route (cả health probe) đều log ở mức Info.

### Lan truyền process ID (bff sang invoice)

- `ProcessID` dùng lại header `X-Process-Id` gửi tới nếu nó parse được bằng `uuid.Parse`; ngược lại (rỗng, sai định dạng, quá dài) bỏ qua và tạo UUIDv7 mới. ID luôn được ghi ở dạng chuẩn (`parsed.String()`).
- bff đặt `X-Process-Id` (ID của chính nó) vào request gửi sang invoice trong `Rewrite`, ghi đè giá trị client gửi. Nên invoice luôn nhận đúng ID mà bff dùng, và một lời gọi có một ID xuyên suốt hai service.
- Đánh đổi: client có thể tự chọn một UUID hợp lệ. Chấp nhận được vì đây là correlation ID, không phải bí mật hay danh tính. Nếu sau này cần, có thể siết ở cửa ngoài (chỉ bff luôn tạo mới, không tin header).
- Commit 14-17 (typed HTTP client bff gọi service khác) sẽ dùng `ProcessIDFrom(ctx)` để đặt header cho request đi ra.

### Output thật (invoice cổng 18081, bff cổng 18080)

```text
$ curl -si localhost:18080/api/invoices | grep -iE "HTTP/|x-process"
HTTP/1.1 404 Not Found
X-Process-Id: 01a260d1-b8f2-7e4f-b050-13f0edd364e7

# log bff
level=INFO msg="http request" process_id=01a260d1-b8f2-7e4f-b050-13f0edd364e7 method=GET path=/api/invoices status=404 bytes=19 duration=11.5338ms
# log invoice: CÙNG process_id, path đã bị bff bỏ tiền tố /api
level=INFO msg="http request" process_id=01a260d1-b8f2-7e4f-b050-13f0edd364e7 method=GET path=/invoices status=404 bytes=19 duration=0s
```

(Response chỉ có một dòng `X-Process-Id`: invoice cũng đặt header này, nhưng `ReverseProxy` copy header của invoice vào response, nên `proxy.go` dùng `ModifyResponse` xoá bản của invoice, chỉ giữ bản của bff. Cùng giá trị nên không mất thông tin.)

```text
# ID sai định dạng: bff tạo ID mới
$ curl -si -H 'X-Process-Id: not-a-uuid' localhost:18080/api/invoices   -> X-Process-Id: 01a260cf-c097-787c-bb1f-9d42880e179a
# UUID hợp lệ: được dùng lại, đi xuyên bff sang invoice
$ curl -si -H 'X-Process-Id: 0194c000-0000-7000-8000-000000000001' localhost:18080/api/invoices
  -> X-Process-Id: 0194c000-0000-7000-8000-000000000001 (cả log bff và invoice)
# invoice tắt: status của ErrorHandler cũng được ghi
level=INFO msg="http request" process_id=01a260cf-f85b-79a6-8d89-4f2f0f31fda6 method=GET path=/api/invoices status=502 bytes=0 duration=13.6946ms
# /api/docs vẫn chạy qua lớp bọc
level=INFO msg="http request" ... method=GET path=/api/docs status=200 bytes=809 duration=1.6459ms
```

### Lựa chọn đã bỏ

- **`internal/middleware` riêng từng service**: trùng code giữa invoice và bff. `libs/httpx` đúng quy tắc "libs chỉ khi có từ 2 service dùng".
- **Một middleware gộp như `LoggerMiddleware` của NestJS**: giấu mất bài học truyền dữ liệu qua context (ProcessID ghi, RequestLog đọc).
- **Context key kiểu string** (`"processId"`): `go vet`/staticcheck cảnh báo, dễ va chạm key.
- **Lưu logger trong context**: logger được inject; log theo từng handler kèm process ID thuộc commit 13.
- **`github.com/google/uuid`**: package chuẩn `uuid` của Go 1.27 đã có `NewV7` và `Parse`, không cần thêm dependency.
- **`httpsnoop`**: thêm dependency cho khoảng 20 dòng; tự viết `statusRecorder` rõ hơn.
- **Hai dòng log (bắt đầu + kết thúc) như NestJS**: gấp đôi volume, dòng đầu chưa có status.
- **Chuỗi `Chain(...)`**: mới có 2 middleware, lồng tay trong `main.go` để thấy thứ tự.

### So với NestJS

- `libs/middlewares/src/lib/logger.middleware.ts` (log start/end, có log body) tương ứng `libs/httpx/requestlog.go` (1 dòng, không body).
- `libs/utils/src/lib/string.util.ts` (`getProcessId`, uuid v7) tương ứng `uuid.NewV7()` trong `processid.go`.
- `libs/constants/src/lib/common.constant.ts` (`MetadataKeys.PROCESS_ID` gắn lên `req`) tương ứng context key private + `ProcessIDFrom`.
- `apps/bff/src/app/app.module.ts` (`MiddlewareConsumer.forRoutes('*')`) tương ứng bọc `srv.Handler` trong `main.go`.

### Cần nhớ

- Middleware là `func(http.Handler) http.Handler`; thứ tự lồng quyết định ai chạy trước.
- Giá trị theo request đi qua context, key phải là kiểu private.
- Bọc `ResponseWriter` thì phải có `Unwrap`, nếu không `ReverseProxy` mất khả năng Flush.
- Gotcha: `gofumpt` bắt lỗi file CRLF; giữ LF khi sửa file bằng script trên Windows.

### Q: Go có vòng đời request như NestJS (middleware → guard → interceptor ...) không? Làm sao chắc middleware chạy đầu tiên? (câu hỏi của bạn trong buổi học)

**Trả lời ngắn:** Go không có vòng đời dựng sẵn. `net/http` chỉ có một khái niệm: `http.Handler`. Mọi thứ NestJS tách thành guard, interceptor, pipe, filter, Go đều làm bằng cách **bọc handler trong handler**. Thứ tự chạy chính là thứ tự lồng nhau trong code, do bạn tự viết ở `main.go`.

**Thuật ngữ thêm**

- **Lồng handler (wrapping)**: handler A nhận handler B làm tham số rồi gọi B bên trong nó. Giống búp bê Nga: mở lớp ngoài trước, vào lớp trong sau, rồi ra theo chiều ngược lại.
- **Routing**: bước `ServeMux` nhìn URL và method để chọn handler nào xử lý.

**NestJS có sẵn 5 chặng, Go tự ghép**

```text
NestJS:  Middleware -> Guard -> Interceptor(trước) -> Pipe -> Controller -> Interceptor(sau)
                                                                      \-> Exception filter (khi có lỗi)

Go:      ProcessID(RequestLog(Recover(Auth(Permission(handler)))))   <- chỉ là hàm lồng hàm
```

| NestJS | Go tương ứng | Làm ở đâu / commit nào |
| ------ | ------------ | ---------------------- |
| Middleware | `func(http.Handler) http.Handler` | `libs/httpx` (commit 11) |
| Guard (auth, permission) | middleware xác thực / kiểm quyền, trả 401/403 rồi **không** gọi `next` | commit 31, 33 |
| Interceptor (code trước và sau handler) | cũng là middleware: code trước `next.ServeHTTP`, code sau `next.ServeHTTP`. `RequestLog` đang làm đúng việc này (đo thời gian, log sau khi xong) | `libs/httpx/requestlog.go` |
| Pipe (validate, ép kiểu) | không phải middleware: decode JSON + `validator` gọi **trong handler** | commit 20 |
| Exception filter | middleware `Recover` (bắt panic) + `filters.WriteError` đổi lỗi domain thành response lỗi | `libs/filters` (commit 13) |

Nên Go chỉ có **một** cơ chế (bọc handler), còn NestJS có 5 loại. Ưu điểm: không phép màu, đọc `main.go` là thấy hết thứ tự. Nhược điểm: bạn tự giữ kỷ luật về thứ tự, không có framework bắt hộ.

**Quy tắc đọc thứ tự: lớp ngoài chạy trước khi vào, chạy sau cùng khi ra**

```go
// A(B(C(h))): chạy A-trước, B-trước, C-trước, h, C-sau, B-sau, A-sau
logMiddleware := httpx.RequestLog(logger)
handler := logMiddleware(mux)     // RequestLog bọc mux
handler = httpx.ProcessID(handler) // ProcessID bọc ngoài cùng
srv.Handler = handler
```

```text
request  ->  ProcessID  ->  RequestLog  ->  mux  ->  handler
response <-  ProcessID  <-  RequestLog  <-  mux  <-  handler
```

**Làm sao đảm bảo middleware chạy đầu tiên?**

1. **Bọc ở chỗ ngoài cùng: `srv.Handler`.** Đó là điểm vào duy nhất của mọi request, nên không route nào lọt qua mà không đi qua lớp bọc. Đây là cách ta đang làm (tương đương `forRoutes('*')`).
2. **Lớp bọc nằm ngoài `mux` thì chạy cả khi route không tồn tại** (404, 405), vì routing xảy ra *bên trong* mux. Ví dụ `RequestLog` vẫn log được request 404.
3. **Thứ tự = thứ tự lồng.** Muốn `X` chạy trước `Y` thì `X` phải ở ngoài `Y`. Ở đây `ProcessID` ngoài `RequestLog` để dòng log đã có ID.
4. **Middleware cho riêng một route** thì bọc tại route, và nó chạy **sau routing** (bên trong lớp global):

   ```go
   mux.Handle("GET /invoices", requirePermission("invoice:read")(listInvoices))
   ```

   Guard của NestJS biết handler nào sắp chạy (metadata `@Roles()`), còn middleware bọc ngoài mux thì chưa biết route nào khớp. Vì vậy kiểm quyền theo route (commit 33) sẽ gắn ở từng route như trên, không gắn ở `srv.Handler`.
5. **Không có compiler hay test nào kiểm thứ tự cho bạn.** Chỉ có comment ở `main.go` và log để kiểm. Đảo hai middleware thì code vẫn build, chỉ sai hành vi (ví dụ `RequestLog` ngoài `ProcessID` thì `process_id` rỗng).

**Bẫy về thứ tự (sẽ gặp ở các commit sau)**

- `recover` phải ở **ngoài** những gì nó cần bắt panic. Dự kiến commit 13: `ProcessID -> RequestLog -> Recover -> mux`. Recover nằm trong `RequestLog` để panic được đổi thành 500 và vẫn được log; nếu đặt recover ngoài cùng thì panic bỏ qua dòng log. Thứ tự cuối cùng sẽ chốt ở commit 13.
- Guard (auth) phải ở **trong** `ProcessID` và `RequestLog`, để request bị từ chối 401 vẫn có ID và có dòng log.
- Khi sang Gin (commit 18a): `r.Use(a, b)` chạy theo thứ tự đăng ký, và chỉ áp cho route đăng ký **sau** lệnh `Use`. Cùng ý tưởng, cú pháp khác.

### Q: Vì sao một hàm có 2-3 chữ `func`? Làm sao phân biệt param với receiver (`this`/`self`)? (câu hỏi của bạn trong buổi học)

**Hàm trả về hàm.** `RequestLog` trong `libs/middlewares/requestlog.go` có 3 tầng `func`:

```go
// Tầng 1: hàm có tên, nhận config, TRẢ VỀ một middleware
func RequestLog(logger *slog.Logger) func(http.Handler) http.Handler {
    // Tầng 2: hàm ẩn danh nhận handler kế tiếp, TRẢ VỀ handler mới
    return func(next http.Handler) http.Handler {
        // Tầng 3: handler thật, chạy cho MỖI request
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { ... })
    }
}
```

- `func(http.Handler) http.Handler` ở kiểu trả về là **kiểu dữ liệu** ("hàm nhận Handler, trả Handler"), không phải một hàm.
- Go coi hàm là giá trị như `int`/`string`: gán được, truyền được, trả về được (**higher-order function**).
- **Hàm ẩn danh** (anonymous function): `func(...) {...}` không có tên.
- **Closure**: hàm trong "nhớ" biến của hàm ngoài. Tầng 3 dùng được `logger` (tầng 1) và `next` (tầng 2) dù hai tầng đó đã chạy xong.
- Vì sao cần 3 tầng: chuẩn middleware là `func(http.Handler) http.Handler`, không có chỗ cho `logger`. Bọc thêm tầng ngoài để bơm `logger` vào bằng closure (**middleware factory**).

| Tầng | Chạy khi nào | Số lần |
| --- | --- | --- |
| 1 `RequestLog(logger)` | khởi động, lúc gắn middleware | 1 |
| 2 `func(next)` | lúc dựng chuỗi middleware | 1 |
| 3 `func(w, r)` | mỗi request đến | N |

`http.HandlerFunc(...)` ở tầng 3 là ép kiểu: biến hàm thường thành `http.Handler` (vì `HandlerFunc` có sẵn method `ServeHTTP`).

**Param hay receiver?** Go không có `this`/`self`. Mọi thứ trong ngoặc **sau tên hàm** là param. Chỉ có **receiver** là ngoặc đứng **giữa `func` và tên hàm**:

| Mẫu | Ý nghĩa |
| --- | --- |
| `func Tên(a T)` | `a` là param, hàm thường |
| `func (a T) Tên()` | `a` là receiver (như `this`), hàm là method của `T` |
| `func (a T) Tên(b U)` | `a` receiver, `b` param |

Khi gọi: hàm thường `middlewares.RequestLog(logger)`; method `srv.Start(8080)` (receiver là thứ đứng trước dấu chấm, không nằm trong ngoặc). `logger` trong `RequestLog` là param vì tên hàm đứng ngay sau `func`.

## Commit 12: response envelope

*(thêm ở commit 12)* Envelope là "phong bì" JSON chung cho response thành công. Ở `libs/httpx/response.go`:

```go
type Response[T any] struct {
	Message    string `json:"message"`
	StatusCode int    `json:"statusCode"`
	ProcessID  string `json:"processId,omitempty"`
	Data       T      `json:"data,omitempty"`
}

httpx.WriteJSON(w, r, http.StatusOK, invoice) // handler gọi một dòng
```

- **Generic** (`[T any]`): `Data` mang đúng kiểu từng endpoint, không phải `any`. Compiler suy ra `T` từ đối số `data`.
- **So với NestJS** (`libs/interface/src/lib/response.dto.ts`): NestJS gắn interceptor chạy tự động quanh controller; Go không có, nên handler gọi `WriteJSON` tường minh. Ít "phép màu" hơn, nhưng handler phải nhớ gọi.
- Thứ tự ghi response: set header → `WriteHeader` → ghi body. Header set sau `WriteHeader` bị bỏ qua.
- `omitempty` với `Data T`: giá trị zero của kiểu cơ bản (0, "", false) bị bỏ khỏi JSON; struct thì luôn xuất hiện. *(Đã sửa ở commit 20h: xem cuối file.)*

## Commit 12a: cấu trúc thư mục

### Thuật ngữ mới

- **Package theo thư mục:** mỗi thư mục Go là đúng một package; muốn tách code thành nhóm thì phải tạo thư mục (và package) mới.
- **Composition root:** nơi duy nhất ráp các phần lại với nhau. Ở đây là `app.New`, giống `app.module.ts` của NestJS.

### Làm gì

```text
libs/middlewares/   processid.go, requestlog.go   (NestJS: libs/middlewares)
libs/dto/           response.go                    (NestJS: libs/interfaces/gateway/response.dto.ts)
libs/config/        config.go                      (NestJS: libs/configuration)
services/<svc>/internal/config/             (NestJS: src/configuration)
services/<svc>/internal/app/app.go                 (NestJS: src/app/app.module.ts)
services/<svc>/internal/modules/docs|invoice/  (NestJS: src/app/modules/<x>)
```

`main.go` chỉ nạp config, tạo logger, gọi `app.New(cfg, logger)` lấy `http.Handler`, rồi chạy server. Thứ tự middleware vẫn là `ProcessID` ngoài cùng, `RequestLog` trong.

### Lựa chọn đã bỏ

- Giữ `libs/httpx` làm một package: sẽ phình khi commit 13 thêm error handler.
- Đặt `internal/modules` ngang `internal/app`: ở 12a bỏ vì NestJS để modules trong `app/`, đi theo để đối chiếu dễ. Commit 21a đảo lại: `app/` gồm `app.go` (wiring) và `modules/` (feature) là hai vai trò khác nhau, nên `modules/` ra ngang hàng `config/`, `infra/`, `db/`.

### Cần nhớ

- Đổi tên package kéo theo sửa import ở mọi nơi gọi; `make check` bắt sót.
- Vai trò mới (filters, interceptors) tạo thư mục khi có code thật.

## Luồng chạy của một request (vòng đời)

*(thêm sau commit 12)* NestJS có sẵn một dây chuyền cố định: middleware → guard → interceptor (trước) → pipe → handler → interceptor (sau) → exception filter. Mỗi bước là một khái niệm riêng, framework tự gọi theo thứ tự.

Go không có dây chuyền đó. Chỉ có **một khái niệm: `http.Handler`** (thứ nhận request và ghi response). Mọi "bước" đều là một handler bọc handler khác, và **thứ tự do bạn tự lồng trong `main.go`**. Cái gì NestJS chia thành 5 loại, Go dùng một dạng `func(http.Handler) http.Handler` cho tất cả.

### Bảng đối chiếu NestJS ↔ Go

| NestJS | Go (repo này) | Trạng thái |
| ------ | ------------- | ---------- |
| Middleware (`LoggerMiddleware`, `forRoutes('*')`) | `httpx.ProcessID`, `httpx.RequestLog` bọc ngoài mux, `libs/httpx/` | **có** (commit 11) |
| Routing (controller + `@Get()`) | `http.ServeMux`: `mux.Handle("GET /invoices", ...)` | **có** |
| Guard (auth, role) | middleware gắn ở từng route, `mux.Handle(path, requirePermission(...)(h))` | chưa (commit 27, 33) |
| Pipe (validate + transform input) | trong handler: decode JSON → validate struct tag → gọi service | chưa (commit 20) |
| Handler / Controller | hàm `func(w, r)`, mỏng, gọi service | chưa (commit 20) |
| Interceptor sau (`ZodSerializerInterceptor`, bọc response) | `httpx.WriteJSON` do handler gọi tường minh | **có** (commit 12), chưa ai gọi |
| Interceptor đo thời gian | `RequestLog` (đã đo `duration`) | **có** |
| Exception filter | middleware `filters.Recover` + `filters.WriteError` map lỗi → envelope lỗi | **có** (commit 13) |

Khác biệt quan trọng: Guard và Interceptor của NestJS *biết route/handler nào sắp chạy* (đọc metadata `@Roles()`). Middleware Go bọc ngoài mux thì **chưa biết** route nào khớp; chỉ middleware gắn trực tiếp vào route mới biết.

### Luồng hiện tại: gọi `GET /api/invoices` qua bff

```text
Client
  │  GET /api/invoices
  ▼
┌─ bff :8080 ─────────────────────────────────────────────────────────┐
│ http.Server (ReadHeaderTimeout 5s)                                    │
│   1. httpx.ProcessID   đọc X-Process-Id (UUID hợp lệ) hoặc sinh       │
│                        UUIDv7 → lưu vào context + set header response │
│   2. httpx.RequestLog  ghi nhớ giờ bắt đầu, bọc statusRecorder        │
│   3. ServeMux          khớp "/api/invoices"                           │
│   4. http.StripPrefix  "/api/invoices" → "/invoices"                  │
│   5. ReverseProxy      Rewrite: SetURL(invoice), SetXForwarded,       │
│                        gắn X-Process-Id của bff vào request đi         │
└───────────────────────────────┬─────────────────────────────────────┘
                                ▼  GET /invoices  (X-Process-Id: <cùng ID>)
┌─ invoice :8081 ─────────────────────────────────────────────────────┐
│   1. httpx.ProcessID   thấy ID hợp lệ → dùng lại, không sinh mới      │
│   2. httpx.RequestLog                                                 │
│   3. ServeMux          (chưa có route /invoices → 404; commit 20)      │
│   ← response + dòng log "http request" (process_id, status, ...)      │
└───────────────────────────────┬─────────────────────────────────────┘
                                ▼
  bff: ModifyResponse xóa X-Process-Id trùng của invoice
  (ProxyError → ErrorHandler → log + 502)
  RequestLog (bff) ghi đúng 1 dòng: method, path, status, bytes, duration
  ← Client nhận response, header X-Process-Id xuất hiện 1 lần
```

Code tương ứng: `services/bff/cmd/bff/main.go` (đoạn bọc từng bước: `handler := logMiddleware(mux)` rồi `handler = httpx.ProcessID(handler)`), `libs/httpx/processid.go`, `libs/httpx/requestlog.go`, `services/bff/internal/proxy/proxy.go`.

Hai request không đi qua proxy:
- `/health/*`: ProcessID → RequestLog → mux → `libs/health` (giữ dạng terminus, không bọc envelope).
- `/api/docs`, `/api/docs/invoice/openapi.yaml`: ProcessID → RequestLog → mux → `libs/openapi` (spec invoice được proxy qua bff).

### Luồng dự kiến sau này (để biết mình đang đi đâu)

```text
ProcessID → RequestLog → Recover(13, đã có) → ServeMux
                                          └─ route: Auth/Guard(27,33) → handler
                                                      handler: decode+validate(20) → service → repo
                                                      handler: dto.WriteJSON(12)  hoặc  lỗi → filters.WriteError(13)
```

- `Recover` nằm trong `RequestLog` để panic vẫn thành 500 và vẫn có dòng log (chốt ở commit 13).
- Guard nằm trong `ProcessID` và `RequestLog` để request bị 401 vẫn có ID và có log.
- Khi sang Gin (commit 18a): cùng ý tưởng, nhưng `r.Use(...)`, `gin.Context` và nhóm route thay cho lồng tay.

### Điều cần nhớ

1. **Không có dây chuyền ngầm.** Muốn biết request đi qua những gì, đọc `Handler:` trong `main.go` từ ngoài vào trong, rồi các `mux.Handle`.
2. **Ngoài cùng chạy trước khi vào, và chạy sau cùng khi ra** (như hành tây). `RequestLog` ghi log *sau* `next.ServeHTTP` nên thấy status cuối.
3. **Không compiler nào kiểm thứ tự.** Đảo `ProcessID` và `RequestLog` thì code vẫn build, chỉ log thiếu `process_id`.

## Commit 13: error handler + recover

*(thêm ở commit 13)*

### Thuật ngữ (đọc trước)

- **Panic**: lỗi nghiêm trọng làm goroutine đang chạy dừng và "bung" ngược lên. `net/http` tự bắt panic của handler nhưng chỉ đóng kết nối và in log, client không nhận gì. Giống nhân viên ngã quỵ giữa ca: khách đứng đợi không ai trả lời.
- **`recover()`**: hàm built-in chỉ có tác dụng bên trong `defer`; chặn panic và trả giá trị panic. Giống lưới an toàn dưới giàn xiếc.
- **`defer`**: hoãn một lệnh tới lúc hàm kết thúc (kể cả khi panic).
- **Sentinel error**: một biến `error` dựng sẵn bằng `errors.New`, dùng để so sánh (`errors.Is`). Giống con dấu có tên: "NOT FOUND".
- **Error wrapping (`%w`)**: `fmt.Errorf("find invoice %s: %w", id, apperr.ErrNotFound)` thêm ngữ cảnh mà vẫn giữ lỗi gốc; `errors.Is` xuyên qua các lớp bọc.
- **Import cycle**: package A import B và B import A. Go cấm, không build được.

### Làm gì

- `libs/apperr/apperr.go`: 3 lỗi domain `ErrNotFound` (404), `ErrConflict` (409), `ErrInvalid` (400). Không import `net/http`: service chỉ trả lỗi domain, không biết HTTP status.
- `libs/filters/errors.go`: `Write(w, r, status, message)` ghi envelope lỗi `{message, statusCode, processId}` (dùng lại `dto.Response[any]`, không có `data`); `WriteError(w, r, logger, err)` đổi lỗi thành status bằng `errors.Is` rồi gọi `Write`.
- `libs/filters/recover.go`: middleware `Recover(logger)` bắt panic, log Error kèm stack, trả 500.
- `libs/middlewares/requestlog.go`: mức log theo status: 5xx Error, 4xx Warn, còn lại Info (`logger.Log(ctx, level, ...)`). Thời gian vẫn do `RequestLog` đo (`duration`).
- Cả hai `app.go`: `ProcessID(RequestLog(Recover(mux)))`.
- bff `modules/invoice/invoice.go`: `ErrorHandler` của proxy vẫn log "proxy error", rồi trả 502 qua `filters.Write` (người gọi đầu tiên).

### Quy tắc "không lộ nội bộ"

`message` chỉ là `err.Error()` với lỗi đã map (4xx). Lỗi lạ hoặc panic: client nhận `"internal server error"`, nguyên nhân thật chỉ nằm trong log (kèm `process_id`). Giống hàm `parse()` của NestJS.

### Vì sao `libs/filters` mà không để trong `libs/middlewares`

`libs/dto` import `libs/middlewares` (để lấy `ProcessIDFrom`). Nếu `Recover` nằm trong `middlewares` mà lại gọi hàm ghi lỗi ở `dto` thì thành vòng: `middlewares → dto → middlewares`. `libs/filters` import cả hai, không ai import `filters`, nên không vòng. Tên `filters` cũng khớp `libs/filters` của NestJS.

### Thứ tự và `http.ErrAbortHandler`

`Recover` nằm trong `RequestLog`: request bị panic vẫn có ID và đúng một dòng log status 500. `Recover` ném lại (re-panic) `http.ErrAbortHandler`, vì `ReverseProxy` dùng đúng giá trị này để huỷ một lần copy bị hỏng và `net/http` xử lý nó im lặng; nuốt nó sẽ giấu tín hiệu đó.

Giới hạn đã biết: nếu handler đã ghi header rồi mới panic, header 500 bị bỏ qua (net/http log "superfluous WriteHeader"). Có comment `shortcut` trong code.

### Output thật (invoice 18081, bff 18080)

```text
# invoice tắt
$ curl -si localhost:18080/api/invoices
HTTP/1.1 502 Bad Gateway
Content-Type: application/json
X-Process-Id: 01a26969-749e-7e35-8752-18bdca1c9879

{"message":"upstream service unavailable","statusCode":502,"processId":"01a26969-749e-7e35-8752-18bdca1c9879"}

# log bff
level=ERROR msg="proxy error" method=GET path=/invoices target=http://localhost:18081 error="dial tcp ... actively refused it."
level=ERROR msg="http request" process_id=01a26969-749e-... method=GET path=/api/invoices status=502 bytes=111 ...

# route panic tạm (đã xoá): server vẫn sống
$ curl -si localhost:18081/panic
HTTP/1.1 500 Internal Server Error
{"message":"internal server error","statusCode":500,"processId":"01a26969-7cde-7a9a-b963-e998e0b683c6"}
level=ERROR msg=panic process_id=01a26969-7cde-... panic=boom stack="goroutine 11 [running]: ..."
level=ERROR msg="http request" ... path=/panic status=500 ...
level=WARN  msg="http request" ... path=/nope status=404 ...   # 404 của mux: plain text, log WARN
```

### So với NestJS

- `libs/filters/src/lib/all-exceptions.filter.ts` (bắt mọi exception, đổi thành `ResponseDto`) tương ứng `filters.WriteError` + `filters.Recover`.
- `libs/interceptors/src/lib/exception.interceptor.ts` (đo thời gian, log) tương ứng mức log theo status trong `RequestLog`.
- NestJS throw `HttpException` ngay trong service; Go dùng sentinel `apperr` để service không phụ thuộc HTTP.
- Shape lỗi giống shape thành công (`message`, `statusCode`, `processId`), chỉ không có `data`.

### Lựa chọn đã bỏ

- **RFC 9457 `application/problem+json`**: chuẩn hơn, nhưng client của dự án đã quen envelope NestJS; giữ một shape cho cả thành công và lỗi.
- **Struct lỗi có trường `Status`**: nhét HTTP status vào domain.
- **`Recover` ngoài cùng**: panic không có ID, không có dòng log request.
- **Middleware đo thời gian riêng / `duration` trong body**: trùng với `RequestLog`.

### Chưa làm

- Body 404/405 của `ServeMux` vẫn là plain text; health giữ shape terminus; spec OpenAPI thêm schema lỗi ở commit 20.
- Lỗi validation có danh sách field: commit 20.

### Cần nhớ

1. `recover()` chỉ hoạt động trong hàm được `defer`.
2. Set header trước `WriteHeader`.
3. Lỗi trả ra client = lỗi đã map; mọi thứ khác là 500 chung chung, chi tiết chỉ ở log.
4. Không import `filters` hay `dto` từ `middlewares`.

## Commit 18: context helper có kiểu (thay decorator của NestJS)

### Thuật ngữ (đọc trước)

- **Decorator**: cú pháp `@ProcessId()` của NestJS gắn vào tham số handler để lấy dữ liệu của request. Go không có cú pháp này.
- **Context key**: khoá để cất một giá trị vào `context.Context`. Dùng kiểu private (`type ctxKey struct{}`) để package khác không đọc hay ghi đè nhầm; giống một ngăn tủ chỉ package này có chìa.
- **Helper có kiểu**: cặp hàm `WithX(ctx, v)` (cất) và `XFrom(ctx)` (lấy) để người gọi không phải tự ép `any` về kiểu thật.

### Làm gì

`libs/middlewares/processid.go` thêm `WithProcessID(ctx, id)` cạnh `ProcessIDFrom(ctx)`. Middleware `ProcessID` gọi `WithProcessID` thay vì `context.WithValue` trực tiếp, nên chỉ một file biết key và kiểu của giá trị.

```go
r = r.WithContext(WithProcessID(r.Context(), id))
// ở nơi khác (dto, filters, httpclient, RequestLog):
id := middlewares.ProcessIDFrom(r.Context())
```

### So với NestJS

- `libs/decorators/src/lib/processId.decorator.ts` (`@ProcessId()`) tương ứng `ProcessIDFrom(ctx)`. NestJS sinh ID mới nếu thiếu; Go đã sinh ID trong middleware `ProcessID`, nên handler luôn có ID.
- `@RequestParams('id')` tương ứng `r.PathValue("id")` của stdlib.

### Lựa chọn đã bỏ

- Helper `RequestParam(r, "id")` tự viết: `r.PathValue` đã đủ, và Gin ở commit 18a đổi cách đọc param nên viết bây giờ là bỏ công.
- Nhét cả struct "request info" vào context: một khoá mỗi giá trị, đọc rõ hơn.

### Cần nhớ

1. Context bất biến: `WithValue` trả context mới, phải gán lại vào request bằng `WithContext`.
2. Giá trị trong context chỉ cho dữ liệu theo request (process ID), không dùng để truyền tham số nghiệp vụ.
3. Thiếu giá trị thì `XFrom` trả zero value (`""`), không panic.

## Commit 18b: Gin engine bọc ServeMux

### Thuật ngữ (đọc trước)

- **`*gin.Engine`**: bộ định tuyến của Gin. Nó cài `ServeHTTP(w, r)` nên là một `http.Handler`, đưa được vào `http.Server` hay bọc bằng middleware `net/http` như mọi handler khác.
- **`NoRoute`**: handler Gin gọi khi không route nào của Gin khớp. Lúc này Gin chưa có route nào, nên mọi request rơi vào đây.
- **`gin.WrapH`**: biến một `http.Handler` thành `gin.HandlerFunc`. Commit này không dùng nó (xem Pitfall), nhưng nó là cách chuẩn để cắm handler `net/http` vào Gin.
- **Strangler**: dựng khung mới bọc cái cũ rồi chuyển từng mảnh, mỗi bước vẫn chạy được.

### Làm gì

`app.New` của bff và invoice tạo engine, đưa mux cũ vào `NoRoute`, rồi middleware cũ bọc engine thay cho mux:

```go
engine := gin.New()
engine.NoRoute(func(c *gin.Context) {
	// Gin presets the status to 404 for NoRoute; reset it so a mux handler that never calls WriteHeader still replies 200.
	c.Status(http.StatusOK)
	mux.ServeHTTP(c.Writer, c.Request)
})
handler := filters.Recover(logger)(engine)
```

`main.go` không đổi vì `app.New` vẫn trả `http.Handler`. Dependency mới: `github.com/gin-gonic/gin v1.12.0` (Go 1.26+); các dependency gián tiếp là bytedance/sonic (JSON nhanh), quic-go, ugorji, goccy, protobuf, mongo-driver/v2... do Gin kéo theo (mongo-driver/v2 và protobuf nằm trong cây dependency của Gin, không phải code mình dùng).

### Pitfall (gặp thật lúc chạy)

Bản đầu dùng `engine.NoRoute(gin.WrapH(mux))`. Kết quả: `/api/docs` và `/api/docs/invoice/openapi.yaml` trả **body đúng nhưng status 404**. Nguyên nhân: Gin đặt sẵn status 404 trước khi gọi `NoRoute`; handler nào chỉ `Write` mà không gọi `WriteHeader` (trang docs, file yaml) sẽ mang status 404 đó. Handler có `WriteHeader(200)` rõ ràng (JSON) thì không sao, nên health và `/api/invoices/42` vẫn 200 và lỗi chỉ lộ ra ở docs. Cách sửa: `c.Status(http.StatusOK)` trước khi gọi mux; mux nào gọi `WriteHeader` sau đó vẫn ghi đè được. `WrapH` sẽ không dùng cho mux trong commit này vì lý do đó; các commit sau không cần mux nữa.

### Output thật (invoice 18081, bff 18080, mã HTTP)

```text
/api/invoices/42 200   /health/liveness 200   /health/readiness 200
/api/docs 200          /api/docs/invoice/openapi.yaml 200   (invoice) /docs 200
/nope 404              /api/invoices 404 (invoice chưa có route list)
X-Process-Id: một header duy nhất, cùng process_id ở log bff và invoice
```

Log khởi động có thêm dòng `[GIN-debug] [WARNING] Running in "debug" mode`: Gin đang ở debug mode. Chỉnh theo `LOG_LEVEL` ở commit 18g.

### Lựa chọn đã bỏ

- **`gin.WrapH(mux)` thẳng**: gặp pitfall ở trên.
- **Đổi hết sang Gin trong một commit**: khó thấy từng phần framework đổi gì (lý do tách 18b–18g).
- **`gin.Default()`**: thêm Logger và Recovery của Gin, trùng `RequestLog`/`Recover` của repo; xem plan 18g.

### Cần nhớ

1. `*gin.Engine` là `http.Handler`, nên Gin và `net/http` sống chung được.
2. Trong `NoRoute`, status mặc định là 404, không phải 200.
3. Chạy thật mới thấy lỗi này: build, vet và lint đều xanh.

## Commit 18c: health và docs chuyển sang Gin

### Thuật ngữ (đọc trước)

- **`gin.IRoutes`**: interface của Gin cho "nơi đăng ký route" (`GET`, `POST`, `Use`...). `*gin.Engine` và `*gin.RouterGroup` đều thỏa, nên `Register` nhận nó dùng được cho engine hoặc group.
- **`gin.HandlerFunc`**: `func(c *gin.Context)`. `c` gộp `w` và `r`: `c.Writer`, `c.Request`.
- **`c.JSON(code, v)`**: set `Content-Type: application/json; charset=utf-8`, ghi status, encode JSON. **`c.Data(code, contentType, bytes)`**: ghi byte thô.

### Làm gì

`libs/health` và `libs/openapi` nhận `gin.IRoutes` thay cho `*http.ServeMux`; handler đổi chữ ký sang `gin.HandlerFunc`:

```go
func Register(r gin.IRoutes) {
	r.GET("/health/liveness", livenessHandler)
	...
}
// openapi: spec = c.Data(200, "application/yaml", spec); trang docs = c.Data(200, "text/html; charset=utf-8", buf.Bytes())
```

Ở `app.New` của bff và invoice, engine được tạo trước, health và docs đăng ký lên engine; mux chỉ còn route invoice và proxy, vẫn đến qua `NoRoute`. Route Gin khớp trước, nên không còn va chạm với mux. Spec invoice proxy ở bff (`/api/docs/invoice/openapi.yaml`) vẫn ở mux vì chưa khớp route nào của Gin.

`libs/health` không còn dùng `dto.Write` vì `c.JSON` thay thế.

### So sánh với bản NestJS

`@Controller('health')` + `@Get('liveness')` ở NestJS tương ứng `r.GET("/health/liveness", h)`; khác là Go đăng ký bằng hàm, không bằng decorator.

### Output thật

Cả bff (8080) và invoice (8081): `/health/liveness|readiness|startup` 200 `application/json; charset=utf-8`, `/docs` (bff: `/api/docs`) 200 `text/html`, `/openapi.yaml` 200 `application/yaml`. `/api/docs/invoice/openapi.yaml` và `/api/invoices/x` vẫn 200 qua mux.

### Khác biệt nhỏ so với mux

- Content-Type JSON giờ có `; charset=utf-8`.
- Gin mặc định `RedirectTrailingSlash`: `/health/liveness/` bị redirect về không dấu `/`, mux thì 404. Chưa ảnh hưởng gì.

### Cần nhớ

1. Đăng ký route lên interface (`gin.IRoutes`) thay vì kiểu cụ thể, để dùng được cho engine lẫn group.
2. Route cụ thể của Gin thắng `NoRoute`; mux chỉ nhận phần còn lại.
3. Với `c.Data` và `c.JSON`, status truyền thẳng vào lệnh ghi, không có pitfall status 404 của `NoRoute` như 18b.

## Commit 18d: route invoice chuyển sang Gin, bỏ ServeMux

- `:id` là path param của Gin (mux dùng `{id}`); đọc bằng `c.Param("id")`.
- `engine.Group("/api")` gom route chung prefix, giống `@Controller('api')` ở NestJS.
- `http.Handler` (như `ReverseProxy`) chạy trong Gin bằng `h.ServeHTTP(c.Writer, c.Request)` (helper `serve` ở bff `app.go`).
- Gin panic khi wildcard `/invoices/*path` đứng cạnh `/invoices/:id`, nên path sâu đi qua `NoRoute` kiểm tra prefix. Nhớ `c.Status(200)` vì `NoRoute` đặt sẵn 404.
- Sai method trả 404 thay vì 405 vì `HandleMethodNotAllowed` mặc định tắt.

## Commit 18e: ProcessID thành Gin middleware

### Thuật ngữ (đọc trước)

- **Gin middleware**: một `gin.HandlerFunc` đăng ký bằng `engine.Use`. Gọi `c.Next()` để chạy phần còn lại của chuỗi; code sau `c.Next()` chạy khi handler đã xong. Giống `app.use()` của NestJS.

### Làm gì

- `ProcessID()` ([libs/middlewares/processid.go](../../libs/middlewares/processid.go)) lấy ID từ header (UUID hợp lệ) hoặc sinh UUIDv7, `c.Header(...)`, gắn vào `c.Request` bằng `WithContext`, rồi `c.Next()`.
- `engine.Use` cũng chạy cho route `NoRoute` (đã curl: `/nope` có `X-Process-Id`).

### Pitfall

`WithContext` trả request mới. Lớp ngoài engine (`RequestLog`, `Recover`) giữ request cũ nên không thấy ID trong context. Cầu nối tạm `ProcessIDFor(w, r)`: thử context, rồi header response. Bỏ ở 18f/18g.

### Output thật (bff 8080, invoice 8081)

```text
bff     /api/invoices/abc  200  process_id=0190a5e0-...5f60   (ID client gửi)
invoice /invoices/abc      200  process_id=0190a5e0-...5f60   (cùng ID)
bff     /nope              404  process_id=01a26cf4-...       (ID mới)
```

### Cần nhớ

- Context bất biến: đổi context thì phải gán lại `c.Request`.
- Middleware ngoài engine không thấy thay đổi `c.Request` bên trong.

## Commit 18f: RequestLog và Recover thành Gin middleware (gộp 18g)

### Làm gì

- `engine.Use(ProcessID(), RequestLog(logger), Recover(logger))`: middleware chạy theo thứ tự đăng ký. Sau `c.Next()` chúng chạy ngược lại, nên `Recover` (trong cùng) bắt panic trước, `RequestLog` thấy status 500 sau đó.
- `RequestLog` ([libs/middlewares/requestlog.go](../../libs/middlewares/requestlog.go)) bỏ `statusRecorder` vì Gin đã có `c.Writer.Status()` và `Size()`.
- `Recover` ([libs/filters/recover.go](../../libs/filters/recover.go)) tự viết, kiểm tra `c.Writer.Written()` trước khi ghi 500.
- Response helper nhận `*gin.Context`: `dto.WriteJSON(c, status, data)`, `filters.WriteError(c, logger, err)`.

### Cần nhớ

- Middleware dạng struct + method, trả method value (`return rc.handle`): không lồng hàm.
- `recover()` phải nằm trong hàm được `defer` trực tiếp.
- Gin mode lấy từ `LOG_LEVEL`: `debug` in bảng route, `release` thì im.

### Q: Field `bytes` trong log có phải càng cao thì response càng nặng không, bao nhiêu thì cần tối ưu? (câu hỏi của bạn trong buổi học)

**Đúng.** `bytes` là số byte của body response mà service đã ghi ra (lấy từ `c.Writer.Size()` trong [libs/middlewares/requestlog.go](../../libs/middlewares/requestlog.go)). Không tính header. Body càng lớn thì càng tốn băng thông, thời gian truyền và bộ nhớ của client, nhất là trên mạng di động.

**Ngưỡng không có con số cố định.** Các mốc dưới đây là quy ước kinh nghiệm cho JSON API, không phải chuẩn:

| `bytes` | Đánh giá |
| --- | --- |
| dưới ~10 KB | bình thường (response `GET /invoices/:id` hiện tại là ~132 byte) |
| ~10–100 KB | chấp nhận được; xem lại nếu endpoint được gọi rất nhiều |
| trên ~100 KB | nên xem: có trả thừa field, hay trả cả danh sách không phân trang? |
| trên ~1 MB với JSON | cần tối ưu (phân trang, nén, hoặc stream) |

Ngoại lệ: tải file (PDF, ảnh) lớn là chuyện bình thường, không tính vào ngưỡng này.

**Cách đọc log đúng:**

- Nhìn xu hướng theo từng endpoint: cùng một route mà `bytes` tăng dần theo dữ liệu (ví dụ danh sách hóa đơn) là dấu hiệu cần phân trang.
- Đọc cùng `duration`: `bytes` lớn mà `duration` cao thì mới đáng lo; `bytes` lớn nhưng nhanh thì chưa cần vội.
- `bytes=0` là bình thường với 204 hoặc một số lỗi 404 (chưa ghi body).

**Cách giảm, theo thứ tự nên thử:**

1. Phân trang (`limit`/`cursor`) cho endpoint trả danh sách.
2. Chỉ trả field client cần.
3. Nén gzip: JSON thường giảm khoảng 70–90% (chưa bật trong dự án này, sẽ cân nhắc sau).
4. Cache (`ETag`) cho dữ liệu ít đổi.
5. Stream cho dữ liệu thật sự lớn, thay vì dựng cả body trong bộ nhớ.

Chưa có số liệu thật của dự án này để đặt ngưỡng riêng. Khi có nhiều endpoint ở commit 20 trở đi, hãy xem phân bố `bytes` trong log rồi mới chọn ngưỡng.


### Q: Làm sao biết đoạn code nào tạo timer hoặc goroutine nên phải `defer stop()`? (câu hỏi của bạn trong buổi học)

Chính xác hơn: không chỉ timer hoặc goroutine, mà mọi tài nguyên hàm đó giữ lại cho tới khi bạn trả. Go không có ký hiệu riêng cho việc này. Có 4 dấu hiệu, xếp từ đáng tin nhất:

1. **Chữ ký trả về một hàm dọn dẹp.** `signal.NotifyContext` trả `(ctx, stop context.CancelFunc)`. Hàm trả thêm `CancelFunc`, `func()` hoặc `io.Closer` nghĩa là Go giao việc dọn cho bạn. Gặp là viết `defer` ngay dòng sau.
2. **Đọc doc.** `go doc os/signal.NotifyContext` có câu: "The stop function releases resources associated with it, so code should call stop as soon as the operations running in this Context complete". Doc ghi "releases resources" hoặc "must call" là phải dọn.
3. **Đọc source.** `go doc -src os/signal.NotifyContext` cho thấy hai thứ giữ lại: `Notify(c.ch, ...)` (đăng ký nhận signal với runtime) và `go func() { select {...} }()` (một goroutine chờ signal hoặc `ctx.Done()`). Từ khoá cần tìm trong source: `go func`, `time.NewTimer`, `time.AfterFunc`, `Notify(`.
4. **Công cụ**: `go vet` có analyzer `lostcancel`, nhưng chỉ bắt các hàm của package `context`. Đã chạy thử (go1.27.4):

   ```go
   ctx, _ := context.WithTimeout(context.Background(), time.Second)   // vet báo: cancel function ... should be called, not discarded
   ctx, _ := signal.NotifyContext(context.Background(), os.Interrupt)  // vet KHÔNG báo
   ```

   Vậy với `NotifyContext` (và mọi hàm ngoài `context`) phải tự nhớ. Dùng `_` để bỏ `stop` là nguy hiểm nhất, vì compiler cũng im.

| Hàm | Trả về | Giữ lại gì |
| --- | --- | --- |
| `context.WithCancel` / `WithTimeout` / `WithDeadline` | `cancel` | context con nằm trong danh sách của context cha; `WithTimeout` và `WithDeadline` còn tạo timer |
| `signal.NotifyContext` | `stop` | handler signal + 1 goroutine |
| `time.NewTicker` / `time.NewTimer` | `.Stop()` | timer |
| `os.Open`, `resp.Body` | `.Close()` | file descriptor, kết nối |
| `mongo.Connect` (`libs/mongodb`) | `.Disconnect(ctx)` | pool kết nối |

Trong `main`, process thoát thì OS dọn hết, nên quên `defer stop()` ít khi gây hại ngay. Vẫn nên viết vì: hàm đó có thể bị gọi lại trong test, và `stop` còn trả hành vi mặc định của signal (Ctrl+C lại thoát ngay), xem doc ở mục 2.

Thuật ngữ: **context leak** = context con (và timer của nó) không được huỷ nên nằm lại trong bộ nhớ tới khi context cha chết. Giống mở vòi nước mà không khoá, nước vẫn chảy dù không ai dùng.

### Q: `http.StripPrefix(prefix, h Handler)` nhận `Handler` nhưng ta truyền `*httputil.ReverseProxy`, sao được? (câu hỏi của bạn trong buổi học)

`http.Handler` là **interface** chỉ có một method: `ServeHTTP(w http.ResponseWriter, r *http.Request)`. Trong Go, kiểu nào có method đúng tên và chữ ký đó thì **tự động** thỏa interface, không cần từ khóa `implements` như Java hay Spring. `*httputil.ReverseProxy` có `ServeHTTP`, nên truyền được. Chỗ dùng: `services/bff/internal/app/app.go`.

### Q: `api.GET` và `api.Any` là gì? (câu hỏi của bạn trong buổi học)

`api := engine.Group("/api")` tạo một **nhóm route**: mọi route thêm vào `api` tự có prefix `/api`.

- `api.GET("/invoices/:id", h)`: chỉ method GET.
- `api.Any("/invoices", h)`: mọi method (GET, POST, PUT, DELETE...). Dùng cho đường proxy vì bff không cần biết method, chỉ chuyển tiếp.


## Commit 20c: thử DI container `samber/do/v2` (đã bỏ)

### Kết luận

Thử chuyển wiring của invoice và bff sang `samber/do/v2`, rồi **hoàn tác, không commit**. Giữ wiring tay.

### Thuật ngữ

- **DI (dependency injection):** object nhận phụ thuộc qua tham số constructor, không tự tạo: `newService(repo, logger)`.
- **Container / provider:** "hộp" ghi công thức dựng từng loại; `do.Provide` đăng ký một công thức (lazy: dựng ở lần `Invoke` đầu, rồi cache).
- **Composition root:** chỗ duy nhất nối các phần với nhau (`main.go`, `app.New`).

### Vì sao bỏ

- Wiring tay: ~10 dòng (`newRepo(db)`, `newService(repo, logger)`, `newController(svc, logger)`).
- Với `do`: +217/-42 dòng Go. `do` **không tự nối** như NestJS (NestJS đọc kiểu tham số constructor bằng reflection). Mỗi dependency cần một lần `do.Invoke` + `if err` + `fmt.Errorf` (4 dòng), và mỗi provider là một closure.
- `newX` vẫn là hàm thường; container chỉ gọi nó trong closure, nên không giống "constructor tự được inject".
- Lợi ích thật duy nhất: container đóng service theo thứ tự ngược (`Shutdown`). Wiring tay làm việc đó bằng một dòng `Disconnect` trong `main.go`.

### Cần nhớ

- Trong Go, wiring tay đủ cho vài chục dependency; DI framework chỉ đáng khi số dependency lớn và đồ thị phức tạp.
- `wire` (sinh code, repo archived), `fx`/`dig` (reflection) cũng đều tốn công hơn lợi ở quy mô này.
- Điều thử nghiệm dạy: `ShutdownWithContext` trả report chứ không trả `error`; `os.Exit` bỏ qua defer; đóng Mongo phải SAU `srv.Shutdown`.

## Commit 20i: gom dependency vào struct `Infra` (thay 20c)

### Thuật ngữ

- **`Infra` struct:** một struct gom thứ dùng chung của service (`Logger`, `DB`). Module cần gì thì lấy từ đó.
- **Import cycle:** package A import B và B import A; Go không biên dịch. Vì vậy `Infra` nằm ở `internal/infra`, không nằm trong `internal/app` (app import module).
- **Con trỏ `*Infra`:** mọi module dùng chung một giá trị tạo ở `main.go`, không ai giữ bản sao.
- **Logger mặc định (`slog.SetDefault`):** `main.go` đặt logger một lần; `slog.Info(...)`, `slog.Error(...)` ở bất kỳ file nào đều dùng logger đó. Là biến toàn cục của package `slog`, nên không cần truyền logger qua tham số.

### Làm gì

```text
Trước: main → app.New(ctx, cfg, logger, db) → invoice.New(ctx, db, logger)
Sau:   main → app.New(ctx, cfg, deps)        → invoice.New(ctx, deps)
```

- `services/invoice/internal/infra/infra.go`: `Infra{Logger, DB}`.
- `invoice.New(ctx, deps)` gọi `newRepo(deps.DB)`, `newService(repo, deps.Logger)`, `newController(svc, deps.Logger)`. Ba constructor này giữ tham số rõ ràng.
- `main.go` tạo `deps := &infra.Infra{...}` một lần; `Disconnect` Mongo vẫn thủ công. bff không đổi (không có DB, không có lợi).

### Kết quả đo

Go diff: +35 / −13 (trong đó 18 dòng là file `infra.go` mới, phần lớn là comment). Bản samber/do (20c, đã bỏ): +217 / −42.

### Đánh giá

- Lợi: thêm Redis/Kafka sau này chỉ thêm field vào `Infra`, chữ ký `app.New` và `invoice.New` không đổi.
- Hại: module nhận cả `Infra` nên dùng được mọi field, kể cả thứ nó không cần. Dependency thật nằm ở tham số `newRepo/newService/newController`.

### Cập nhật 20i: bỏ logger khỏi tham số (dùng `slog.*` trực tiếp)

Phần trên giữ nguyên làm lịch sử. Sau đó đổi thêm một bước cho dễ đọc code: logger không đi qua tham số nữa, vì truyền logger xuống từng tầng làm chữ ký hàm dài và rối.

- `main.go` (invoice và bff): sau khi tạo `logger`, gọi `slog.SetDefault(logger)`.
- File nào cần log thì gọi thẳng `slog.ErrorContext(ctx, ...)`, `slog.Info(...)`. Không còn field `logger`.
- `Infra` chỉ còn `DB` (thêm Redis/Kafka sau này vẫn chỉ thêm field).
- Dependency thật còn lại (repo, db, client) vẫn truyền bằng constructor.

| Trước | Sau |
| --- | --- |
| `newService(repo, logger)`, `newController(svc, logger)` | `newService(repo)`, `newController(svc)` |
| `filters.WriteError(c, logger, err)` | `filters.WriteError(c, err)` |
| `middlewares.RequestLog(logger)`, `filters.Recover(logger)` | `middlewares.RequestLog()`, `filters.Recover()` |
| `httpclient.New(cfg, logger)` | `httpclient.New(cfg)` |
| bff `app.New(cfg, logger)`, `GetInvoice(client, logger)`, proxy `New(target, transport, logger)` | `app.New(cfg)`, `GetInvoice(client)`, `New(target, transport)` |

- `RequestLog` và `Recover` không còn struct `requestLogger`/`recoverer` (chỉ để giữ logger), nên không còn method value.
- Mất attr `component=...`: `slog.With(...)` ở cấp package bắt logger trước khi `SetDefault` chạy, nên không dùng được. Chỗ cần biết "đang ở đâu" thêm `"at", "invoice.service"` vào lời gọi (hiện chỉ có ở `service.go`).
- Đổi quy tắc ở `.claude/rules/coding.md`: logger không còn "injected"; ngoại lệ duy nhất của "no globals" là slog default.
- Đánh đổi: không thay logger bằng bản giả trong test được (cần thì đọc lại output của handler).
- Chưa thêm `ServiceDeps` (module phụ thuộc module khác): thêm ở commit 22 nếu cần.

### Cần nhớ

- Wiring tay + một struct gom hạ tầng đủ cho quy mô này; không cần DI framework.
- Tên biến `deps`, không phải `infra`, để khỏi che tên package `infra`.

## Commit 20b: query string, struct nhúng và `Page[T]`

### Thuật ngữ (đọc trước)

- **Query string binding:** `c.ShouldBindQuery(&q)` đọc `?page=2&limit=10` vào struct, theo tag `form:"tên"`. Khác `ShouldBindJSON` (đọc body JSON theo tag `json`).
- **`default=` trong tag `form`:** `form:"page,default=1"` điền giá trị khi client không gửi. Chỉ chạy trong tag `form`; `binding:"min=1"` chạy sau khi đã điền default.
- **Struct nhúng (embedding):** field không có tên (`listquery.Params` trong `invoiceapi.ListQuery`). Field và method được "đẩy lên": `q.Page` nghĩa là `q.Params.Page`. Gin bind cả field của struct nhúng, nên mỗi resource tự thêm filter riêng mà dùng chung phần phân trang.
- **Con trỏ làm "tùy chọn":** `CreatedFrom *time.Time` là `nil` khi client không gửi tham số. Nhưng `?createdTo=` (rỗng) được Gin bind thành thời gian zero, không phải `nil`; service đổi cả hai về "không gửi" (`optionalTime`). Định dạng mặc định của Gin cho `time.Time` là RFC3339 (`2026-01-02T15:04:05Z`); dấu `+` trong URL phải viết `%2B`.
- **Generic `Page[T any]`:** một struct dùng cho mọi loại item; `T` là kiểu item ở chỗ gọi, ví dụ `Page[invoiceapi.Invoice]`. Dùng ở đây vì giữ một định nghĩa cho invoice, product, user (xem `libs/listquery`).

### Làm gì

- `libs/listquery`: `Params` (page, limit, sortBy, sortOrder, q; có giới hạn trong tag `binding`), `Sort`, `Params.Skip()`, `Params.ResolveSort(allowed, defaultKey)`, `Meta`, `Page[T]`, `NewPage`. Thư viện không biết DB nào, nên Postgres (commit 22, 26) dùng lại được: map whitelist cho ra tên cột.
- `GET /invoices`: controller bind query (lỗi thì bọc `apperr.ErrInvalid` thành 400), service kiểm tra `createdFrom <= createdTo` và sort key, repo truy vấn. Response giữ envelope: `data: {items, meta}`.
- Quá giới hạn (`limit=1000`, `page=0`, `sortOrder=up`, `status=bogus`) là 400, không tự cắt về mức tối đa: tránh giấu lỗi của client.
- `libs/invoiceapi` thêm `StatusSent`, `StatusPaid` để lọc theo status; code chưa set hai trạng thái này.
- bff không có code mới: proxy `/api/invoices` giữ nguyên query string. Typed client + handler riêng cho list là việc của commit 20j.

### Cần nhớ

- Lỗi bind báo tên field Go (`ListInvoicesQuery.Params.Limit`), không phải tên query; chấp nhận ở giai đoạn này.
- `NewPage` đổi slice `nil` thành `[]`, để JSON không ra `null`.

## Commit 20j: bff list qua typed client và handler riêng

- `GET /api/invoices` không còn là proxy: `invoicemodule.ListInvoices(client)` bind query (`c.ShouldBindQuery`, lỗi bọc `apperr.ErrInvalid` thành 400), gọi `client.ListInvoices`, ghi page bằng `dto.WriteJSON`. Chỉ kiểm tra hình dạng (tag `binding`); luật nghiệp vụ (whitelist `sortBy`, `createdFrom <= createdTo`) vẫn ở invoice, bff lặp lại message 400 của invoice.
- Struct query chuyển thành `invoiceapi.ListQuery` (một hợp đồng cho bff bind, client gửi, invoice bind).
- Route: `api.GET("/invoices", ...)` + `api.POST("/invoices", stripped)`. Không giữ `api.Any` vì Any gồm GET, Gin panic khi trùng route. POST và đường dẫn sâu hơn vẫn đi proxy.
- `?limit=0` bị bff chặn: invoice không nhận request nào.

## Commit 20g: một đường lỗi duy nhất

### Thuật ngữ mới

- **`c.Error(err)`**: handler Gin "ghi sổ" lỗi vào `c.Errors` rồi `return`; chưa viết response. Viết `_ = c.Error(err)` vì hàm trả về `*gin.Error` và errcheck không cho bỏ qua. Không bao giờ gọi `c.Error(nil)` (panic).
- **`c.Errors`**: danh sách lỗi đã ghi sổ trong request này. Middleware đọc `c.Errors.Last().Err` sau `c.Next()`.
- **Error middleware (`filters.Errors()`)**: chạy `c.Next()` (các handler bên trong chạy xong), rồi nếu có lỗi và chưa ghi response thì ghi envelope. Một chỗ map status và log 5xx, giống `AllExceptionFilter` của NestJS.
- **`http.MaxBytesReader`**: bọc `Request.Body`; đọc quá `n` byte trả `*http.MaxBytesError`. `middlewares.BodyLimit(1<<20)` dùng nó, `statusOf` map lỗi này sang **413** (Request Entity Too Large: body quá lớn).
- **Custom validator**: Gin dùng validator v10; `RegisterValidation("notblank", ...)` thêm luật riêng. `required` chấp nhận `"   "`, `notblank` thì không. Phải đăng ký trước lần bind đầu (tag được cache), nên `filters.RegisterValidators()` chạy trong `app.New`.
- **`RegisterTagNameFunc`**: bảo validator báo tên field theo tag `json` (query: `form`), nên lỗi là `client.name` chứ không phải `Name`.

### Luồng

1. Thứ tự middleware: `ProcessID`, `RequestLog`, `Recover`, `Errors`, `BodyLimit`. `Errors` nằm trong `RequestLog` để log thấy status cuối. Panic đi xuyên qua `Errors` (không recover ở đó) tới `Recover`.
2. Handler: `if !filters.BindJSON(c, &req) { return }`, lỗi service: `_ = c.Error(err); return`.
3. `BindJSON/BindQuery` bọc lỗi bind thành `apperr.ErrInvalid` (400). Nếu là `validator.ValidationErrors` thì thành `*filters.ValidationError` kèm danh sách `{field, rule}`.
4. Response lỗi validate: `{"message":"validation failed","statusCode":400,"processId":"...","errors":[{"field":"client.name","rule":"notblank"}]}`. Lỗi 400 khác (JSON hỏng, ObjectID sai) chỉ có `message`.
5. Route không khớp: `filters.NoRoute` trả envelope 404 (bff và invoice).
6. Body quá lớn qua proxy (đường dẫn sâu): `ReverseProxy` fail giữa chừng, `ErrorHandler` nhận `*http.MaxBytesError` và trả 413 thay vì 502.

### Luật field (`libs/invoiceapi/request.go`)

`client.name` `required,notblank,max=200`; `client.email` `required,email,max=254`; `client.address` `required,notblank,max=500`; `items[].productId` `required,uuid`; `items[].name` `required,notblank,max=200`. Body tối đa 1 MiB.

### So sánh với bản NestJS

`libs/filters/src/lib/all-exceptions.filter.ts` (một filter cho mọi lỗi) tương ứng `filters.Errors()`. NestJS (zod) chỉ có `min(1)`, không max, không uuid.

## Commit 20h: giữ zero-value trong envelope, air theo dõi `.env`

*(thêm ở commit 20h)*

### `omitempty` bỏ field khi giá trị rỗng

`omitempty` là tag của `encoding/json`: field có giá trị rỗng thì không xuất hiện trong JSON. Rỗng gồm `0`, `false`, `""`, slice/map nil hoặc rỗng, pointer nil. Struct không bao giờ bị coi là rỗng.

`libs/dto/response.go` trước đó có `Data T json:"data,omitempty"`. Nếu một endpoint trả `0` hoặc `false`, response mất field `data` và client không phân biệt được "data là 0" với "không có data". Giờ tag là `json:"data"`:

```go
// No omitempty: it would drop zero values (0, false, "", empty slice) of T.
Data T `json:"data"`
```

- `ProcessID` vẫn giữ `omitempty`: chuỗi rỗng ở đó nghĩa là "không có".
- Khác biệt còn lại: data nil (pointer/slice/map nil) giờ ra `"data": null` thay vì vắng field. Hiện chưa route nào trả nil; `invoiceapi` giải mã `null` thành zero value của `T`.
- Với caller hiện tại (toàn struct) hành vi không đổi.

### `.air.toml` theo dõi `.env`

`include_ext` của air quyết định đuôi file nào kích hoạt build lại. Thiếu `env` thì sửa `.env` không restart service (pitfall của commit 07). Giờ: `include_ext = ["go", "yaml", "env"]`. Air so khớp theo `filepath.Ext`, và `.env` cho ra `env`.

### So với NestJS

`ResponseDto` của NestJS đi qua `JSON.stringify`: chỉ `undefined` bị bỏ, `0`/`false`/`""` giữ nguyên. Bỏ `omitempty` đưa Go về gần hành vi đó.

## Commit 20m: bind path id bằng `uri` tag

*(thêm ở commit 20m)*

### Thuật ngữ (đọc trước)

- **`ShouldBindUri` / tag `uri:"id"`:** Gin đọc path param (`/invoices/:id`) vào struct, như `ShouldBindJSON` đọc body. Bọc trong `filters.BindURI(c, &p)`, cùng kiểu lỗi với `BindJSON`/`BindQuery`.
- **Tag `mongodb` của validator:** có sẵn, kiểm chuỗi hex 24 ký tự chữ thường (`^[a-f\d]{24}$`). Không cần validator `objectid` tự viết (sẽ kéo `bson` vào `libs/filters`).

### Làm gì

- `invoiceapi.IDParam{ID string `uri:"id" binding:"required,mongodb"`}` dùng ở cả bff và invoice. bff trả 400 ngay với id sai, không gọi sang invoice. `repo.parseID` vẫn giữ để đổi string sang `ObjectID`.
- `filters.tagName` đọc thêm tag `uri` (các khoá là hằng `tagJSON`, `tagForm`, `tagURI` trong `wireTagKeys`), nên lỗi báo field `id`.
- Thay đổi hành vi (đã đồng ý): id viết hoa nay bị 400; message đổi từ `invalid invoice id` thành `validation failed` + `errors:[{"field":"id","rule":"mongodb"}]`.
- Khoảng ngày vẫn kiểm trong `service.checkDateRange`, không dùng `gtefield`: `gtefield` lỗi khi `CreatedFrom` rỗng mà `CreatedTo` có giá trị, trong khi filter "chỉ createdTo" hợp lệ.

### So sánh với bản NestJS

`@IsMongoId()` / `ParseObjectIdPipe` làm cùng việc.

## Commit 20o: handler trả `error`, `Bind[T]`, `routes.go` mỗi module

*(thêm ở commit 20o)*

### Thuật ngữ (đọc trước)

- **Function type:** `type HandlerFunc func(c *gin.Context) error` đặt tên cho một kiểu hàm. Mọi hàm có đúng chữ ký đó đều dùng được như `HandlerFunc`.
- **Generic, type parameter, type argument:** `func Bind[T any](...)` là hàm dùng chung cho nhiều kiểu. `T` là type parameter (kiểu chưa biết). Chỗ gọi truyền type argument: `Bind[invoiceapi.IDParam](...)` nghĩa là `T = invoiceapi.IDParam`. Go không tự suy ra `T` từ tham số `bind`, nên phải ghi rõ.
- **Method value:** `c.ShouldBindUri` (không có dấu `()`) là một hàm nhớ sẵn `c`. Gọi nó sau này như `f(&x)` giống `c.ShouldBindUri(&x)`.

### Trước và sau

Trước: handler tự ghi lỗi vào `c.Error` rồi `return`; bind trả `bool` và ghi vào tham số ra.

```go
var p invoiceapi.IDParam
if !filters.BindURI(c, &p) {
    return
}
inv, err := ctl.service.Get(ctx, p.ID)
if err != nil {
    _ = c.Error(err)
    return
}
```

Sau: handler trả `error`, bind trả giá trị.

```go
p, err := filters.Bind[invoiceapi.IDParam](c.ShouldBindUri)
if err != nil {
    return err
}
inv, err := ctl.service.Get(ctx, p.ID)
if err != nil {
    return err
}
dto.WriteJSON(c, http.StatusOK, toResponse(inv))
return nil
```

### Luồng lỗi

1. Handler trả `err`.
2. `filters.Wrap` (đăng ký ở `routes.go`) gọi `c.Error(err)` khi `err != nil`.
3. Middleware `filters.Errors()` (vẫn là nơi duy nhất ghi envelope) đọc `c.Errors` và ghi response.

Không đổi hành vi: cùng status, envelope, `errors:[{field,rule}]`, 413.

### `Bind[T]` thay `BindJSON`/`BindURI`/`BindQuery`

Một hàm generic nhận method value của Gin (`c.ShouldBindJSON`, `c.ShouldBindQuery`, `c.ShouldBindUri`), tạo `var value T`, gọi `bind(&value)`, đổi lỗi qua `toBindError`. Không dùng tham số `binding.Binding` vì `binding.Uri` có interface khác `binding.JSON`/`binding.Query`.

### `routes.go` mỗi module

| Module | File | Route |
| ------ | ---- | ----- |
| invoice | `services/invoice/internal/modules/invoice/routes.go` | `POST/GET /invoices`, `GET/PUT/DELETE /invoices/:id` |
| bff | `services/bff/internal/modules/invoice/routes.go` | cùng 5 route, trên nhóm `/api` |

- `filters.Wrap(...)` bọc handler ngay tại chỗ khai báo route; controller không còn code Gin thừa.
- bff giữ closure factory (`getInvoice(client)`, giờ không export) vì chỉ `routes.go` dùng; `app.go` chỉ gọi `invoicemodule.Register(api, invoiceClient)`.
- Middleware toàn cục vẫn ở `app.go` (thứ tự quan trọng).

### So với NestJS

`@Get(':id')` trên controller khai báo route cạnh handler, và exception filter bắt lỗi ném ra. Go không có decorator: `routes.go` gom route một chỗ, `Wrap` + `Errors()` thay exception filter.

### Q: Closure factory có hỗ trợ viết unit test không? (câu hỏi của bạn trong buổi học)

Có. `getInvoice(client)` là hàm thường trả về một `HandlerFunc`, nên test gọi factory rồi chạy handler với `gin.CreateTestContext` và `httptest.NewRecorder`. `invoiceapi.New(baseURL, httpClient)` nhận URL và `http.Client` từ ngoài, nên trỏ nó vào `httptest.Server` giả là đủ, không cần mock interface. Struct `Controller` không test dễ hơn, chỉ khác cách giữ `client`. Chưa viết test: luật là sau commit 53.

## Commit 20q: huma, OpenAPI sinh từ struct

### Thuật ngữ

- **huma**: thư viện Go (`github.com/danielgtaylor/huma/v2`) đăng ký route kiểu "typed handler": handler nhận một struct input đã được validate và trả struct output. Từ các struct đó huma tự sinh OpenAPI 3.1.
- **Operation**: một route trong OpenAPI (method + path + `operationId` + input + output). `huma.Register(api, huma.Operation{...}, handler)` tạo một operation.
- **Adapter** (`humagin`): lớp nối huma với router có sẵn. `humagin.NewWithGroup(engine, apiGroup, cfg)` gắn route của huma vào nhóm `/api` của Gin, nên middleware `engine.Use(...)` vẫn chạy cho các route này.
- **JSON Schema**: cách mô tả hình dạng JSON (kiểu, `maxLength`, `pattern`, `minimum`...). huma đọc struct tag rồi vừa dùng nó để validate request, vừa ghi nó vào spec. Một nguồn, hai việc: spec không thể lệch khỏi code.
- **Code-first vs spec-first**: code-first = viết code, sinh spec (huma, NestJS `SwaggerModule`). Spec-first = viết file yaml trước, sinh code (oapi-codegen). Trước 20q bff có file `openapi.yaml` 875 dòng viết tay và đã lệch code; giờ file này bị xoá.
- **Ghi đè package var**: huma để hàm tạo lỗi trong biến package (`huma.NewError`, `huma.NewErrorWithContext`). Gán hàm của mình vào đó là cách huma cho phép đổi dạng lỗi. Giống thay một "công tắc" toàn cục, nên chỉ làm một lần, trước `huma.Register` đầu tiên.
- **`StatusError`**: interface của huma có 2 method `GetStatus() int` và `Error() string`. `*filters.ErrorResponse` có cả hai (receiver con trỏ) nên Go tự coi nó thoả interface, không cần khai báo `implements`.

### Cách chạy

```text
request ──► engine.Use (ProcessID, RequestLog, Recover, BodyLimit) ──► huma: parse + validate theo tag
        └─► handler(ctx, *input) ──► typed client ──► invoice/product
lỗi: handler `return nil, err` ──► huma gọi NewErrorWithContext ──► filters.newHumaError ──► envelope
```

- Handler bff không còn `gin.Context`: nhận `ctx context.Context` (có processId nên `libs/httpclient` vẫn gửi `X-Process-Id`) và `*input`.
- Input là struct: field `Body` là JSON body; struct nhúng (`invoiceapi.IDParam`, `DeleteQuery`) thêm path/query. Output là `dto.Output[T]{Body: dto.NewResponse(...)}`, envelope giữ nguyên `{message, statusCode, processId, data}`.
- 204: output `*struct{}` và `return nil, nil`; `DefaultStatus: http.StatusNoContent` ở `routes.go`.

### Tag huma cạnh tag `binding`

Struct trong `libs/invoiceapi`, `libs/productapi`, `libs/listquery` giữ nguyên `binding` (service vẫn bind bằng Gin), thêm tag huma cho bff. Một struct vẫn là một hợp đồng; đổi luật thì sửa cả hai nhóm tag.

| `binding` (Gin) | tag huma |
| --------------- | -------- |
| `notblank` | `pattern:"\\S"` |
| `max=N` | `maxLength:"N"` |
| `email` / `uuid` | `format:"email"` / `format:"uuid"` |
| `mongodb` | `pattern:"^[a-f0-9]{24}$"` |
| `gt=0` / `gte=0` / `lte=N` | `minimum:"1"` / `minimum:"0"` / `maximum:"N"` |
| `min=1,max=100,dive` (slice) | `minItems:"1" maxItems:"100"` |
| `oneof=asc desc` | `enum:"asc,desc"` |
| `form:"page"` / `uri:"id"` | `query:"page"` / `path:"id"` |

Field số `price`, `unitPrice`, `vatRate` (và `total`, `description`) có `required:"false"`: huma mặc định bắt buộc, còn hợp đồng cũ cho thiếu thì bằng 0.

### Lỗi: giữ hợp đồng cũ

`libs/filters/huma.go` (`UseHuma`) đổi lỗi của huma thành envelope cũ:

- Lỗi handler trả về đi qua `statusOf` (apperr: 404/409/400, quá lớn: 413, còn lại: 500 + log một lần), giống `writeError`.
- Validate hỏng: huma trả 422, ta đổi thành **400** (như NestJS `ValidationPipe`).
- `errors[]` mỗi phần tử `{field, rule, message}`:
  - `field`: bỏ tiền tố `body.`/`query.`/`path.` (`items[0].name`); với field thiếu, huma chỉ trỏ tới object cha nên ta lấy tên từ câu `expected required property X to be present`.
  - `rule`: mã ngắn (`required`, `notblank`, `max`, `min`, `oneof`, `email`, `uuid`, `mongodb`) tra từ bảng prefix của câu thông báo huma. Câu lạ thì `rule` = nguyên văn câu huma.
  - `message`: câu mặc định cho từng rule (`must be at most 200 characters`).
- Bảng này gắn với huma v2.41.0: nâng version thì kiểm lại các prefix. huma không có tag message riêng cho từng field, nên không có message tuỳ biến theo field.

Ví dụ thật: `POST /api/invoices` với `client.name=" "`, `email="x"`, thiếu `address` trả `field: client.address, rule: required`, `client.email: email`, `client.name: notblank`.

### Cấu hình huma (`humaConfig` trong `app.go`)

- `DocsPath = ""`: giữ trang Swagger UI của ta (`libs/openapi`), không dùng trang có sẵn của huma.
- `CreateHooks = nil`: hook mặc định thêm field `$schema` vào mọi body.
- `AllowAdditionalPropertiesByDefault = true`: Gin bỏ qua field thừa, huma mặc định từ chối.
- `Servers = /api`: path trong spec là `/invoices`, thực tế phục vụ dưới `/api`.
- `DOCS_ENABLED=false`: `OpenAPIPath = ""` nên `/api/openapi.yaml` và `/api/docs` đều 404.

### Bỏ đi

- `services/bff/.../docs/openapi.yaml` và `invoice.openapi.yaml`, `openapi.RegisterSpec`: spec sinh từ struct, không còn yaml viết tay. Trang `/api/docs` chỉ còn spec bff, không còn dropdown.
- Health probe không còn trong spec bff (huma chỉ mô tả route của huma; `libs/health` vẫn là Gin).
- bff không còn `filters.RegisterValidators()` và `filters.Errors()` (không còn bind hay `c.Error`). Hai thứ này vẫn ở `libs/filters` cho invoice, product.

### So với NestJS

`libs/configuration/src/lib/swagger.config.ts` gọi `SwaggerModule.createDocument`: sinh spec từ decorator (`@ApiProperty`, `@IsString`...) lúc chạy. huma cũng code-first, chỉ khác là nguồn là struct tag. Điểm hay hơn: cùng một tag vừa validate vừa mô tả spec, còn NestJS cần cả decorator validate lẫn decorator Swagger.

## Commit 28: BFF theo từng client (bff-mobile)

### Thuật ngữ mới

- **BFF per client (Backend for Frontend)**: mỗi loại client (web, mobile) có một backend riêng đứng trước các service. Mỗi BFF trả đúng hình dạng dữ liệu client đó cần, deploy và scale độc lập.
- **Response shaping**: cắt hoặc đổi field của response cho hợp client. Ở đây mobile không cần `description`, `createdAt`, `updatedAt` nên bỏ.

### Làm gì

- `services/bff-mobile` (cổng 8085) là service riêng, cùng cách dựng với bff: cùng middleware, huma, `/api/docs`, `/api/openapi.yaml`. Chỉ có `GET /api/products`, gọi product qua `libs/productapi` như bff.
- Item trả về là `MobileProduct` (`internal/modules/product/dto.go`) chỉ có `id, name, sku, unit, price, vatRate`. Controller map từng `productapi.Product` sang `MobileProduct`, giữ nguyên `meta` phân trang.
- Vì huma sinh OpenAPI từ struct, field không có trong `MobileProduct` cũng biến mất khỏi Swagger, không chỉ khỏi JSON.
- Slice rỗng: `make([]MobileProduct, 0, n)` thay vì `nil` để JSON ra `[]`, không ra `null`.
- Quy ước từ commit này: mỗi commit thêm hoặc đổi route ở bff thì cập nhật luôn bff-mobile (bản đã lọc field).

### So sánh với bản NestJS

- `apps/bff-mobile` (commit a620fb5) là app Nest riêng; schema `mobileProductResponseSchema = productResponseSchema.omit({ description: true })` (zod `omit`).
- Go không có `omit`: ta khai báo struct mới không có field đó và map tay. Dài hơn vài dòng nhưng rõ ràng, compiler bắt lỗi khi `productapi.Product` đổi tên field.

### Lựa chọn đã bỏ

- Route group `/api/mobile/...` trong bff: ít code nhưng web và mobile dùng chung binary, spec và chu kỳ release.
- Trả `productapi.Product` với `Description = nil`: JSON đúng nhờ `omitempty` nhưng Swagger vẫn liệt kê field.
- `libs/bootstrap` dùng chung cho main.go và app.go: mỗi service đã có bản riêng, gom lại là refactor ngoài phạm vi commit.
- Auth cho bff-mobile: để commit 30–33.
