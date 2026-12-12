# Tạo project Gin từ đầu (step by step)

Hướng dẫn độc lập với repo này: tạo một project mẫu `hello-gin` ở thư mục bất kỳ để làm quen Gin trước khi chuyển repo sang Gin (commit 18b–18g). Phiên bản dùng: Gin **v1.12.0** (theo `go-researcher`, yêu cầu Go từ 1.26; máy này Go 1.27.4). Kiểm bản mới nhất bằng `go list -m -versions github.com/gin-gonic/gin`.

## Thuật ngữ (đọc trước)

- **Gin**: framework web viết trên `net/http`. Nó thêm router có tham số, nhóm route, `gin.Context`, binding và middleware. Giống Express cho Node, nhẹ hơn NestJS nhiều.
- **Router**: bảng ghi "method + đường dẫn nào gọi hàm nào". Gin dùng cây tiền tố (radix tree) nên rất nhanh.
- **`gin.Context` (`c`)**: một object cầm cả request lẫn response của một lần gọi, thay cho cặp `w http.ResponseWriter, r *http.Request`.
- **Handler / middleware**: đều là `func(c *gin.Context)`. Middleware gọi `c.Next()` để chạy tiếp phần sau, hoặc `c.Abort()` để dừng.
- **Binding**: Gin đọc JSON/URI/query vào struct rồi kiểm tra bằng tag `binding:"..."` (dùng thư viện validator).

## 1. Cài đặt máy

1. Go: `go version` phải từ 1.26 trở lên (xem [windows-dev-environment.md](windows-dev-environment.md)).
2. VS Code, cài extension **Go** (id `golang.go`, của Go Team at Google). Đây là extension duy nhất cần thiết. Mở Command Palette (`Ctrl+Shift+P`) chạy **Go: Install/Update Tools** để cài `gopls` (language server: gợi ý code, đi tới định nghĩa, đổi tên).
3. Để format-on-save khớp với hook của repo, thêm vào `settings.json`: `"gopls": {"formatting.gofumpt": true}`.
4. Không cần thư viện hay extension nào khác để học Gin. Validator đi kèm theo Gin. Hot reload dùng `air` (repo này đã ghim: `make dev`).

## 2. Tạo module

```bash
mkdir hello-gin
cd hello-gin
go mod init example.com/hello-gin
go get github.com/gin-gonic/gin@v1.12.0
```

`go mod init` tạo `go.mod`; `go get` tải Gin và ghi vào `go.mod` + `go.sum`. Sau khi `main.go` đã import Gin, chạy `go mod tidy` để Gin chuyển từ `// indirect` thành dependency trực tiếp.

## 3. Server nhỏ nhất

`main.go`:

```go
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
```

`go run .` rồi `curl -i localhost:8080/ping`. `gin.H` chỉ là `map[string]any` để viết JSON nhanh.

## 4. Tham số đường dẫn và query

```go
r.GET("/users/:id", func(c *gin.Context) {
	id := c.Param("id")                 // /users/42 -> "42"
	page := c.DefaultQuery("page", "1") // /users/42?page=3 -> "3"
	c.JSON(http.StatusOK, gin.H{"id": id, "page": page})
})
```

Bản `net/http` tương ứng: `GET /users/{id}` và `r.PathValue("id")`. Gin dùng `:id`.

## 5. Nhóm route

```go
v1 := r.Group("/api/v1")
{
	v1.GET("/users/:id", getUser)
	v1.POST("/users", createUser)
}
```

Group gom tiền tố chung và middleware chung cho một nhóm route.

## 6. Binding và validate

```go
type createUserRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

func createUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, req)
}
```

`ShouldBindJSON` trả lỗi thay vì tự ghi response; dùng `ShouldBind...` (không dùng `Bind...`, vì `Bind...` tự ghi 400 và bạn mất quyền chọn dạng lỗi). Luôn `return` sau khi trả lỗi. Tương đương NestJS: DTO + `class-validator` + `ValidationPipe`.

## 7. Middleware tự viết

```go
func timing() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next() // chạy các middleware/handler phía sau
		log.Printf("%s %s %d %s", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), time.Since(start))
	}
}

func auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
			return
		}
		c.Next()
	}
}
```

Đăng ký: `r.Use(timing())` cho tất cả, hoặc `v1.Use(auth())` cho một group. `r.Use` chỉ áp cho route đăng ký **sau** nó. Sau `c.Abort...` phải `return`, vì Abort không dừng hàm hiện tại.

## 8. Chạy cho đúng

`r.Run(":8080")` tiện khi học nhưng không có timeout và không shutdown êm. Khi làm thật, `*gin.Engine` là một `http.Handler`, nên đưa vào `http.Server` như repo này đang làm:

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           r,
	ReadHeaderTimeout: 5 * time.Second,
}
```

Gin có hai chế độ: debug (in danh sách route, mặc định) và release (`gin.SetMode(gin.ReleaseMode)` hoặc biến môi trường `GIN_MODE=release`).

## 9. Gin không phải MVC

Gin chỉ là lớp HTTP. Nó **không** có controller, service, repository, module hay DI container như NestJS. Một handler Gin muốn làm gì cũng được, kể cả gọi thẳng database. Cấu trúc kiểu NestJS mình tự dựng bằng package và constructor (xem [coding.md](../../.claude/rules/coding.md)):

| NestJS | Go + Gin (repo này, từ commit 20) |
| --- | --- |
| Controller | `handler.go` (chỉ HTTP) |
| Service | `service.go` (không có kiểu `http`) |
| Repository / schema | `repository.go` (chỉ database) |
| DTO | `dto.go` |
| Module + DI | `<feature>.go` + constructor gọi tay trong `main.go` |

## 10. Gin trong repo này khác ví dụ trên chỗ nào

- Dùng `gin.New()` và middleware tự viết (`ProcessID`, `RequestLog`, `Recover`), không dùng `gin.Default()`. `gin.Recovery` nuốt `http.ErrAbortHandler` mà `ReverseProxy` cần, và không ghi body lỗi `{message, statusCode, processId}`.
- Process ID để trong `c.Request.Context()`, không dùng `c.Set`, để client HTTP đi ra đọc được.
- Chi tiết từng bước chuyển: xem mục từng commit 18b–18g trong [go/04-web-layer.md](../go/04-web-layer.md).

## Cần nhớ

1. `:id` và `*path` cùng vị trí trên cùng method sẽ làm Gin panic lúc khởi động.
2. `c.Next()`: code sau nó chạy sau handler. `Abort` dừng chuỗi nhưng không thoát hàm.
3. Dùng `ShouldBind...`, tự chọn dạng lỗi.
4. Gọi hàm khác (client HTTP, database) bằng `c.Request.Context()`, không truyền `c`.
