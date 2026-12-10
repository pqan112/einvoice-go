# Commit 05 — Git hook, gofumpt và golangci-lint

- **Commit:** (chờ commit)
- **Kiến thức:** [go/02 — mục "Commit 05: format, lint và git hook"](../go/02-go-modules-and-layout.md), [setup](../setup/windows-dev-environment.md)

## Mục tiêu

Mỗi lần `git commit`, code Go tự được format và lint. Code sai thì commit bị chặn. Bản NestJS dùng husky + lint-staged (`b694648`); Go dùng `core.hooksPath` + shell script.

## Đã làm

- `.golangci.yml` (mới): formatters `gofumpt` + `goimports` (local prefix `github.com/pqan/einvoice`); linters chuẩn + `bodyclose`, `errorlint`, `misspell`, `noctx`, `nolintlint`, `sloglint` (`kv-only`), `unconvert`.
- `.githooks/pre-commit`: `golangci-lint run` thay `go vet ./...` (lỗi thì chặn commit); thiếu golangci-lint thì cảnh báo và chạy `go vet`. Graphify (120s) và export memorygraph (30s) chỉ cảnh báo, không chặn.
- `.githooks/filter-memories.py`: sửa `PROJECT_TAG` từ `einvoice-spring` thành `einvoice-go` (lỗi do copy từ project Spring).
- Docs: `docs/setup/windows-dev-environment.md`, `docs/go/02`.

## Quyết định

- Không cài gofumpt riêng, không `go get -tool`: golangci-lint v2 đã có gofumpt trong `formatters`. Trước đây hook gọi `golangci-lint fmt` nhưng không có config nên không format gì.
- Hook lint toàn module mỗi commit (~1.5s) thay vì chỉ file đã stage: lint theo package cần cả package.
- `sloglint` `kv-only` khớp `coding.md`; bỏ `attr-only`.
- Không tạo config editor; chỉ ghi chú `gopls` `formatting.gofumpt` trong doc setup.

## Pitfall

- `golangci-lint fmt` không làm gì nếu không có `.golangci.yml` liệt kê formatter.
- File copy từ project Spring có thể còn hằng số Spring (`PROJECT_TAG`).

## Test (skip until commit 53)

Không có test.

## Quan sát

```text
golangci-lint config verify
golangci-lint run                 # 0 issues
sh .githooks/pre-commit; echo exit=$?
```

## Câu hỏi trong buổi

Không có.
