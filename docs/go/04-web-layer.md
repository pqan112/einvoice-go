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
