# 03 — Configuration (env vars + .env)

Thêm ở commit 07: cấu hình có kiểu cho service `invoice`, đọc từ biến môi trường và file `.env` tùy chọn, kiểm tra khi khởi động.

## Thuật ngữ (đọc trước)

- **Biến môi trường (env var):** cặp `TÊN=giá trị` do hệ điều hành/Docker đưa vào process. Giống như "tờ ghi chú dán ngoài cửa" mà chương trình đọc trước khi chạy. Đổi cấu hình không cần build lại.
- **`.env`:** file text chứa các cặp `TÊN=giá trị` để tiện dev trên máy. Thư viện `godotenv` đọc file này rồi nạp vào env var của process. Không commit (chứa bí mật); commit `.env.example` làm mẫu, chỉ chứa tên biến và comment, không ghi giá trị (copy sang `.env` rồi điền). Giá trị thật, kể cả mật khẩu dev, chỉ nằm trong `.env`.
- **Struct tag:** chuỗi nằm sau field của struct, ví dụ `` `env:"PORT" envDefault:"8081"` ``. Bản thân Go bỏ qua nó; thư viện đọc tag lúc chạy để biết cách xử lý field.
- **Reflection:** khả năng chương trình tự nhìn cấu trúc của chính nó lúc chạy (tên field, kiểu, tag). `env` và `validator` dùng reflection để đọc tag. Đây là "phép màu" duy nhất của commit này.
- **Fail fast:** lỗi cấu hình thì dừng ngay lúc khởi động với thông báo rõ, không chạy nửa vời. Giống kiểm tra vé ở cổng thay vì giữa đường.
- **Zero value:** giá trị mặc định của kiểu trong Go (`0`, `""`, `false`). Field không set sẽ là zero value, nên không thể phân biệt "quên set" với "set 0" nếu không có `required`.
- **`time.Duration`:** kiểu khoảng thời gian (thực chất `int64` nanosecond). `env` parse chuỗi như `10s`, `500ms` bằng `time.ParseDuration`.
- **`AggregateError`:** lỗi gộp của `env`: nếu thiếu nhiều biến, báo tất cả trong một lỗi thay vì dừng ở biến đầu tiên.
- **Generics (`ParseAs[T]`):** hàm nhận tham số kiểu. `env.ParseAs[Config]()` nghĩa là "parse env thành một `Config`" và trả về `Config` luôn, không cần con trỏ ra ngoài.

## What I learned

- Ba thư viện nhỏ, mỗi cái một việc: `godotenv` (đọc file), `caarlos0/env` (env var thành struct), `validator` (kiểm tra luật).
- `caarlos0/env` không đọc file `.env`, nên cần `godotenv`.
- `godotenv.Load` không ghi đè env var có sẵn: env var thật thắng file.
- `required` chỉ kiểm tra biến có được set; `notEmpty` mới chặn `APP_NAME=""`.
- Một `.env` cho mỗi service, không dùng `.env` chung.

## So sánh với bản NestJS

| NestJS (`D:\workspace\einvoice`, commit `78a59f8`) | Go (repo này) |
| --- | --- |
| `apps/bff/src/configuration/env.config.ts`: zod schema (`z.coerce`, default, `min(1)`) | `services/invoice/internal/config/config.go`: struct tag `env`/`envDefault`/`validate` |
| `app/app.config.ts` `registerAs('app')`, `configuration.ts` | Một struct `Config`, không có namespace |
| `app/app.module.ts` `ConfigModule.forRoot({ validate, envFilePath, isGlobal })` | `config.Load(envFile)` gọi tay trong `main.go` |
| `main.ts` `getOrThrow<AppConfig>` | `cfg.Port`, `cfg.ShutdownTimeout` truyền từ `main` |
| Thoát nếu thiếu `.env` (`fs.existsSync`) | `.env` tùy chọn (Docker không có file); luật vẫn bắt buộc qua `APP_NAME` |
| `.env.dev` / `.env.prod` theo `NODE_ENV` | Một `.env` cho dev; production dùng env var thật |

## Core concept

Cấu hình là một struct có kiểu, nạp một lần khi khởi động, kiểm tra ngay, rồi truyền giá trị xuống bằng tham số. Không có biến global, không có `os.Getenv` rải rác (xem `.claude/rules/coding.md`).

Thứ tự ưu tiên: env var thật, rồi `.env`, rồi `envDefault`.

### Vì sao mỗi service một `.env`

- Service A cần địa chỉ (URL) của service B, không cần toàn bộ biến của B. Trộn chung gây xung đột (ví dụ `PORT`).
- Phần trùng lặp thật sự chỉ là biến hạ tầng dùng chung (Mongo, Kafka...).
- Chưa tạo `.env` chung. Khi tới commit ~19–30 nếu cần, có thể thêm `.env.shared` và sửa `Load(files ...string)`.

