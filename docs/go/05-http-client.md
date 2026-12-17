# 05 — HTTP client (typed client giữa các service)

## Thuật ngữ (đọc trước)

- **Typed client**: một struct Go bọc việc gọi HTTP của service khác thành hàm có kiểu (`GetInvoice(ctx, id) (Invoice, error)`), nơi gọi không tự dựng request. Giống một "SDK nhỏ" cho invoice.
- **`http.Client` / `Transport`**: `Client` gửi request và giữ `Timeout`; `Transport` lo kết nối thật (pool, TLS). `http.DefaultClient` không có timeout nên không dùng.
- **`context` cancellation**: `ctx` truyền vào `NewRequestWithContext`; khi client ngắt kết nối hoặc hết hạn, request đang bay bị huỷ.
- **`url.PathEscape`**: mã hoá một đoạn path (`a/b` thành `a%2Fb`) để id chứa `/` không bị tách thành 2 segment.
- **Transport / connection pool (commit 15)**: `Transport` giữ các kết nối TCP đã mở để request sau dùng lại, như một bãi xe có sẵn xe chờ; không có pool thì mỗi request phải bắt tay TCP lại.
- **Keep-alive**: giữ kết nối mở sau khi xong request để tái dùng. `MaxIdleConnsPerHost` là số kết nối rảnh tối đa giữ lại cho mỗi host.
- **`Timeout` vs dial timeout (commit 15)**: `Client.Timeout` tính cả cuộc gọi (kết nối, gửi, chờ, đọc body); dial timeout chỉ tính bước mở kết nối TCP. Dial ngắn giúp phát hiện host chết nhanh.
- **Pattern precedence (ServeMux)**: pattern cụ thể hơn thắng. `GET /api/invoices/{id}` thắng prefix `/api/invoices/`.

- **RoundTripper** (commit 16): interface một method `RoundTrip(*http.Request) (*http.Response, error)`; `http.Client` giao việc gửi request thật cho nó. `http.Transport` là bản mặc định. Bọc RoundTripper giống middleware nhưng ở phía client gọi đi.
- **502 Bad Gateway / 504 Gateway Timeout** (commit 24, RFC 9110 15.6.3 và 15.6.5): 502 là gateway (bff) không kết nối được upstream hoặc nhận trả lời không hợp lệ; 504 là gateway chờ upstream quá lâu (xem Timeout vs dial timeout ở trên).
- **`net.Error.Timeout()`** (commit 24): interface `net.Error` có method `Timeout() bool`. `*url.Error` (kiểu `http.Client.Do` trả về) có method này, trả `true` cho cả `Client.Timeout` lẫn dial timeout; connection refused trả `false` (đã chạy thử).
- **Nhiều `%w` (Go 1.20, commit 24)**: `fmt.Errorf("...: %w: %w", apperr.ErrTimeout, err)` giữ cả hai lỗi trong chuỗi, nên `errors.Is` tìm thấy sentinel lẫn lỗi gốc (để log).
- **RFC 9457 problem+json** (commit 24): định dạng lỗi chuẩn (`type/title/status/detail/instance`). Không dùng: RFC nói không thay thế định dạng riêng của domain, mà envelope `{message, statusCode, processId}` là hợp đồng của bản NestJS, dùng chung ở mọi service.

## What I learned

- (commit 14) bff gọi invoice qua `libs/invoiceapi`, chỉ dùng `net/http`.
- Mỗi hop một envelope: client decode `dto.Response[Invoice]`, trả `.Data`; bff bọc lại với processId của bff.
- ~~Lỗi upstream (down, non-200) đều thành 500 chung ở route typed~~: đã thay bởi commit 20n (4xx giữ nguyên) và commit 24 (down thành 502, timeout thành 504); proxy vẫn trả 502.
- (commit 15) `libs/httpclient.New(cfg)` tạo một `*http.Client` duy nhất cho bff: timeout 5s, dial 2s, pool 20 kết nối rảnh mỗi host, chỉnh bằng env. `Transport` được clone từ `http.DefaultTransport` để giữ proxy, HTTP/2, TLS timeout.
- (commit 15) Reverse proxy dùng chung `client.Transport` (chung pool) nhưng KHÔNG dùng `Client.Timeout`, vì timeout tổng sẽ cắt response dạng stream.

