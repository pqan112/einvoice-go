# Cài môi trường Windows cho einvoice-go

## Go

```powershell
winget install GoLang.Go
go version
```

Kiểm tra bản mới nhất tại https://go.dev/dl/ (không đoán số phiên bản). Nâng cấp: `winget upgrade GoLang.Go`, mở terminal mới, chạy lại `go version`.

## Công cụ Go (cài khi tới commit cần dùng)

```powershell
# lint + format (commit 05), cài theo hướng dẫn chính thức của golangci-lint v2
# gofumpt và goimports đã nhúng sẵn trong golangci-lint, không cài riêng. Cấu hình: .golangci.yml
winget install GolangCI.golangci-lint
golangci-lint fmt      # format (gofumpt + goimports), sửa file tại chỗ; thêm -d để chỉ xem diff
golangci-lint run      # lint cả module
# Editor: VS Code cần "gopls": {"formatting.gofumpt": true} để format-on-save khớp hook; GoLand dùng plugin gofumpt.
# hot reload (commit 03): ghim version trong go.mod (Go 1.24+), chạy bằng `go tool air`
go get -tool github.com/air-verse/air@v1.67.5
go tool air
# Lưu ý Windows: air luôn dừng app bằng TASKKILL /F nên graceful shutdown không chạy dưới air.
# Muốn thấy shutdown: go build -o bin/invoice.exe ./services/invoice/cmd/invoice, chạy file, bấm Ctrl+C.
# sau này: buf (commit 40), sqlc + goose (commit 21)
```

## make (điểm vào chung của dự án)

```powershell
winget install ezwinports.make   # mở terminal mới; kiểm tra: make help
```

Mọi lệnh liên quan dự án nằm trong `Makefile` (`make check`, `make dev`, `make up`, `make kill`...). `make kill` dừng tiến trình đang nghe cổng 8080/8081 (theo cổng, không theo tên image).

## Python + graphify + git hooks

```powershell
uv venv .venv --python 3.13
uv pip install --python .venv/Scripts/python.exe -r requirements.txt
git config core.hooksPath .githooks
```

Kiểm tra đã cài hook: `git config --get core.hooksPath` phải in `.githooks`. Test hook commit-msg: chạy thẳng file `.venv/Scripts/python.exe .githooks/test_check_commit_msg.py` (không dùng `python -m unittest .githooks/...`: lỗi `ValueError: Empty module name` vì thư mục bắt đầu bằng dấu chấm).

## memorygraph (chỉ mục quyết định và pitfall cho agent)

- Tùy chọn: thiếu hoặc lỗi thì agent ghi "memorygraph skipped" và đi tiếp. `make doctor` kiểm tra lệnh `memorygraph` có trong PATH.
- Ghi: chỉ skill `commit-finish` ghi, các lần `store_memory` cuối mỗi commit, gọi lần lượt từng cái (gọi song song từng bị lỗi), tối đa 20s mỗi lần, không có hàng đợi retry. Mỗi mục tối đa 2 dòng, tag `einvoice-go` + `decision` hoặc `pitfall` + `commit-NN` + tag chủ đề (`mongodb`, `gin`...).
- Đọc: chỉ agent `planner` tìm theo tag chủ đề, một lần mỗi commit.
- Bản gốc của quyết định và pitfall nằm ở `docs/lessons/commit-NN` (git giữ), nên mất memorygraph không mất gì.
- Hook pre-commit xuất memorygraph ra `memorygraph-out/memories.json` (chỉ giữ tag `einvoice-go`) làm bản offline; lỗi chỉ cảnh báo.
- Chi tiết quy tắc: `.claude/guides/memory-graph.md`.

## rtk (nén output lệnh, tùy chọn)

```powershell
winget install rtk-ai.rtk        # mở terminal mới; kiểm tra: rtk --version
rtk init --agent claude --auto-patch --no-trust-filters   # chạy trong thư mục dự án, không dùng -g
```

- `rtk init` (không `-g`) chỉ ghi hook `rtk hook claude` vào `.claude/settings.local.json` (đã gitignore) và khối hướng dẫn vào `CLAUDE.md`; không đụng `~/.claude`. Khởi động lại Claude Code sau khi init.
- `.rtk/filters.toml` là filter riêng của dự án (commit cùng repo). Sau mỗi lần sửa chạy `rtk trust`, nếu không rtk bỏ qua file mà không báo.
- Telemetry: kiểm tra bằng `rtk config`; tắt bằng `rtk telemetry disable`.
- Đo tiết kiệm: `rtk gain`. Cần output gốc: `rtk bypass <lệnh>`.
- Cách dùng cho agent (nén nhẹ, khi nào bypass): `.claude/guides/tools.md`.

## Podman

Podman (`winget install RedHat.Podman`, rồi `podman machine init` và `podman machine start` lần đầu). Makefile dùng `podman compose`. Volume cũ của Docker không mang sang Podman: dữ liệu Postgres/Mongo bắt đầu lại từ trống. Hạ tầng (Mongo, Postgres, Kafka, Redis, Keycloak) nằm trong `docker-compose.provider.yml` (chạy bằng `make up`), thêm dần ở commit của từng tính năng.

Học Gin từ đầu và cài extension VS Code: [gin-from-scratch.md](gin-from-scratch.md).
