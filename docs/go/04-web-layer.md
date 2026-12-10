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