## So sánh với bản NestJS

- `D:\workspace\einvoice\apps\bff\src\app\app.controller.ts` + `app.module.ts` (ClientsModule TCP 3301): `ClientProxy.send('get_invoice', 1)`. Go: HTTP + `invoiceapi.Client`.
- (commit 15) `D:\workspace\einvoice\libs\configuration\src\lib\tcp.config.ts` (commit `9b8e9ce`): provider TCP dùng chung cho các service. Go: `libs/httpclient.Config`. Khác: NestJS để host/port mỗi service trong config chung; Go chỉ chung timeout + transport, `INVOICE_URL` vẫn nằm trong config từng service.
- `apps\api\src\main.ts` (connectMicroservice) + `app.controller.ts` (`@MessagePattern('get_invoice')`): Go: route `GET /invoices/{id}` trong `services/invoice/internal/modules/invoice/invoice.go`.

(commit 16) Interceptor NestJS `libs/interceptors/src/lib/tcpLogging.interceptor.ts` (a329eb4) log Start/End mỗi message TCP. Bản Go: `libs/httpclient/logging.go` bọc Transport, một dòng sau mỗi lời gọi đi.

## Core concept

Gọi service nội bộ đồng bộ, CRUD đơn giản = typed client trên `net/http` (xem [architecture](../../.claude/rules/architecture.md)).

## Architecture

```text
GET /api/invoices/42 -> bff (invoiceapi.Client) -> GET /invoices/42 -> invoice
```

## Implementation

- `libs/invoiceapi/invoiceapi.go`: `Invoice`, `Client`, `New(baseURL, httpClient)`, `GetInvoice`.
- `services/bff/internal/modules/invoice/controller.go`: controller mỏng, lỗi qua `filters.WriteError`.
- `services/bff/internal/app/app.go`: (commit 14) `http.Client{Timeout: 5s}` hard-code; (commit 15) thay bằng `httpclient.New(cfg.HTTPClient)`, tạo một lần đầu `New`.
- (commit 15) `libs/httpclient/httpclient.go`: `Config` (3 biến env `HTTP_CLIENT_*`) + `New`. bff `config.Config` có field `HTTPClient httpclient.Config`; env và validator tự đi vào struct lồng.
- (commit 15) `services/bff/internal/modules/invoice/invoice.go`: `New(target, transport, logger)` gán `ReverseProxy.Transport`.

## Important code

```go
u := c.baseURL.JoinPath("invoices", url.PathEscape(id))
req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
```

(commit 15)

```go
transport := http.DefaultTransport.(*http.Transport).Clone()
transport.DialContext = (&net.Dialer{Timeout: cfg.DialTimeout, KeepAlive: 30 * time.Second}).DialContext
transport.MaxIdleConnsPerHost = cfg.MaxIdleConnsPerHost
return &http.Client{Transport: transport, Timeout: cfg.Timeout}
```

Kết quả chạy thật:

```text
$ curl localhost:8081/invoices/42
{"message":"OK","statusCode":200,"processId":"01a269d5-ecbc-...","data":{"id":"42","data":"Invoice data: 42"}}
$ curl localhost:8080/api/invoices/42      # processId của bff, khác invoice (đến commit 17)
{"message":"OK","statusCode":200,"processId":"01a269d5-ecfe-...","data":{"id":"42","data":"Invoice data: 42"}}
$ curl localhost:8080/api/invoices/a%2Fb   # id "a/b", một segment
{"message":"OK",...,"data":{"id":"a/b","data":"Invoice data: a/b"}}
# invoice tắt:
$ curl localhost:8080/api/invoices/42      -> 500 {"message":"internal server error",...}
$ curl localhost:8080/api/invoices         -> 502 (qua proxy)
```

(commit 16) Logging RoundTripper:

