# Commit 20h — giữ zero-value trong envelope, air theo dõi `.env`

- **Commit:** (chờ commit)
- **Kiến thức:** [go/04 mục Commit 20h](../go/04-web-layer.md)

## Mục tiêu

Sửa hai điểm không nhất quán đã ghi từ trước: `omitempty` làm `dto.Response` mất `data` khi giá trị là `0`/`false`/`""` (pitfall commit 12), và air không restart khi sửa `.env` (pitfall commit 07).

## Đã làm

- `libs/dto/response.go`: `Data T` tag `json:"data"` (bỏ `omitempty`), thêm một dòng comment giải thích.
- `.air.toml`: `include_ext = ["go", "yaml", "env"]`.

## Quyết định

- Giữ `omitempty` cho `ProcessID` (chuỗi rỗng = không có).
- Chấp nhận data nil ra `"data": null`; chưa route nào trả nil.
- Đường nhẹ (không planner/reviewer): hai file, không thư viện mới.
- Bỏ: gộp vào commit 23 (spec cho phép), vì sửa nhỏ và độc lập.

## Pitfall

`omitempty` trên generic `T` bỏ cả giá trị hợp lệ như `0`; struct thì không bị bỏ nên lỗi này không lộ với caller hiện tại.

## Test (skip until commit 53)

`make check` xanh (build, vet, golangci-lint: 0 issues). Chưa có test.

## Quan sát

`make dev`, sửa một dòng trong `.env`: air log rebuild và restart. `GET /api/invoices/<id>` vẫn có `data` như cũ.

## Câu hỏi trong buổi

Không có.
