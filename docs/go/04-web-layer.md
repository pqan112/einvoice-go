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

- **"Try it out" của spec invoice trên trang bff gọi nhầm bff**: spec invoice không có `servers`, nên Swagger UI gọi origin của trang, tức `localhost:8080/health/liveness` (health của bff, không phải của invoice). Chấp nhận tới commit 20 (route `/invoices` đầu tiên), khi đó cân nhắc thêm `servers`.
- Nếu invoice có `DOCS_ENABLED=false`, entry invoice trong dropdown báo "Failed to load API definition" (invoice trả 404). Invoice tắt hẳn thì bff trả 502.
- `DOCS_ENABLED` của bff cũng tắt luôn route proxy spec.

### So với NestJS

- Commit tương ứng `f57f2d4` chỉ sửa guard `isDev` bị ngược trong `apps/bff/src/bootstrap/setup-swagger.ts` và thêm log "Document is running on". Go đã tránh lỗi đó từ commit 09 nhờ `DOCS_ENABLED`.
- NestJS: bff có controller riêng nên một `SwaggerModule` document là đủ (xem `libs/configuration/src/lib/swagger.config.ts`, `setupSwagger(app, title)` ở `<prefix>/docs`). Go: route invoice nằm ở service invoice, nên bff phải hiển thị thêm spec của invoice. Đây là phần riêng của Go.