```go
func (t *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := t.next.RoundTrip(req)
	// log process_id, method, host, path, duration, status; Error nếu err hoặc >=500, Warn nếu >=400
	return resp, err
}
// New: &http.Client{Transport: &loggingTransport{next: transport, logger: logger}, Timeout: cfg.Timeout}
```

```text
level=INFO msg="outbound http call" process_id=01a26b19-... method=GET host=localhost:18081 path=/invoices/abc duration=13ms status=200
level=WARN msg="outbound http call" ... path=/invoices/ status=404
```

Proxy dùng chung `client.Transport` nên lời gọi qua proxy cũng được log; `process_id` lấy từ context request.

### Commit 17: gắn `X-Process-Id` ở Transport

- **Vấn đề:** `invoiceapi.GetInvoice` chỉ truyền `ctx`, không gắn header, nên invoice tự sinh process ID mới. Chỉ reverse proxy (`Rewrite`) đang truyền ID đúng.
- **Giải pháp:** `libs/httpclient/processid.go`, `processIDTransport` đọc `middlewares.ProcessIDFrom(req.Context())` và `Header.Set` trên bản clone của request. `New` bọc: `loggingTransport` → `processIDTransport` → Transport thật.
- **Vì sao ở Transport:** mọi client dùng `httpclient.New` (hiện tại và sau này) tự có header, không phải nhớ gắn ở từng hàm.
- **Vì sao clone:** `RoundTripper` không được sửa request của caller (request có thể bị dùng lại hoặc retry).
- **NestJS `a3f1de3`:** `TCPRequestDto {data, processId}` truyền `processId` tay mỗi lần gọi. Go dùng header HTTP + context nên không cần DTO bọc ngoài; envelope response đã dùng chung (`dto.Response`).

## Common mistakes

- Trong RoundTripper: đọc/đóng `resp.Body` (làm hỏng caller), log query/header/body (lộ dữ liệu), sửa `req` tại chỗ (phải clone). Dùng `http.DefaultClient` (không timeout); đặt `Client.Timeout` rồi dùng chung cho reverse proxy (cắt stream); quên `resp.Body.Close()`; nối chuỗi path không escape.

## Interview questions

- Vì sao proxy dùng chung Transport mà không dùng chung Timeout?
- Vì sao clone `DefaultTransport` thay vì `&http.Transport{}` trống?
- Vì sao inject `*http.Client` thay vì tự tạo trong client?
- Pattern nào thắng khi `GET /a/{id}` và `/a/` cùng khớp?

- Vì sao RoundTripper không được đọc hay đóng `resp.Body`?

## Things I should remember

- RoundTripper chỉ log metadata, không đụng `resp.Body`.
- Một envelope mỗi hop; processId chưa truyền xuyên service (commit 17).

- Giải thích vì sao RoundTripper không được sửa `req` trực tiếp, rồi viết một RoundTripper thêm header (commit 17).

## Exercises

- Thêm map 404 của invoice thành `apperr.ErrNotFound` trong `GetInvoice`.

### Q: `client.GetInvoice(...)` ở đâu ra khi struct `Client` chỉ có hai field? (câu hỏi của bạn trong buổi học)

Go khai báo method **bên ngoài** struct, bằng receiver: `func (c *Client) GetInvoice(...)` (`libs/invoiceapi/invoiceapi.go`). Phần `(c *Client)` trước tên hàm biến `GetInvoice` thành method của `Client`; `c` là con trỏ tới client, qua đó method dùng `c.invoicesURL` và `c.httpClient`.

### Q: `GET /api/invoices/:id` đi qua typed client, sao không cho qua proxy luôn? (câu hỏi của bạn trong buổi học)

- **Proxy** chỉ chuyển tiếp byte nguyên vẹn: bff không đọc, không đổi, không dùng được dữ liệu. Đơn giản nhất khi bff chỉ là cổng.
- **Typed client** giải mã response thành struct `Invoice`, nên code bff dùng được dữ liệu: kiểm tra status, gộp nhiều service, đổi dạng response, ánh xạ lỗi sang 404/400.

