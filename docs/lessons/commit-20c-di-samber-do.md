# Commit 20c — thử samber/do, rồi bỏ

- **Commit:** không commit (đã hoàn tác)
- **Kiến thức:** [go/04 — web layer](../go/04-web-layer.md), mục "Commit 20c"

## Mục tiêu

Thử thay wiring tay bằng container `samber/do/v2` cho invoice và bff.

## Đã làm

Planner + coder + reviewer làm xong, `make check` xanh (chưa chạy thật). Sau khi đọc diff, bạn thấy code dài và không giống constructor như mong đợi, nên hoàn tác.

## Quyết định

- Giữ wiring tay. `do` không auto-wire: +217/-42 dòng Go so với ~10 dòng tay.
- Rules (`architecture.md`, `coding.md`, `teaching.md`) ghi rõ: `samber/do/v2` đã thử và bỏ; xem lại khi một service có nhiều dependency.
- Bài học quy trình: đo chi phí thật (số dòng) trước khi chốt thư viện; không chốt chỉ vì "không reflection".

## Câu hỏi trong buổi

- `samber/do` có dễ hơn wiring tay không? Không ở quy mô này, xem [go/04](../go/04-web-layer.md).
