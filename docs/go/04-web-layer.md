# Web layer: net/http, health probe, graceful shutdown

> Commit 03 viết: ServeMux, `http.Server`, goroutine + channel, `signal.NotifyContext`, `Shutdown`, air, 3 health probe. Các phần khác bổ sung ở commit sau.

## Thuật ngữ (đọc trước)

- **ServeMux**: bộ định tuyến của `net/http`, map "method + đường dẫn" tới handler. Giống bảng chỉ dẫn ở quầy lễ tân.
- **Handler**: hàm `func(w http.ResponseWriter, r *http.Request)` xử lý một request.
- **Goroutine**: hàm chạy song song, rất nhẹ, tạo bằng `go f()`. Giống thêm một nhân viên làm việc riêng.
- **Channel**: ống truyền giá trị giữa goroutine. `errCh` là ống chuyển lỗi của server về `main`. Buffered (dung lượng 1) nghĩa là gửi xong không phải chờ ai nhận.
- **Context**: giá trị mang tín hiệu "huỷ" / hạn chót đi qua các hàm.
- **Graceful shutdown**: ngừng nhận request mới, đợi request đang chạy xong rồi mới thoát. Giống đóng cửa quán: khách đang ăn ăn nốt.
- **Slowloris**: kiểu tấn công gửi header cực chậm để giữ kết nối mở; `ReadHeaderTimeout` chặn nó.
- **Liveness / readiness / startup probe**: 3 câu hỏi của hạ tầng (Docker, Kubernetes): process còn sống không? Sẵn sàng nhận traffic chưa (dependency ổn chưa)? Đã khởi động xong chưa?

## Implementation

Code: `services/invoice/cmd/invoice/main.go` (wiring, shutdown) và `health.go` (3 probe).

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
| `apps/bff/src/app/modules/health` (terminus: 3 probe) | `health.go` (3 handler, cùng shape JSON) |
| `NestFactory` + `app.listen(port)` | `http.Server` + `ListenAndServe` trong goroutine |
| `app.enableShutdownHooks()` (nếu bật) | `signal.NotifyContext` + `Shutdown` viết tay |
| `nx serve` (watch) | `go tool air` |

## Lựa chọn đã bỏ

- `errgroup`: chưa có goroutine thứ hai, thêm dependency không cần.
- Gói `internal/health`: quá sớm, handler ngắn; probe đầy đủ ở commit 55.
- Gin: commit 18a.