Hiện tại handler này chưa làm gì thêm ngoài chuyển tiếp, nên proxy là đủ về mặt chức năng. Nó dùng typed client vì commit 14 dạy cách gọi service-to-service có kiểu (bản NestJS là TCP client). Typed client cũng sẽ cần ở các luồng bff tự gọi invoice (ví dụ webhook Stripe đặt `PAID`). Nếu chỉ cần pass-through, chuyển route này sang proxy là hợp lý.

## Commit 20j: ListInvoices và hàm generic `getJSON[T]`

- **Query string dựng từ struct có kiểu** (không chuyển tiếp nguyên `RawQuery`). Commit 20j viết tay `ListQuery.Values()`; commit 20m thay bằng `query.Values(q)` của go-querystring (xem mục Commit 20m bên dưới).
- **`getJSON[T any](ctx, c, u, what)`:** hàm generic dùng chung cho `GetInvoice` (T = `Invoice`) và `ListInvoices` (T = `listquery.Page[Invoice]`). Là hàm thường, không phải method, vì method của Go không có type parameter riêng. Hành vi giữ nguyên: decode trước khi kiểm tra status, 404/400 map sang `apperr`.
- `ListInvoices` copy URL (`listURL := *c.invoicesURL`) trước khi gán `RawQuery`, để không sửa URL dùng chung.

## Commit 20l: `doJSON`, body, 204, 409

### Thuật ngữ (đọc trước)

- **409 Conflict:** request hợp lệ nhưng xung đột với trạng thái hiện tại (sửa invoice đã `sent`). `statusError` ánh xạ 409 thành `apperr.ErrConflict`, nên bff trả lại 409 với đúng message của invoice thay vì 500.
- **204 No Content:** thành công, không có body. `doJSON` thấy 204 thì trả giá trị zero, không decode (decode body rỗng sẽ lỗi `EOF`).
- **Request body JSON:** `json.Marshal(body)` ra `[]byte`, bọc `bytes.NewReader` thành `io.Reader` cho `NewRequestWithContext`, và đặt header `Content-Type: application/json`. GET/DELETE không body: truyền `nil`.
- **`struct{}`:** kiểu rỗng, không có field. `doJSON[struct{}]` dùng cho DELETE vì không có `data` để lấy ra.

### Làm gì

- `getJSON[T]` đổi thành `doJSON[T](ctx, c, method, u, body, what)`: một hàm cho mọi verb thay vì một hàm mỗi verb. `body` là `any` (chỉ chỗ này, vì GET gửi `nil`, PUT gửi `UpdateInvoiceRequest`); `nil` nghĩa là không gửi body.
- Chấp nhận 200 và 204 là thành công; còn lại qua `statusError` (404, 400, 409 có sentinel, mã khác là lỗi chung).
- Method mới: `UpdateInvoice(ctx, id, UpdateInvoiceRequest)` (PUT) và `DeleteInvoice(ctx, id, hard)` (DELETE). Query `hard=true` dựng trên bản copy của URL, không nối chuỗi (từ commit 20m dùng `query.Values(DeleteQuery{Hard: hard})`). (đổi tên ở commit 23: Edit -> Update, giống product và NestJS)
- Request type (`CreateInvoiceRequest`, `UpdateInvoiceRequest`, `ClientRequest`, `ItemRequest`, `DeleteQuery`) chuyển vào `libs/invoiceapi/request.go` vì bff cần để bind và gửi, invoice cần để bind: một nơi, không lệch giữa hai service.
- bff có handler riêng cho POST, PUT và DELETE (như Get/List); chỉ đường dẫn sâu (`NoRoute`) còn đi qua proxy.
- `CreateInvoice(ctx, CreateInvoiceRequest)` (POST): invoice trả 201, nên `doJSON` nhận cả 200 và 201 là thành công.

### Q: Proxy có phải best practice không? (câu hỏi của bạn trong buổi học)

Không sai, nhưng chỉ hợp khi bff chuyển nguyên request. Khi bff cần bind/validate, đổi dữ liệu, ghép nhiều service hay kiểm soát lỗi thì dùng handler riêng với typed client. Repo này đã chuyển hết các route `/api/invoices` sang handler riêng, proxy chỉ còn cho đường dẫn sâu.