## Architecture

```text
main.go ──► config.Load("services/invoice/.env")
              1. godotenv.Load      (file thiếu thì bỏ qua)
              2. env.ParseAs[Config] (đọc env var, áp default, báo mọi biến thiếu)
              3. validator.Struct    (min/max/oneof)
          lỗi ──► log "invalid config" ──► os.Exit(1)
          ok  ──► logger theo LOG_LEVEL ──► server dùng PORT, SHUTDOWN_TIMEOUT
```

## Implementation

| Biến | Kiểu | Mặc định | Luật |
| --- | --- | --- | --- |
| `APP_NAME` | string | (bắt buộc) | `required,notEmpty` |
| `PORT` | int | `8081` | `min=1,max=65535` |
| `LOG_LEVEL` | string | `info` | `oneof=debug info warn error` |
| `SHUTDOWN_TIMEOUT` | duration | `10s` | `min=1s` |

Files: `services/invoice/internal/config/config.go`, `services/invoice/.env.example`, `services/invoice/cmd/invoice/main.go`.

## Important code

```go
type Config struct {
	AppName         string        `env:"APP_NAME,required,notEmpty"`
	Port            int           `env:"PORT"             envDefault:"8081" validate:"min=1,max=65535"`
	LogLevel        string        `env:"LOG_LEVEL"        envDefault:"info" validate:"oneof=debug info warn error"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"  validate:"min=1s"`
}
```

Chỉ bỏ qua lỗi "file không tồn tại", mọi lỗi khác của `.env` vẫn dừng:

```go
if err := godotenv.Load(envFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
	return Config{}, fmt.Errorf("load .env: %w", err)
}
```

Kết quả chạy thật (build binary, chạy từ gốc repo):

```text
# có .env
time=... level=INFO msg=listening service=invoice addr=:8081
HTTP/1.1 200 OK            # GET /health/liveness

# thiếu .env (chạy binary từ thư mục tmp/, nên đường dẫn tương đối không thấy file), exit 1
level=ERROR msg="invalid config" error="parse env: env: required environment variable \"APP_NAME\" is not set"

# PORT=abc, exit 1
error="parse env: env: parse error on field \"Port\" of type \"int\": strconv.ParseInt: parsing \"abc\": invalid syntax"

# LOG_LEVEL=verbose, exit 1
error="validate config: Key: 'Config.LogLevel' Error:Field validation for 'LogLevel' failed on the 'oneof' tag"

# PORT=0 SHUTDOWN_TIMEOUT=0s, exit 1 (validator báo mọi field sai)
error="validate config: Key: 'Config.Port' ... failed on the 'min' tag\nKey: 'Config.ShutdownTimeout' ... failed on the 'min' tag"

# PORT=9090 (env var thật) trong khi .env ghi 8081: server nghe 9090
level=INFO msg=listening service=invoice addr=:9090
```

Lựa chọn thay thế đã bỏ:

- `spf13/viper`: quá lớn, nhiều magic.
- `kelseyhightower/envconfig`: lâu không phát hành.
- `LogLevel` kiểu `slog.Level`: `env` parse qua `encoding.TextUnmarshaler`, ngắn hơn nhưng giấu ví dụ `oneof` và thêm reflection phải giải thích.

## Common mistakes

- Chạy binary từ thư mục khác gốc repo: đường dẫn `services/invoice/.env` là tương đối với thư mục chạy, nên không tìm thấy file.
- Dùng `godotenv.Overload`: file sẽ ghi đè env var thật, phá cách Docker truyền cấu hình.
- Chỉ dùng `required` mà quên `notEmpty`: `APP_NAME=` vẫn lọt.
- Commit `.env` thật. `.gitignore` đã chặn `.env`, chỉ cho `.env.example`.
- Dùng `validate:"required"` cho số: `0` bị coi là thiếu.

## Interview questions

- Vì sao fail fast tốt hơn phát hiện cấu hình sai khi có request đầu tiên?
- Thứ tự ưu tiên giữa env var, `.env` và default là gì, vì sao?
- Struct tag hoạt động thế nào, Go biết đọc chúng ra sao?
- Vì sao không dùng biến global cho config?

## Things I should remember

- `config.Load` trả `error`, không panic; `main` quyết định thoát.
- Logger thật cần config, nên khi config lỗi dùng một logger text tạm ghi ra stderr.
- `go.mod` giờ có hai khối `require`: trực tiếp (3 thư viện của commit này) và `// indirect`; xem [go/02](02-go-modules-and-layout.md) mục "Vì sao `go.mod` có hai khối `require`".
- Air chưa theo dõi file `.env` (`include_ext = ["go"]`): đổi `.env` thì khởi động lại air tay.
- Shutdown bằng Ctrl+C không kiểm thử được trong script (kill cứng), cần thử tay.

