# Commit 06 — Hook commit-msg kiểm tra format message

- **Commit:** (chờ commit)
- **Kiến thức:** [go/02 — mục "Commit 06: commit-msg hook"](../go/02-go-modules-and-layout.md), [setup](../setup/windows-dev-environment.md)

## Mục tiêu

Mỗi lần `git commit`, message phải đúng dạng `<type>/<scope>: <subject>`. Sai thì commit bị chặn. Bản NestJS dùng commitlint + husky (`a149e73`, rule thật ở `2de44d6`); Go dùng `core.hooksPath` + `.githooks/commit-msg`.

## Đã làm

- Hook `.githooks/commit-msg` + `.githooks/check-commit-msg.py` đã có từ commit 01 (copy từ Spring). Commit này **kiểm tra và ghi tài liệu**, không đổi code hook.
- Kiểm tra: `core.hooksPath` = `.githooks`; 25 unit test OK; `chore(setup): x` bị chặn (exit 1); `chore/setup: add commit-msg hook` qua (exit 0); 6 commit cũ đều qua.
- Docs: mục "Commit 06" trong `docs/go/02` (7 thuật ngữ ở mục đầu), 1 đoạn trong `docs/setup/windows-dev-environment.md`.

## Quyết định

- Giữ checker Python, không port sang Go: rule đã đúng và có test; port không dạy thêm gì cần cho roadmap.
- Rule chép từ NestJS `2de44d6`: headerPattern `/^(\w+)\/([\w-]+): (.+)$/`, header 10–160 ký tự, mỗi dòng body ≤ 120, type thuộc `feat|fix|docs|style|refactor|test|chore|revert`. `re.ASCII` để `\w` khớp JavaScript.
- Message commit này là `docs/...` vì diff chỉ có docs (tên tạm `chore/setup: add commit-msg hook...` nói quá).

## Pitfall

- `python -m unittest .githooks/test_check_commit_msg.py` lỗi `ValueError: Empty module name`: chạy thẳng file test.
- `a149e73` của NestJS chưa có rule thật; rule nằm ở commit sau `2de44d6`.

## Test (skip until commit 53)

Không có test Go. Test Python của hook chạy riêng (25 OK).

## Quan sát

```text
git config --get core.hooksPath
.venv/Scripts/python.exe .githooks/test_check_commit_msg.py
echo "chore(setup): x" > msg.txt; sh .githooks/commit-msg msg.txt; echo exit=$?   # exit=1
```

## Câu hỏi trong buổi

Không có.