## Commit 20m: go-querystring thay `Values()` viết tay

*(thêm ở commit 20m)*

### Thuật ngữ (đọc trước)

- **`google/go-querystring` (`query.Values(struct)`):** biến struct thành `url.Values` theo tag `url:"tên,omitempty"`. Giống chiều ngược của `ShouldBindQuery`: Gin đọc query vào struct, thư viện này ghi struct ra query. Struct nhúng (`listquery.Params`) được trải phẳng, không cần tag cho field nhúng.
- **`omitempty` (tag `url`):** bỏ key khi giá trị zero. `time.Time` zero cũng bị bỏ (thư viện dùng `IsZero`).
- **Tag `layout:"..."`:** định dạng thời gian khi encode. Mặc định là RFC3339 (mất nanosecond), nên đặt `2006-01-02T15:04:05.999999999Z07:00` để giống `time.RFC3339Nano` của bản cũ.

### Làm gì

- `libs/invoiceapi/invoiceapi.go`: xoá `ListQuery.Values()`. `ListInvoices` gọi `query.Values(q)`, lỗi bọc `fmt.Errorf("list invoices: encode query: %w", err)`. `DeleteInvoice` gọi `query.Values(DeleteQuery{Hard: hard})`; `Hard` là `url:"hard,omitempty"` nên `false` không gửi key.
- `page`, `limit`, `sortOrder` **không** có `omitempty` (xem `libs/listquery/listquery.go`): giá trị 0 hợp lệ phải tới invoice để bị 400, không được bỏ im lặng rồi thành default.
- `CreatedFrom`/`CreatedTo` đổi từ `*time.Time` sang `time.Time`. Lý do: `?createdTo=` làm Gin bind ra con trỏ trỏ vào thời gian zero; `omitempty` với con trỏ như vậy chưa kiểm chứng, nên dùng giá trị thường (zero = không gửi, đã đọc source `encode.go` xác nhận). Service đổi zero về nil bằng `optionalTime`, nên repo không đổi.
- Đã thử trước khi sửa: output mặc định `limit=20&page=1&sortOrder=desc`, `Status` (string có tên) ra `status=paid`, nanosecond giữ qua tag `layout`.

### Giới hạn

Go không cho hằng trong struct tag: tên `page` xuất hiện ở `form:"page"` (server) và `url:"page"` (client). Cả hai nằm trên cùng một struct nên không lệch nhau.

## Commit 20n: tách `doJSON` theo một trách nhiệm mỗi hàm

*(thêm ở commit 20n)*

### Thuật ngữ (đọc trước)

- **SRP (single responsibility):** mỗi hàm làm đúng một việc, tên hàm nói việc đó. Đọc `doJSON` là thấy các bước, muốn xem chi tiết một bước thì mở hàm của bước đó.
- **Pipeline:** chuỗi bước chạy lần lượt, đầu ra bước trước là đầu vào bước sau: dựng request, gửi, đọc kết quả. Lỗi ở bước nào thì dừng và trả ngay (guard clause).

### Làm gì

Hành vi không đổi (cùng text lỗi, cùng status 200/201/204/404/400/409, cùng `Content-Type`). Chỉ chia hàm dài thành các hàm nhỏ, nằm trong `libs/invoiceapi/do.go`:

| Cũ (`invoiceapi.go`) | Mới (`do.go`) | Việc duy nhất |
| -------------------- | ------------- | ------------- |
| `encodeBody` + nửa đầu `doJSON` | `buildRequest` | marshal body, `NewRequestWithContext`, đặt `Content-Type` |
| `c.httpClient.Do` trong `doJSON` | `(c *Client) send` | gửi qua `http.Client` dùng chung |
| nửa sau `doJSON` | `decode[T]` | 204 thì zero, decode envelope, status lạ thì `mapError` |
| `statusError` | `mapError` | đổi 404/400/409 thành sentinel `apperr` |
| `doJSON` | `doJSON` | nối 3 bước trên, `defer` đóng body |

