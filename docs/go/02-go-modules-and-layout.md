# Go modules, package và cấu trúc repo

> Commit 02 viết lý thuyết + bài tập (chạy trong thư mục tạm, chưa có `go.mod` trong repo). Commit 03/04/05/57/61 bổ sung code thật vào phần `Implementation` và `Important code`.
>
> Kiểm tra version (2026-12-09, nguồn https://go.dev/dl/): bản stable mới nhất `go1.27.5`; máy đang có `go1.27.4`. Quyết định ở commit 03: giữ `go1.27.4`, không nâng (bản vá không thêm tính năng cần cho bài học; `winget` cũng lỗi nguồn trên máy này).

## Thuật ngữ (đọc trước)

- **Package**: một thư mục chứa các file `.go` cùng khai báo `package xxx`. Giống một "ngăn kéo" code cùng chủ đề; đơn vị nhỏ nhất bạn `import`.
- **Module**: một cây thư mục có file `go.mod` ở gốc; gồm nhiều package, được đánh version chung. Giống một "cuốn sách" gồm nhiều "chương" (package). Repo này chỉ có **một** module.
- **Module path**: tên của module, dòng `module ...` đầu `go.mod`. Là tiền tố của mọi import path trong module. Ví dụ repo này: `github.com/pqan/einvoice`.
- **Import path**: chuỗi trong lệnh `import`, = module path + đường dẫn thư mục. Ví dụ `github.com/pqan/einvoice/libs/config`. Giống địa chỉ nhà: tên đường (module path) + số nhà (thư mục).
- **`package main`**: package đặc biệt, biên dịch ra file chạy được; phải có hàm `func main()`. Mỗi service có đúng một: `services/<name>/cmd/<name>/main.go`.
- **`go.mod`**: file khai báo module path, version Go, và các dependency cần. Giống `package.json` bên NestJS.
- **`go.sum`**: danh sách checksum (hash) của từng dependency đã tải, để phát hiện bị sửa. Không phải lockfile (xem phần so sánh). Không sửa tay.
- **MVS (minimal version selection)**: thuật toán chọn version dependency: lấy version **thấp nhất** thoả mọi yêu cầu `require`. Kết quả luôn lặp lại được mà không cần file lock. Giống họp chọn ngày: chọn ngày sớm nhất mà ai cũng đồng ý.
- **Module cache**: thư mục máy bạn lưu dependency đã tải (`go env GOMODCACHE`), dùng chung cho mọi project. Giống kho `node_modules` toàn cục, chỉ đọc.
- **GOPROXY**: máy chủ trung gian để tải module (mặc định `https://proxy.golang.org,direct`). Giống npm registry mirror.
- **Checksum DB (GOSUMDB)**: cơ sở dữ liệu công khai (`sum.golang.org`) lưu hash chuẩn của module; Go đối chiếu hash để biết proxy không đưa file bị đổi.
- **`internal/`**: thư mục tên `internal`; chỉ code nằm trong cây thư mục **cha** của nó mới import được. Trình biên dịch ép luật này. Giống phòng "chỉ nhân viên" trong toà nhà.
- **Toolchain**: bộ công cụ Go (compiler, linker, `go vet`, ...). `go` command có thể tự tải toolchain đúng version khi `go.mod` đòi bản mới hơn.
- **GOTOOLCHAIN**: biến môi trường quyết định có tự tải toolchain khác không (mặc định `auto`).
- **Build cache**: thư mục lưu kết quả biên dịch từng package (`go env GOCACHE`); lần build sau chỉ biên dịch lại phần đã đổi. Giống cache của Nx.
- **`go.work`**: file workspace gộp **nhiều module** để làm việc cùng lúc trên máy. Repo này không dùng.
- **`vendor/`**: thư mục chép sẵn mã dependency vào repo. Repo này không dùng.
- **`tool` directive** (Go 1.24+): dòng trong `go.mod` ghim một công cụ dòng lệnh (ví dụ linter) theo version để chạy bằng `go tool <tên>`.
- **`ignore` directive** (Go 1.25+): dòng trong `go.mod` bảo các lệnh `./...` bỏ qua một thư mục (ví dụ `ignore ./web/node_modules`).
- **Lockfile**: file khoá version chính xác của mọi dependency (như `pnpm-lock.yaml`). Go không cần vì MVS chọn version lặp lại được từ `go.mod`.
- **Exported / unexported** (commit 04): tên bắt đầu bằng chữ **hoa** (`Register`) thì package khác import được (exported); chữ **thường** (`livenessHandler`) chỉ dùng trong package (unexported). Go không có từ khoá `public`/`private`, chữ cái đầu quyết định. Giống cửa quầy lễ tân (hoa) và cửa nội bộ (thường).
- **`gofumpt`**: công cụ định dạng code, chặt hơn `gofmt` mặc định của Go. Giống máy tự căn lề cho cả nhóm cùng một kiểu.
- **`go vet`**: công cụ phân tích tĩnh, bắt lỗi dễ sai (ví dụ `Printf` sai format). Giống một lượt "soát lỗi chính tả" cho code.
- **commit-msg hook** (commit 06): script git chạy sau khi bạn gõ message, trước khi tạo commit. Git truyền đường dẫn file chứa message làm tham số đầu tiên (`$1`, thường là `.git/COMMIT_EDITMSG`). Thoát mã khác 0 thì commit bị huỷ. Giống bảo vệ kiểm vé trước cổng. Về `core.hooksPath` xem [commit 05](#commit-05-format-lint-và-git-hook).
- **`$1`** (commit 06): trong shell script, tham số dòng lệnh thứ nhất. Ở đây là đường dẫn file message.
- **`exec`** (commit 06): lệnh shell thay chính tiến trình shell bằng chương trình khác, nên mã thoát của Python trở thành mã thoát của hook.
- **Capture group (regex)** (commit 06): phần trong ngoặc `( )` của regex, lấy riêng ra được. `^(\w+)/([\w-]+): (.+)$` có 3 nhóm: type, scope, subject.
- **Scissors line** (commit 06): dòng `# ------------------------ >8 ------------------------` mà `git commit -v` chèn; mọi thứ sau nó (diff) git bỏ, không thuộc message.
- **BOM** (commit 06): vài ký tự vô hình đầu file UTF-8 mà một số editor Windows thêm; `encoding="utf-8-sig"` bỏ nó đi.
- **CRLF** (commit 06): xuống dòng kiểu Windows (`\r\n`); checker xoá `\r` trước khi tách dòng.

## What I learned

- Module là đơn vị version + phân phối; package là đơn vị import. Import path = module path + thư mục.
- `go.mod` liệt kê dependency trực tiếp và gián tiếp (đánh dấu `// indirect`); `go mod tidy` giữ danh sách đúng với code; `go.sum` ghi hash; `go mod tidy` giữ hai file khớp với code.
- `internal/` do compiler ép, không cần lint để giữ ranh giới giữa các service.
- Repo chọn **một module** ở gốc, không `go.work`.
- `go mod init` (go1.27.4) ghi `go 1.27.4` và **không** ghi dòng `toolchain` (đã chạy thật, xem Bài tập 1). Không tin trí nhớ hoặc tài liệu cũ: chạy kiểm.
- Module path quyết định cho commit 03: `github.com/pqan/einvoice`.

## So sánh với bản NestJS

Các file thật trong `D:\workspace\einvoice`:

| NestJS / Nx                                                               | Go (repo này)                                                                 |
| ------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `package.json` (dependencies)                                             | `go.mod` (`require`)                                                          |
| `pnpm-lock.yaml` (khoá version chính xác)                                 | `go.sum` (chỉ là checksum; version do MVS chọn từ `go.mod`, không cần lock)   |
| `pnpm-workspace.yaml` (nhiều package trong 1 repo)                        | Một module duy nhất; thư mục `services/`, `libs/` chỉ là package              |
| `tsconfig.base.json` `paths`: 14 alias riêng từng lib, ví dụ `"@common/constants/*": ["./libs/constants/src/lib/*"]` (L20-21) | Không có alias: import path = module path + thư mục, ví dụ `github.com/pqan/einvoice/libs/config` |
| `nx.json`, `apps/invoice/project.json` tag `scope:invoice` + lint ranh giới | `internal/` (compiler ép, vi phạm là lỗi build, không cần lint)              |
| `nx build invoice` / `nx serve invoice`                                   | `go build ./services/invoice/...` / `go run ./services/invoice/cmd/invoice`   |
| Nx cache                                                                  | Build cache của Go (`go env GOCACHE`)                                         |
| `apps/` (10 app)                                                          | `services/` (mỗi service: `cmd/<name>/main.go` + `internal/<feature>/`)       |
| `libs/` (14 lib)                                                          | `libs/` (chỉ tạo khi 2+ service dùng)                                         |
| `node_modules`                                                            | Module cache dùng chung (`go env GOMODCACHE`), không nằm trong repo          |

## Core concept

### 1. go.mod

Các directive:

- `module <path>`: module path.
- `go <version>`: version Go tối thiểu để build module này (và bật hành vi ngôn ngữ tương ứng).
- `toolchain <version>`: (tuỳ chọn) toolchain ưa thích. Lệnh `go` hiện không tự thêm dòng này (đã thấy khi chạy `go mod init`).
- `require <module> <version>`: dependency. Có `// indirect` nghĩa là code của bạn không import trực tiếp, chỉ cần vì dependency khác dùng.
- `replace <module> => <đường dẫn/ module khác>`: thay thế một module (ví dụ trỏ tới thư mục cục bộ). Dùng tạm để thử; xem bài lab dưới.
- `tool <package>`: ghim công cụ (Go 1.24+). Thêm bằng `go get -tool <package>`, chạy bằng `go tool <tên>`. Commit 02 chỉ giải thích; việc ghim tool nào (air, gofumpt...) quyết ở commit 03/05 vì golangci-lint khuyên cài binary riêng.
- `ignore <thư mục>`: (Go 1.25+) bỏ thư mục khỏi `./...`.

`go.sum` do Go tự quản. Sau `go get`, nó chứa 2 dòng mỗi module: hash của mã nguồn (`h1:...`) và hash của `go.mod` của module đó (`/go.mod h1:...`).

### 2. Module cache, GOPROXY, checksum DB

Khi cần `github.com/google/uuid v1.6.0`, Go hỏi `GOPROXY`, tải vào module cache, rồi đối chiếu hash với `GOSUMDB`. Lần sau lấy từ cache, không tải lại. Giá trị trên máy này:

```text
go env GOMODCACHE GOPROXY GOTOOLCHAIN GOSUMDB
%USERPROFILE%\go\pkg\mod
https://proxy.golang.org,direct
auto
sum.golang.org
```

### 3. internal/

`a/b/internal/c` chỉ import được từ code nằm dưới `a/b/`. Trong repo này:

- `services/invoice/internal/...` chỉ code trong `services/invoice/` import được.
- `services/bff` **không** import được `services/invoice/internal/...` (lỗi build). Service nói chuyện với nhau qua HTTP/gRPC/Kafka (xem [architecture](../../.claude/rules/architecture.md); lịch sử setup: [commit 01](../lessons/commit-01-setup-tooling.md)), không qua import.
- `libs/` không có `internal/` ở gốc, nên mọi service import được.

### 4. cmd/<name>/main.go

Mỗi chương trình chạy được nằm ở `cmd/<name>/` với `package main`. `main.go` chỉ **nối dây** (đọc config, tạo repo/service/handler, chạy server); logic ở `internal/<feature>/`. Chạy bằng `go run ./services/invoice/cmd/invoice` (đường dẫn package, không phải đường dẫn file).

### 5. Lệnh go thường dùng

| Lệnh                         | Làm gì                                                                                   |
| ---------------------------- | ---------------------------------------------------------------------------------------- |
| `go build ./...`             | biên dịch mọi package (kiểm tra compile; không tạo file với nhiều package)                |
| `go run ./cmd/x`             | biên dịch + chạy package `main`                                                          |
| `go vet ./...`               | phân tích tĩnh                                                                           |
| `go fmt ./...` / `gofumpt`   | định dạng code (repo dùng `gofumpt`, chặt hơn `gofmt`)                                   |
| `go mod tidy`                | thêm dependency thiếu, xoá dependency thừa, cập nhật `go.sum`                            |
| `go get <mod>@<ver>`         | thêm/nâng/hạ dependency trong `go.mod` (**sửa go.mod**)                                  |
| `go install <pkg>@<ver>`     | biên dịch + cài **binary** vào `GOBIN` (không sửa go.mod của bạn)                        |
| `go tool <tên>`              | chạy tool dựng sẵn (`vet`, `compile`...) hoặc tool ghim bằng `tool` directive            |
| `go list ./...`              | liệt kê package (`-m all`: liệt kê module)                                               |
| `go env <KEY>`               | in biến môi trường Go                                                                    |

Build cache: `go env GOCACHE` = `<GOCACHE>` (trên Windows nằm dưới `%LOCALAPPDATA%\go-build`).

### 6. GOTOOLCHAIN

Mặc định `auto`: nếu `go.mod` ghi `go 1.27.5` mà máy chỉ có 1.27.4, lệnh `go` tự tải toolchain 1.27.5 (qua module cache) rồi dùng nó. Bản 1.27.5 là bản vá (patch) của cùng dòng 1.27.

### 7. Một module hay nhiều module + go.work

Quyết định (nhắc lại commit 01): **một module** ở gốc (`go.mod` duy nhất).

- Lý do: một repo deploy chung, một version Go và một bộ dependency thống nhất; `internal/` đã đủ ép ranh giới service.
- Nhiều module + `go.work`: mỗi service một `go.mod`, `go.work` gộp lại để dev. Thêm `replace`, version lib dễ lệch nhau, không có lợi khi mọi thứ ở một repo. Tài liệu Go (https://go.dev/ref/mod) nói commit `go.work` là "generally inadvisable" (thường không nên): `go.work` dành cho làm việc nhiều module cùng lúc trên máy.
- `vendor/`: chép dependency vào repo để build không cần mạng. Repo không dùng; module cache + checksum DB đã đủ.

### 8. Module path: `github.com/pqan/einvoice`

Hai lựa chọn: `github.com/<owner>/<repo>` (chuẩn: module path trùng địa chỉ repo, nên người khác tải được bằng chính path đó) hoặc tên ngắn như `einvoice-go` (không gắn với host nào). Repo này chọn path theo địa chỉ GitHub. **Quyết định: `github.com/pqan/einvoice`.** Commit 03 chạy `go mod init github.com/pqan/einvoice`.

## Architecture

Cây thư mục dự kiến (từ `.claude/rules/coding.md`):

```text
go.mod                 module github.com/pqan/einvoice (commit 03)
libs/                  code dùng chung (config, httpx, logx, problem, httpclient, ...)
proto/                 hợp đồng gRPC (.proto, buf)
services/
  bff/ invoice/ product/ user-access/ authorizer/ pdf-generator/ media/ mail/
    cmd/<name>/main.go     package main, chỉ nối dây
    internal/<feature>/    handler, service, repository, dto
docker/                compose + cấu hình hạ tầng
docs/                  PLAN.md, lessons/, go/, setup/
```

Luật import:

```text
services/invoice/cmd/invoice      ──►  services/invoice/internal/...   OK (cùng cây)
services/invoice/internal/...     ──►  libs/...                        OK
services/bff/internal/...         ──►  services/invoice/internal/...   CẤM (lỗi build)
libs/...                          ──►  services/...                    không nên (lib không phụ thuộc service)
bất kỳ package                    ──►  vòng import                      CẤM (Go không cho)
```

## Implementation

Commit 03 tạo `go.mod`. Commit 04 thêm `libs/` đầu tiên (xem mục "Commit 04" cuối file).

## Important code

Bài lab chạy trong thư mục tạm (ngoài repo). `go.mod` thật của repo sau commit 03 giống thế này (xem thêm mục "Commit 03" cuối file):

```text
module github.com/pqan/einvoice

go 1.27.4
```

## Common mistakes

- Sửa tay `go.sum`. Để `go mod tidy` / `go get` quản.
- Quên `go mod tidy` sau khi thêm/bỏ import: `go.mod` thừa hoặc thiếu dependency (xem Bài tập 1, bước tidy).
- Tên package khác tên thư mục (hợp lệ nhưng gây rối; trừ `package main`). Giữ tên package = tên thư mục.
- Vòng import: package A import B, B import A. Go cấm: tách phần chung ra package thứ ba.
- Package `util` / `common`: "ngăn kéo rác". Đặt theo chức năng (`problem`, `httpclient`).
- Commit `go.work`: gây lệch với môi trường người khác (và repo này dùng một module nên không cần).
- Nhầm `go install` (cài binary) với `go get` (sửa `go.mod` dependency).
- Chạy `go run main.go` thay vì `go run ./cmd/x`: chỉ biên dịch đúng file đó; nếu `main` có nhiều file `.go` sẽ thiếu hàm. Dùng đường dẫn package.

## Interview questions

1. Khác nhau giữa module và package? Import path hình thành thế nào?
2. `go.mod` và `go.sum` khác nhau thế nào? `go.sum` có phải lockfile không?
3. MVS là gì? Vì sao Go không cần file lock?
4. `// indirect` nghĩa là gì? `go mod tidy` làm gì?
5. Quy tắc `internal/` là gì và ai ép nó?
6. `go get` khác `go install` thế nào?
7. Khi nào dùng `go.work`? Vì sao repo này chỉ dùng một module?
8. `GOTOOLCHAIN=auto` làm gì khi `go.mod` đòi version cao hơn bản đang cài?

## Things I should remember

- Một repo = một `go.mod` ở gốc; module path `github.com/pqan/einvoice`.
- Import path = module path + thư mục; không có alias như `tsconfig paths`.
- `internal/` do compiler ép: service không import nội bộ của service khác.
- `go get` sửa `go.mod`; `go install` cài binary; `go mod tidy` đồng bộ.
- Chạy theo đường dẫn package: `go run ./services/invoice/cmd/invoice`.
- Không sửa tay `go.sum`; không commit `go.work`.
- Đo thật thay vì nhớ: `go mod init` ghi `go 1.27.4`, không có dòng `toolchain`.

## Exercises

### Bài 1. Lab trong thư mục tạm (output thật, go1.27.4, rút gọn)

Làm ở thư mục ngoài repo (ví dụ `%TEMP%\gomod-lab`).

```text
$ go version
go version go1.27.4 windows/amd64

$ go mod init example.com/lab
go: creating new go.mod: module example.com/lab

$ cat go.mod
module example.com/lab

go 1.27.4
```

Không có dòng `toolchain`. Tạo hai file:

```go
// internal/greet/greet.go
package greet

func Hello(name string) string { return "hello, " + name }
```

```go
// cmd/hello/main.go
package main

import (
	"fmt"

	"example.com/lab/internal/greet"
)

func main() { fmt.Println(greet.Hello("einvoice")) }
```

```text
$ go run ./cmd/hello
hello, einvoice
$ go build ./... && go vet ./...      (không in gì = OK)
$ go list ./...
example.com/lab/cmd/hello
example.com/lab/internal/greet
```

Thử import `internal` từ module khác (`example.com/other`, có `main.go` chứa `import _ "example.com/lab/internal/greet"`):

```text
$ go build ./...                      (chưa require module lab)
main.go:3:8: no required module provides package example.com/lab/internal/greet; to add it:
	go get example.com/lab/internal/greet

$ go mod edit -require=example.com/lab@v0.0.0 -replace=example.com/lab=../lab
$ go build ./...
package example.com/other
	main.go:3:8: use of internal package example.com/lab/internal/greet not allowed
```

Thêm dependency (chỉ trong lab):

```text
$ go get github.com/google/uuid@latest
go: downloading github.com/google/uuid v1.6.0
go: added github.com/google/uuid v1.6.0

$ cat go.mod
module example.com/lab

go 1.27.4

require github.com/google/uuid v1.6.0 // indirect

$ cat go.sum
github.com/google/uuid v1.6.0 h1:NIvaJDMOsjHA8n1jAhLSgzrAzy1Hgr+hNrb57e+94F0=
github.com/google/uuid v1.6.0/go.mod h1:TIyPZe4MgqvfeYDBFedMoGGpEw/LqOeaOT+nhxU+yHo=
```

Code chưa import `uuid` nên `go mod tidy` **xoá** dòng `require`:

```text
$ go mod tidy ; cat go.mod
module example.com/lab

go 1.27.4
```

Sửa `cmd/hello/main.go` để `import "github.com/google/uuid"` và dùng nó, rồi `go mod tidy`:

```text
go: finding module for package github.com/google/uuid
go: found github.com/google/uuid in github.com/google/uuid v1.6.0

$ cat go.mod
module example.com/lab

go 1.27.4

require github.com/google/uuid v1.6.0

$ go list -m all
example.com/lab
github.com/google/uuid v1.6.0
```

Giờ `require` không còn `// indirect` vì code import trực tiếp. `go tool` (không tham số) liệt kê tool dựng sẵn (output thật, go1.27.4):

```text
asm
cgo
compile
cover
fix
link
preprofile
vet
```

`go help tool` (rút gọn, không đầy đủ):

```text
usage: go tool [-n] command [args...]

Tool runs the go tool command identified by the arguments.

Go ships with a number of builtin tools, and additional tools
may be defined in the go.mod of the current module. 'go get -tool'
can be used to define additional tools in the current module's
go.mod file. See 'go help get' for more information.
```

### Bài 2. Mô tả bằng lời vì sao lỗi "use of internal package ... not allowed" xảy ra, và sửa thế nào để module `other` dùng được code của `lab` (gợi ý: đưa package ra ngoài `internal/`, hoặc đặt cả hai trong cùng cây thư mục).

### Bài 3. Chạy `go env GOMODCACHE`, mở thư mục đó và tìm `github.com/google/uuid@v1.6.0`.

### Bài 4. Vẽ cây import hợp lệ/cấm cho `services/bff`, `services/invoice`, `libs/config` (dựa vào phần Architecture).

### Bài 5. Chạy `go help tool` và `go tool -n vet`; giải thích `tool` directive khác `go install` thế nào.

### Bài 6. So sánh `go.sum` ở Bài 1 với `pnpm-lock.yaml` trong `D:\workspace\einvoice`: dòng nào có version, dòng nào chỉ có hash? Vì sao Go chọn được version mà không cần lock?

## Commit 03: go.mod thật

`go mod init github.com/pqan/einvoice` (go1.27.4) in ra `go: creating new go.mod`, file chỉ có `module` và `go 1.27.4`, không có `toolchain`.

Sau `go get -tool github.com/air-verse/air@v1.67.5`:

```text
module github.com/pqan/einvoice

go 1.27.4

tool github.com/air-verse/air

require (
	dario.cat/mergo v1.0.2 // indirect
	github.com/air-verse/air v1.67.5 // indirect
	... (8 dòng indirect nữa: brotli, fatih/color, fsnotify, godotenv, go-colorable, go-isatty, go-toml, x/sys)
)
```

- `tool` ghim air; `require` đánh `// indirect` vì code service không import air.
- Chạy: `go tool air` (dùng đúng version đã ghim, không cài global). Cấu hình ở `.air.toml` gốc repo.
- Các dependency gián tiếp của air nằm chung `go.mod` với dependency của service (chấp nhận).

### Q: go.sum là gì và tạo ra bằng cách nào? (câu hỏi của bạn trong buổi học)

**go.sum là gì.** File khoá toàn vẹn: mỗi dòng là `<module> <version> h1:<hash>`. `h1:` là mã băm SHA-256 của nội dung module. Mỗi module thường có hai dòng: một cho mã nguồn, một cho file `go.mod` của nó (hậu tố `/go.mod`).

```text
github.com/air-verse/air v1.67.5 h1:...
github.com/air-verse/air v1.67.5/go.mod h1:...
```

**Không tự viết go.sum.** Go tạo và cập nhật nó mỗi khi lệnh `go` cần tải module. Nó không có trước khi có dependency đầu tiên: ngay sau `go mod init`, `go.mod` có nhưng `go.sum` chưa có (commit 03 chỉ có `go.sum` sau `go get -tool air`).

| Lệnh | Tác dụng lên go.sum |
| ---- | ------------------- |
| `go get <module>@<version>` | tải module, thêm hash |
| `go get -tool <module>@<version>` | như trên, cho công cụ dev |
| `go mod tidy` | thêm hash còn thiếu, xoá hash của module không dùng nữa |
| `go build` / `go run` / `go test` | thêm hash còn thiếu nếu `go.mod` đã có module nhưng `go.sum` thiếu |
| `go mod download` | tải mọi module trong `go.mod`, ghi hash |
| `go mod verify` | băm lại cache, so với `go.sum`; không ghi gì |

**Hash từ đâu ra.** Lần đầu thấy một module, Go tải về, tự băm, hỏi checksum DB (`sum.golang.org`, xem mục 2) xem hash đó có khớp với cả thế giới không, rồi mới ghi vào `go.sum`. Từ lần sau, nội dung tải về phải khớp dòng đã ghi, nếu không build báo `SECURITY ERROR`.

**Làm lại từ đầu.** Xoá `go.sum` rồi chạy `go mod tidy` hoặc `go mod download` sẽ sinh lại đủ (cần mạng). Hash cuối cùng giống nhau vì Go chọn phiên bản theo `go.mod`, không theo `go.sum`.

**Quy tắc**

- Commit cả `go.mod` lẫn `go.sum`. Thiếu `go.sum` thì máy khác (CI, đồng đội) không kiểm tra được và có thể lỗi `missing go.sum entry`.
- Không sửa tay. Hash sai thì dùng `go mod tidy`; không bao giờ xoá dòng để "qua" lỗi `SECURITY ERROR`, vì đó là dấu hiệu nội dung module bị đổi.
- Khác `pnpm-lock.yaml`/`package-lock.json` bên NestJS: file lock của Node *chọn* phiên bản (cây phụ thuộc chính xác). `go.sum` *không chọn* gì, chỉ kiểm chứng. Phiên bản do `go.mod` quyết định (thuật toán MVS: chọn phiên bản tối thiểu thoả mọi yêu cầu).

### Q: Các dòng trong `require (...)` là thư viện phải không? Làm sao biết dự án cần cài thư viện nào? (câu hỏi của bạn trong buổi học)

Đúng, mỗi dòng trong `require` là một module (thư viện) mà dự án phụ thuộc, kèm version:

```go
require (
    github.com/air-verse/air v1.67.5 // indirect
    github.com/fsnotify/fsnotify v1.9.0 // indirect
    ...
)
```

**`// indirect`** nghĩa là code của repo không `import` module đó trực tiếp. Nó có mặt vì module khác cần. Ở commit 03, `air` (hot reload) được thêm bằng `go get -tool`, nên chính `air` và các thư viện `air` dùng (`fsnotify`, `godotenv`, `fatih/color`, ...) đều là `indirect`. Khi code import trực tiếp một module, `go mod tidy` sẽ bỏ dấu `// indirect`.

### Q: Vì sao `go.mod` có hai khối `require (...)` riêng? Có mục đích gì không? (câu hỏi của bạn trong buổi học)

Hai khối chỉ để dễ đọc, Go không đổi cách build vì chúng. Từ Go 1.17, `go mod tidy` tự chia:

- Khối đầu: dependency **trực tiếp** (code của repo có `import`). Ở commit 07: `caarlos0/env/v11`, `validator/v10`, `godotenv`.
- Khối sau: dependency **gián tiếp**, mỗi dòng có `// indirect` (do thư viện khác kéo vào: `go-urn`, `x/crypto`, `x/text`, cả cây của `air`).

Chỉ có comment `// indirect` mang ý nghĩa; tách khối là cách `go mod tidy` sắp xếp. Mục đích: nhìn khối đầu là biết repo thực sự dùng gì, khối sau là "hành lý" kéo theo. Review diff `go.mod` cũng gọn hơn.

Vì sao commit 07 lại thành hai khối? Trước đó (commit 03–06) code chưa import thư viện ngoài nào, nên mọi dòng đều `// indirect` (chỉ có air) và chỉ có một khối. Commit 07 thêm `import` trực tiếp ba thư viện, nên `go mod tidy` tách chúng lên khối đầu. `godotenv` trước đây `indirect` (air dùng); giờ code ta import nó nên dấu `// indirect` bị bỏ và nó chuyển lên khối đầu.

Nếu bạn tự sửa tay và đặt sai khối, `go build` vẫn chạy; lần `go mod tidy` sau sẽ sắp xếp lại. Nhắc lại ở [03-configuration](03-configuration.md).

### Q: `go vet` là gì? (câu hỏi của bạn trong buổi học)

Công cụ phân tích tĩnh có sẵn trong Go: đọc code (không chạy) và báo chỗ compile được nhưng gần như chắc chắn là bug. Ví dụ `fmt.Printf("%d", "abc")` (format không khớp kiểu), copy `sync.Mutex` theo giá trị, code không bao giờ chạy tới, struct tag sai cú pháp, quên gọi `cancel()` của `context.WithCancel`.

```bash
go vet ./...   # không in gì = sạch; có lỗi thì in file:line và exit code khác 0
```

Khác `go build` (chỉ kiểm tra cú pháp và kiểu) và `golangci-lint` (gộp nhiều linter, trong đó có các kiểm tra của vet). Bên NestJS gần với `tsc --noEmit` + một phần ESLint.

**Làm sao biết cần thư viện nào**

1. **Tự quyết khi viết code.** Cần chức năng nào thì dùng thư viện chuẩn (stdlib) trước; thiếu mới chọn thư viện ngoài. Stack đã chọn của repo nằm trong `CLAUDE.md` (`mongo-driver/v2`, `pgx`, `franz-go`, `gin`, ...).
2. **Viết `import` trước, để Go ghi `go.mod` sau.** Khác Node (`npm install` trước rồi mới `import`):

   | Lệnh | Tác dụng |
   | ---- | -------- |
   | `go get <module>@<version>` | thêm hoặc nâng version một module |
   | `go get -tool <module>@<version>` | thêm công cụ dev (như `air`), ghi vào directive `tool` |
   | `go mod tidy` | thêm module code đang import mà `go.mod` thiếu, xoá module không dùng nữa |

3. **Clone dự án có sẵn thì không phải chọn gì.** `go.mod` + `go.sum` đã liệt kê đủ. `go build ./...` hoặc `go mod download` tự tải về module cache.
4. **Xem dự án đang dùng gì:**

   | Lệnh | Cho biết |
   | ---- | -------- |
   | `go list -m all` | mọi module (trực tiếp + gián tiếp) |
   | `go mod graph` | module nào cần module nào |
   | `go mod why <module>` | vì sao module này có mặt |

## Commit 04: `libs/` đầu tiên

`libs/health/health.go` (package `health`) là code dùng chung đầu tiên. Chuyển bằng `git mv` từ `services/invoice/cmd/invoice/health.go` để giữ lịch sử (`git log --follow`). Chỉ export một hàm:

```go
// Register adds GET /health/liveness, /health/readiness and /health/startup to mux.
func Register(mux *http.ServeMux) { ... }
```

`services/invoice/cmd/invoice/main.go` import bằng đường dẫn đầy đủ, không có alias:

```go
import "github.com/pqan/einvoice/libs/health"
// ...
mux := http.NewServeMux()
health.Register(mux)
```

Output thật:

```text
$ go list ./...
github.com/pqan/einvoice/libs/health
github.com/pqan/einvoice/services/invoice/cmd/invoice

$ go list -deps ./services/invoice/cmd/invoice | grep pqan
github.com/pqan/einvoice/libs/health
github.com/pqan/einvoice/services/invoice/cmd/invoice
```

Không cần `go.mod` riêng, không cần cấu hình đường dẫn: một module nên mọi thư mục dưới gốc là package import được. `libs/` không nằm trong `internal/` nên mọi service import được.

So sánh NestJS (commit `da10011`): `libs/constants` cần `project.json`, `tsconfig.lib.json` và dòng path `@common/constants/*` trong `tsconfig.base.json`. Go: import path = module path + thư mục, không có bước đăng ký.

Quy tắc "lib chỉ tồn tại khi 2+ service dùng": hôm nay 1 người dùng (invoice), người thứ hai là bff ở commit 08. Đã bỏ: `libs/constants` (port là config theo service, commit 07), `libs/server` (hình dạng còn đổi, giấu shutdown đi mất bài học commit 03), package rỗng.

## Commit 05: format, lint và git hook

Thuật ngữ mới:

- **Formatter vs linter:** formatter sửa hình thức code (thụt lề, thứ tự import) tự động; linter tìm lỗi/mùi code và chỉ báo, không đổi nghĩa chương trình.
- **gofumpt:** `gofmt` nghiêm hơn (vd `var x = 1` thành `x := 1`, bỏ dòng trống đầu block). Giống prettier bên NestJS.
- **goimports:** sắp xếp và nhóm import: thư viện chuẩn, dòng trống, rồi code của repo (`github.com/pqan/einvoice/...`).
- **golangci-lint v2:** một công cụ chạy nhiều linter và cả formatter (gofumpt, goimports nhúng sẵn), cấu hình một file `.golangci.yml`. Giống eslint.
- **git hook / `core.hooksPath`:** script git tự chạy ở các bước như pre-commit; `git config core.hooksPath .githooks` bảo git dùng thư mục `.githooks/` được commit chung (giống husky).
- **Staged / index:** vùng chứa các file sẽ vào commit kế tiếp (`git add`). Hook format file staged rồi `git add` lại.
- **Exit code chặn commit:** hook thoát với mã khác 0 thì git huỷ commit; thoát 0 thì tiếp tục.

Cấu hình `.golangci.yml`:

- Linter: `default: standard` (errcheck, govet, ineffassign, staticcheck, unused) cộng `bodyclose`, `noctx`, `errorlint`, `sloglint` (`kv-only`), `misspell`, `unconvert`, `nolintlint`. Mỗi cái bảo vệ một quy tắc trong `.claude/rules/coding.md`.
- Formatter: `gofumpt` + `goimports` với `local-prefixes: github.com/pqan/einvoice`.
- Trước commit này, `golangci-lint fmt` không làm gì vì chưa bật formatter nào.

Hook `.githooks/pre-commit`:

1. Có file Go staged: từ chối nếu file còn thay đổi chưa stage; `golangci-lint fmt` trên file staged rồi `git add` lại.
2. `golangci-lint run` cả module (lỗi thì chặn). Thiếu golangci-lint: cảnh báo và chạy `go vet ./...`.
3. `graphify update` và `memorygraph export`: lỗi chỉ cảnh báo, không chặn. `filter-memories.py` giữ memory có tag `einvoice-go`.

So sánh NestJS (commit `b694648`): prettier ~ gofumpt, eslint ~ golangci-lint, husky ~ `core.hooksPath`, lint-staged ~ vòng lặp `$staged`.

Output thật (diff file xấu trong thư mục tạm):

```text
$ golangci-lint fmt -d -c .golangci.yml bad.go
 package main
+
 import (
-"github.com/pqan/einvoice/libs/health"
-"fmt"
+	"fmt"
+
+	"github.com/pqan/einvoice/libs/health"
 )
...
-
- var x = 1
+	x := 1
```

Chạy hook tay: `sh .githooks/pre-commit; echo exit=$?` (cây sạch cho exit=0).

## Commit 06: commit-msg hook

Hook đã có trong repo từ commit 01. Commit này chỉ kiểm tra trên repo này và ghi tài liệu; không đổi code hook.

Thuật ngữ mới của commit này (commit-msg hook, `$1`, `exec`, capture group, scissors line, BOM, CRLF) nằm ở phần [Thuật ngữ (đọc trước)](#thuật-ngữ-đọc-trước) đầu file.

Luồng chạy:

```text
git commit -m "..."
  -> .githooks/commit-msg            (sh: tìm .venv/Scripts/python.exe, thiếu thì chỉ cảnh báo, exit 0)
  -> .githooks/check-commit-msg.py   (exec, stdlib Python)
     -> clean()     bỏ dòng # và phần sau scissors, bỏ dòng trống cuối
     -> validate()  header theo regex, type, độ dài, dòng trống, độ dài dòng body
  -> exit 0: commit tiếp tục | exit 1: in lỗi ra stderr, commit bị huỷ
```

So sánh NestJS:

| NestJS (`D:\workspace\einvoice`) | Repo này |
| --- | --- |
| `.husky/commit-msg` (`pnpm dlx commitlint --edit $1`), commit `a149e73` | `.githooks/commit-msg` |
| `commitlint.config.js` (luật thật ở commit `2de44d6`) | hằng số trong `.githooks/check-commit-msg.py` |
| `@commitlint/cli` trong `package.json` | Python stdlib trong `.venv`, không cần dependency |

Lưu ý: `a149e73` chỉ `extends: ['@commitlint/config-conventional']` (chấp nhận `chore(setup):`). Luật `<type>/<scope>:` nằm ở `2de44d6`, nên Python port từ commit đó.

Bảng luật:

| Luật commitlint | Trong `check-commit-msg.py` |
| --- | --- |
| `headerPattern /^(\w+)\/([\w-]+): (.+)$/` | `HEADER_PATTERN` (`re.ASCII` để `\w` giống JS) |
| `type-enum` | `TYPES` (feat, fix, docs, style, refactor, test, chore, revert) |
| header 10 đến 160 ký tự | `HEADER_MIN`, `HEADER_MAX` |
| `body-max-line-length` 120 | `BODY_MAX`, áp cho mọi dòng sau header (commitlint footer là 100; ở đây dùng một số cho đơn giản) |
| subject-case tắt | không kiểm tra |
| (thêm) dòng trống sau header | `validate()`: "Leave a blank line..." |
| (bỏ qua) Merge, Revert, fixup!, squash!, amend! | `IGNORED_PREFIXES` |

Quyết định: giữ checker Python (đã có 25 test, chạy ~0.12s; `go run` tương đương ~0.4s đến 1.2s; Node commitlint cần `package.json` + `node_modules` trong repo Go; `sh` thuần đếm byte nên dòng tiếng Việt bị tính quá dài). Thiếu `.venv` chỉ cảnh báo để clone mới vẫn commit được. Cài hook là một lần mỗi clone (`git config core.hooksPath .githooks`); git không tự cài như `prepare` của husky.

Output thật:

```text
$ .venv/Scripts/python.exe .githooks/test_check_commit_msg.py
Ran 25 tests in 0.008s
OK

$ sh .githooks/commit-msg bad.txt      # "chore(setup): x"
commit-msg: Header does not match '<type>/<scope>: <subject>': 'chore(setup): x'
  Example: chore/setup: setup commitlint for commit-msg
exit 1

$ sh .githooks/commit-msg good.txt     # "chore/setup: add commit-msg hook"
exit 0
```

Bẫy:

- Hook chạy trước khi git xoá dòng `#`, nên `clean()` tự bỏ chúng.
- `git commit -v` thêm diff sau scissors; `clean()` cắt từ đó.
- Editor Windows có thể thêm CRLF/BOM; checker xử lý cả hai.
- `git commit --no-verify` bỏ qua hook (và cả pre-commit).
- `python -m unittest .githooks/test_check_commit_msg.py` lỗi `ValueError: Empty module name`; chạy thẳng file.

Bài tập:

1. `git commit --allow-empty -m "fix: x"` và đọc lỗi (không có gì được commit).
2. Lặp lại với `--no-verify` để thấy hook bị bỏ qua (nhớ `git reset --soft HEAD~1` sau đó nếu tạo commit rỗng).
3. `git log -1 --format=%B > tmp.txt` rồi `sh .githooks/commit-msg tmp.txt` để kiểm tra message của commit cũ.

## Commit 08: service thứ hai bff, libs/ người dùng thứ hai

- Thêm `services/bff/` cùng khung với invoice: `cmd/bff/main.go` (chỉ nối dây) + `internal/config` + `internal/proxy`.
- `libs/` có hai người dùng: `libs/health` (invoice + bff) và `libs/config` (invoice + bff). Đây đúng quy tắc "vào `libs/` khi có 2+ service dùng".
- `internal/` vẫn giữ ranh giới: bff không import được `services/invoice/internal/...`; hai service chỉ chung nhau qua `libs/`.
- Hai package cùng tên `config` (`libs/config` và `services/<svc>/internal/config`) nên import bằng alias `sharedconfig`.
- Cổng dự kiến: bff 8080, invoice 8081, product 8082, user-access 8083, authorizer 8084, pdf-generator 8085, media 8086, mail 8087 (chỉ ghi trong docs, chưa tạo).
- Chỉ thêm bff; sáu service rỗng khác bị bỏ (NestJS d7e7816 cũng chỉ có bff).

### Q: `internal/` để làm gì? Có cần không? Bỏ đi thì sao? (câu hỏi của bạn trong buổi học, commit 18a)

`internal` là quy tắc do **compiler Go** áp: package nằm dưới `.../internal/...` chỉ được import bởi code nằm trong thư mục **cha** của `internal`. Ở repo này, `services/invoice/internal/...` chỉ `services/invoice/...` import được; `services/bff` hay `libs` import vào sẽ lỗi biên dịch (`use of internal package not allowed`).

- **Vì sao dùng:** một module chứa nhiều service. `internal` giữ ranh giới "mỗi service tự sở hữu code của nó": bff không thể với vào config hay module của invoice. Muốn dùng chung thì phải đưa lên `libs/` (công khai, có chủ ý). Giống `private` ở cấp package.
- **Có cần không:** không bắt buộc. Bỏ đi thì code vẫn build và chạy y hệt; `main.go` ở `cmd/` không cần `internal` để chạy.
- **Bỏ đi thì sao:** mất lớp bảo vệ. Service này import nhầm code của service kia vẫn biên dịch được, ranh giới chỉ còn dựa vào kỷ luật. Với thư viện công khai thì phần "bề mặt API" bị lộ hết, người ngoài import rồi sau này bạn đổi tên là vỡ code của họ.

### Q: Có nên tách interface ra file riêng rồi implements như Spring Boot không? (câu hỏi của bạn trong buổi học)

Không. Go khai báo interface ở **package dùng nó** (consumer), nhỏ 1–3 method, ví dụ `invoiceRepo` nằm ngay trong `service.go`. Kiểu nào có đủ method thì tự thỏa interface, không cần `implements`, nên không có "file contract" riêng. Chỉ khi nhiều package cùng cần một contract thì nó mới được đưa vào `libs/`.
