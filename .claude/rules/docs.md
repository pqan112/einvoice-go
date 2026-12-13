---
paths:
  - 'docs/**'
---

# Documentation

Applies in `docs/`. Explain this repo's real implementation (real paths and snippets), not textbook content. Link with relative paths.

| Folder          | One file per | Content                                                            |
| --------------- | ------------ | ------------------------------------------------------------------ |
| `docs/lessons/` | commit       | short checkpoint: goal, what was built, decisions, tests           |
| `docs/go/`      | topic        | the knowledge (template below); several commits extend one doc     |
| `docs/setup/`   | tool/env     | how to install and configure the machine (Go, IDE, hot reload)    |

`docs/PLAN.md` tracks state, pending decisions, log and review list (the roadmap is `commit-specs.md`) and uses neither template.

## docs/go/ (topic docs)

Topics: `01-architecture-and-communication`, `02-go-modules-and-layout`, `03-configuration`, `04-web-layer`, `05-http-client`, `06-mongodb`, `07-postgres-sqlc`, `08-security-keycloak`, `09-redis-cache-rate-limit`, `10-grpc`, `11-pdf-media-payment`, `12-kafka-messaging`, `13-saga`, `14-testing`, `15-observability`, `16-containerization`.

Template sections, in order: `Thuật ngữ (đọc trước)`, `What I learned`, `So sánh với bản NestJS`, `Core concept`, `Architecture`, `Implementation`, `Important code`, `Common mistakes`, `Interview questions`, `Things I should remember`, `Exercises`.

- `Thuật ngữ (đọc trước)`: every jargon term the doc uses, explained as in `.claude/guides/teaching.md`, 1–2 Vietnamese sentences each. A term explained in an earlier doc gets a link, not a repeat.
- `So sánh với bản NestJS`: real file paths in `D:\workspace\einvoice` vs this repo.
- When a commit extends a topic doc, mark which commit added which part.
- Questions I ask during a commit go in the relevant topic doc as `### Q: ... (câu hỏi của bạn trong buổi học)`. Knowledge questions only, not repo/tooling questions.

## docs/lessons/ (commit docs)

File name: `commit-NN-<slug>.md`. Header: `# Commit NN — <title>`, then `- **Commit:** <hash or "(chờ commit)">` and `- **Kiến thức:** links to the docs/go/ sections this commit wrote`.

Sections, in order: `Mục tiêu`, `Đã làm`, `Quyết định`, `Pitfall` (if any), `Test (skip until commit 53)`, `Quan sát` (how to see it running), `Câu hỏi trong buổi` (one line each, link to the answer).