- `send` là method vì cần `c.httpClient`; `buildRequest`, `decode` là hàm thường (`decode[T]` generic, method không có type parameter).
- `doJSON` đóng body bằng `defer` ngay sau `send` thành công: hàm nhận response thì đóng nó, `decode` chỉ đọc.
- Tên header và mime thành const `headerContentType`, `mimeJSON`.
- Sau này test được từng hàm: `buildRequest`, `decode`, `mapError` với `httptest.NewRecorder().Result()` hoặc `*http.Response` dựng tay (commit 53).

### Vì sao không dùng resty

Toàn bộ phần này khoảng 60 dòng `net/http` chuẩn. Resty không generic (`SetResult(&T)` nhận `interface{}`), nên vẫn phải tự decode envelope `dto.Response[T]` và giữ `mapError`: bớt khoảng 15 dòng nhưng thêm dependency và che đúng các bước commit này dạy (dựng, gửi, đóng body, decode, map status).

### Commit 22: `DoJSON` chuyển sang `libs/httpclient`

Có hai client typed (`invoiceapi`, `productapi`) nên pipeline dùng chung chuyển sang `libs/httpclient/do.go` (đúng quy tắc "code dùng chung vào `libs/` khi có từ 2 nơi dùng").

- `DoJSON[T]` là hàm xuất, nhận `*http.Client` thay vì `*Client`; `send` thành hàm thường. `buildRequest`, `decode`, `mapError` giữ nguyên. Tiền tố lỗi đổi `invoiceapi:` thành `httpclient:`.
- Mỗi client chỉ còn giữ URL gốc và `*http.Client`, gọi `httpclient.DoJSON[Invoice](ctx, c.httpClient, ...)`.

### Vì sao ban đầu ở `libs/invoiceapi` (lịch sử, commit 20n)

`libs/httpclient` chỉ dựng `*http.Client` (timeout, RoundTripper log và `X-Process-Id`). Mới có một client typed (bff gọi invoice), tách `DoJSON` generic sang `httpclient` bây giờ là code "để dành". Làm khi có `productapi` (commit 22).

## Commit 22a: invoice gọi product (batch lookup)

Tạo và sửa invoice kiểm tra mỗi `productId` có tồn tại (chưa bị soft-delete) bằng một cuộc gọi `productapi.GetProducts` tới `POST /products/lookup`. Bản NestJS không có bước này.

### Thuật ngữ

- **Batch endpoint**: một route nhận nhiều id trong một request và trả các bản ghi tìm thấy, thay vì gọi từng id.
- **N+1 call**: 1 request gốc kéo theo N cuộc gọi mạng nhỏ (mỗi item một lần `GET /products/{id}`). Chậm và dễ lỗi một phần; batch gom về 1 cuộc gọi.
- **Dedupe**: bỏ id trùng trước khi gọi, để giới hạn `max=100` luôn đúng và việc so sánh đơn giản.
- **Set difference (hiệu hai tập)**: invoice lấy tập id đã gửi trừ tập id product trả về; phần còn lại là id không tồn tại.

### Quyết định

