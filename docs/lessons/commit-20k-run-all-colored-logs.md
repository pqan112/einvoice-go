# Commit 20k — chạy invoice + bff cùng lúc, log có màu

- **Commit:** (chờ commit)
- **Kiến thức:** không có mục mới ở docs/go (chỉ tooling + log DEBUG theo quy ước `slog` của [go/04](../go/04-web-layer.md))

## Mục tiêu

Một lệnh `make run-all` chạy cả invoice (8081) và bff (8080), log tô màu để phân biệt hai service. Kèm: log DEBUG vết đường đi request, sửa `kill-ports.ps1` (đã nằm trong 20d).

## Đã làm

- `Makefile`: target `run-all` (gọi `scripts/run-all.ps1`).
- `scripts/run-all.ps1` (mới): `make -j2 run-invoice run-bff 2>&1 | color-go.ps1`. Pipe nằm trong file .ps1, không nằm trong recipe: make chạy recipe bằng cmd/sh nên pipe lỗi (Error 255).
- `scripts/color-go.ps1` (mới): đọc stdin, tô màu theo dòng: ERROR/5xx đỏ, WARN/4xx vàng, DEBUG tím, INFO xanh lá (invoice) hoặc cyan (bff), `[GIN]` hồng. Là file riêng vì make không nạp PowerShell profile.
- `scripts/kill-ports.ps1`: `$port:` đổi thành `${port}:` (PowerShell hiểu `$port:` là tên biến có scope), sửa lỗi parse của 20d.
- `repo.go`, `service.go`: `slog.DebugContext(ctx, "invoice.service create")` ở đầu mỗi hàm Create/Get/List và `invoice.repo insert|find by id|list`. Tên tầng nằm trong message thay vì attr `at`.

## Quyết định

- Script .ps1 thay vì pipe trong Makefile (lý do trên). Bỏ: dùng `&` hoặc `goreman`/`overmind` (thêm tool ngoài cho việc nhỏ).
- Tô màu theo regex trên chuỗi log, không đổi format log của service.
- `.PHONY` và `help` đã thêm `run-all`.

## Pitfall

- `make -j2` gộp output hai tiến trình; không có tiền tố, nên phải dựa vào `service=` trong log để tô màu.
- Ctrl+C có dừng cả hai hay không phụ thuộc `make` trên Windows: chưa kiểm tay.

## Test (skip until commit 53)

`make check` xanh. Chưa có test.

## Quan sát

`make run-all`, rồi `curl` POST/GET invoice: xem dòng DEBUG màu tím, INFO bff cyan, INFO invoice xanh lá. Chạy lại `make kill` để chắc không còn parse error.

## Câu hỏi trong buổi

Không có.