## Exercises

1. Thêm `LOG_FORMAT` (`text` hoặc `json`) với `oneof`, chọn `slog.NewJSONHandler` theo giá trị.
2. Đặt `SHUTDOWN_TIMEOUT=abc` và đọc lỗi.
3. Thử đổi `godotenv.Load` thành `Overload`, chạy với `PORT=9090`, quan sát khác biệt.

## Commit 08: libs/config dùng chung

Service thứ hai (`bff`) cần cùng ba field (`APP_NAME`, `LOG_LEVEL`, `SHUTDOWN_TIMEOUT`) và cùng các bước nạp cấu hình như `invoice`. Đây là người dùng thứ hai nên code chuyển sang `libs/config` (quy tắc: `libs/` chỉ khi có từ 2 service dùng).

### Thuật ngữ mới

- **Struct embedding (nhúng struct):** khai báo `sharedconfig.Base` trong struct mà không đặt tên field. Mọi field của `Base` "thăng cấp" (field promotion): viết `cfg.AppName` thay vì `cfg.Base.AppName`. Giống thẻ nhân viên có sẵn phần "thông tin chung của công ty" in trước, mỗi phòng ban chỉ thêm phần riêng.
- **Hàm generic / type parameter `[T any]`:** hàm nhận thêm một "kiểu" làm tham số. `Load[Config](file)` nghĩa là "nạp env thành một `Config`". Giống khuôn bánh: cùng quy trình, mỗi lần đổ một hình khác. `any` nghĩa là T là kiểu bất kỳ.
- **Import alias:** đặt tên khác cho package khi import: `sharedconfig "github.com/pqan/einvoice/libs/config"`. Cần vì cả hai package đều tên `config`.

### Cấu trúc

- `libs/config/config.go`: `Base` (3 field, tag chuyển nguyên từ commit 07), `Load[T any](envFile) (T, error)`, `(Base) SlogLevel()`.
- `services/<svc>/internal/config/config.go`: `Config{ sharedconfig.Base; Port ... }` và `Load` một dòng gọi `sharedconfig.Load[Config]`. `main.go` của `invoice` không đổi.
- `PORT` nằm ở từng service vì `envDefault` chỉ có một giá trị: bff 8080, invoice 8081 (NestJS cũng để `PORT` trong từng `env.config.ts`).
- `INVOICE_URL` của bff kiểu `*url.URL`: `caarlos0/env` tự parse, URL hỏng thì dừng ngay lúc khởi động.

### Output thật

```text
$ INVOICE_URL=::bad bff
level=ERROR msg="invalid config" error="parse env: env: parse error on field \"InvoiceURL\" of type \"*url.URL\": unable to parse URL: parse \"::bad\": missing protocol scheme"
exit 1

$ LOG_LEVEL=verbose bff
level=ERROR msg="invalid config" error="validate config: Key: 'Config.Base.LogLevel' Error:Field validation for 'LogLevel' failed on the 'oneof' tag"
exit 1
```

`validator` đi vào struct nhúng (tên lỗi `Config.Base.LogLevel`); `env` parse field nhúng không cần tag thêm.

### Lựa chọn đã bỏ

- `Load(envFile, dst any) error`: dùng `any` khi đã có kiểu thật, người gọi phải nhớ truyền con trỏ.
- Field có tên `Base config.Base`: phải viết `cfg.Base.AppName`, không lợi gì.
- `envPrefix` cho từng nhóm: đổi tên biến, vỡ `.env` của commit 07.
- `NODE_ENV`/`IS_DEV` như NestJS: ở đây `LOG_LEVEL` đủ dùng, production dùng env var thật.

### Cần nhớ

- Hai package cùng tên `config` nên service phải dùng alias `sharedconfig`.
- Đổi tag trong `Base` ảnh hưởng mọi service.

### Q: Vì sao `cfg.GinMode()` gọi được trên `config.Config` trong khi method nằm ở `Base`? (câu hỏi của bạn trong buổi học)

Vì `Config` **nhúng** (embed) `Base`: trong struct ghi `sharedconfig.Base` mà không đặt tên field. Go "đẩy lên" (promote) mọi field và method của `Base` thành của `Config`:

```go
type Config struct {
	sharedconfig.Base // không có tên field = embedding
	Port int
}

cfg.GinMode()      // viết gọn, Go tự hiểu là cfg.Base.GinMode()
cfg.Base.GinMode() // viết đầy đủ, cùng kết quả
```

Đây là composition (ghép), không phải kế thừa: `Config` không phải một loại `Base`, nó chỉ chứa một `Base` và mượn method của nó. Receiver `(b Base)` của method vẫn nhận `cfg.Base`, nên `GinMode` chỉ thấy các field của `Base` (`LogLevel`), không thấy `Port`.