- **`POST /products/lookup` với body `{"ids": [...]}`, không dùng `GET ?ids=`.** Body JSON dùng lại `binding:"required,min=1,max=100,dive,uuid"`, nên uuid sai là 400 với `errors[].field = ids[3]` qua `filters.Bind`. `GET /products?ids=` dùng chung route list (đã bind vào `listquery.Params` có `limit` mặc định sẽ cắt kết quả), còn `GET /products/batch?ids=` cần bind slice từ query string, thêm việc mà không có lợi. Đánh đổi: POST không cache được và trông như không idempotent; đây là route nội bộ nên chấp nhận.
- **Chỉ trả sản phẩm tìm thấy**, id thiếu hoặc đã soft-delete chỉ vắng mặt (không 404). Invoice tự tính hiệu tập.
- **Không `%w` lỗi upstream từ `GetProducts` (dùng `%v`).** `httpclient.mapError` đổi 404 của upstream thành `apperr.ErrNotFound` (409 thành `ErrConflict`), và `filters` kiểm tra NotFound trước nên invoice sẽ trả 404/409 cho lỗi phía product (ví dụ sai `PRODUCT_URL`). Lỗi upstream, kể cả 400, thành 500 (invoice chỉ gửi uuid đã validate). Với id không tồn tại, invoice tự dựng lỗi `ErrInvalid` có chỉ số item: `items[0].productId <id>: product not found: invalid input`.
- **Product sập, 5xx hoặc timeout cho 500** (hành vi mặc định của `DoJSON`, `filters` log một lần). Có `shortcut:` trong `checkProducts`: thêm `ErrUnavailable` để trả 503 khi có caller retry.
- `name`, `unitPrice`, `vatRate` vẫn lấy từ client (chỉ kiểm tra tồn tại, như ý định NestJS).
- So sánh uuid theo chữ thường: product trả `uuid.UUID.String()` (chữ thường) còn binding `uuid` của invoice nhận cả chữ hoa.
- Cuộc gọi đồng bộ trong request; các commit saga sau sẽ chuyển luồng này.
- bff không có route lookup: đây là hợp đồng service-to-service.

### Q: Dedupe và N+1 call là gì, microservice thường làm cách nào? (câu hỏi của bạn trong buổi học)

- Dedupe: `items = [A, A, B]` chỉ gọi product cho `A`, `B`. N+1: 1 request kéo N cuộc gọi mạng (xem Thuật ngữ ở trên).
- Cách kiểm tra khóa ngoại giữa service, theo kiến thức chung (chưa tra lại nguồn; skill best-practice sẽ tra sau commit này):
  1. Sync call lúc ghi: đơn giản, nhưng invoice phụ thuộc product đang sống và thêm latency.
  2. Sync + batch endpoint: một cuộc gọi cho cả danh sách. **Chọn ở 22a.**
  3. Event + bản sao cục bộ (product phát event, invoice giữ read model): chịu được product chết, nhưng cần Kafka và dữ liệu trễ (eventual consistency).
  4. Không validate, lưu snapshot rồi bù lỗi sau (saga/compensation).
- Invoice vốn đã lưu snapshot `name`/`unitPrice`/`vatRate` từng item, đúng với chứng từ tài chính (đổi giá product không đổi invoice cũ). Check tồn tại chỉ chặn id sai.
- Hướng sau: chuyển luồng này sang saga (commit 52).

## Commit 24: lỗi transport thành 502/504

Trước commit này, bff gọi invoice mà invoice sập hoặc chậm thì route typed trả 500, còn route proxy trả 502. Giờ cả hai nhất quán: không kết nối được thành 502, timeout thành 504, message cố định (không lộ `dial tcp ...`). Upstream trả 5xx hợp lệ vẫn là 500.

### Quyết định

- Hai sentinel mới `apperr.ErrUnavailable` (502) và `apperr.ErrTimeout` (504); `filters.statusOf` map như các sentinel khác.
- `httpclient.send` phân loại: `context.Canceled` kiểm tra trước (client tự ngắt, không phải lỗi upstream; `*url.Error` bọc nó nên nếu kiểm sau sẽ thành 502), rồi `net.Error.Timeout()`, còn lại là unavailable.
- Message cố định `filters.UnavailableMessage`, `TimeoutMessage`, `TooLargeMessage` trong map `fixedMessages`; không log thêm ở filters vì `libs/httpclient/logging.go` đã log `outbound http call failed` một lần.
- Giữ nguyên: upstream 5xx là 500; `checkProducts` ở invoice vẫn `%v` (product sập thì invoice 500); không relay `errors[]` của upstream.

### So sánh NestJS

Commit 5f45ccb: `tcpLogging.interceptor.ts` (`catchError`) ném lại mọi lỗi dưới dạng `RpcException({code, message})`, `all-exceptions.filter.ts` (`isRpcError`) chỉ tin `code` khi 400 <= code < 600, còn lại 500. Go đã có phần 4xx (`mapError`); phần lỗi transport không có bản tương đương trong NestJS (rơi xuống 500).
