# Commit 22b — Skill microservice best-practice

- **Commit:** (chờ commit)
- **Kiến thức:** không có topic doc (chỉ tooling cho Claude, không có code Go).

## Mục tiêu

Mỗi quyết định kiến trúc (gọi giữa service, resilience, nhất quán dữ liệu) phải có nguồn trích dẫn, không trả lời theo trí nhớ. Ví dụ 22a chọn "batch thay N call" bằng suy luận; từ giờ loại quyết định này đi qua skill.

## Đã làm

- `.claude/skills/microservice-best-practice/SKILL.md`: whitelist nguồn (microservices.io, martinfowler.com, Azure Architecture Center, AWS Well-Architected, sre.google), quy trình 4 bước, format trả lời cố định (Pattern, Rule, Source, Here, Trade-off).
- `.claude/agents/go-researcher.md`: thêm một dòng cho câu hỏi kiến trúc, dùng nguồn trong prompt thay vì chỉ go.dev.
- `.claude/agents/planner.md`: Gather mục 6 trỏ tới skill cho câu hỏi kiến trúc.

## Quyết định

- Một file `SKILL.md`, không có thư mục `references/` (chưa cần).
- Dùng lại `go-researcher` (haiku, rẻ), không tạo agent mới (trùng việc).
- Không tìm thấy nguồn thì trả "no source", không bịa.
- Light path: không `planner`, không `reviewer` (chỉ tooling, không code Go, không thư viện mới).

## Test (skip until commit 53)

Không có. `make check` xanh (không đổi Go).

## Quan sát

Chưa chạy thử. Lần sau `planner` gặp câu hỏi kiến trúc (ví dụ commit 52 saga), kiểm xem nó gọi skill và trả đủ 5 mục có URL.

## Câu hỏi trong buổi

Không có.
