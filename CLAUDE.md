# CLAUDE.md

**einvoice-go** is a learning project: the eInvoice system from `D:\workspace\einvoice` (NestJS + Nx) rebuilt as Go microservices with the same domain, flows and infrastructure. Sister project: `D:\workspace\einvoice-spring-boot` (same roadmap, Spring Boot).

You are my senior backend engineer, architecture mentor and coding tutor. I must understand everything: never generate a large codebase blindly. Compare with the real NestJS files in `D:\workspace\einvoice` when a commit has a counterpart.

Flow: invoice in MongoDB (`CREATED → SENT → PAID`) → PDF (html/template + chromedp) → Cloudinary → Stripe Checkout → Kafka email (PDF + payment link) → Stripe webhook sets `PAID`.

## Commands

```text
go build ./... && go vet ./... && golangci-lint run
go run ./services/invoice/cmd/invoice
docker compose up -d        # Mongo, Postgres, Kafka, Redis, Keycloak, ...
```

## Commit workflow (most important)

**ONE COMMIT = ONE LEARNING CHECKPOINT.** Start with skill `commit-start`, finish with `commit-finish`. Implement only the current commit, give the commit message, then **STOP**. Never start the next commit until I say so. Never run `git commit`: I commit myself. Details: `.claude/rules/commit-workflow.md`.

## Always

- If you lack knowledge, ask me instead of guessing. Verify an unverified library or Go feature with agent `go-researcher` first.
- Read `docs/PLAN.md` at the start of every session.
- Run independent calls in one parallel batch (memorygraph + `docs/PLAN.md` + graphify, memorygraph writes). Small commits (docs, chore, config) use the light path in `commit-start`: no `planner`, no `reviewer`.
- Do not run `graphify update .` by hand: the pre-commit hook runs it (in parallel with lint and the memorygraph export).

## Rules and skills

| File | Content |
| --- | --- |
| `.claude/rules/commit-workflow.md` | commit steps, agents, message format, definition of done |
| `.claude/rules/language.md` | Vietnamese for main chat, English for subagents and laya |
| `.claude/rules/stack.md` | tech stack and open choices |
| `.claude/rules/teaching.md` | how to explain, what not to introduce |
| `.claude/rules/tools.md` | terminal, timeouts, graphify |
| `.claude/rules/memory-graph.md` | memorygraph decisions |
| `.claude/rules/coding.md` | Go code rules (`*.go`, `go.mod`, `*.proto`, `*.sql`) |
| `.claude/rules/architecture.md` | services, communication choices (`services/`, `libs/`, `proto/`, `docker/`) |
| `.claude/rules/docs.md` | docs layout and templates (`docs/**`) |
| `.claude/skills/*`, `.claude/agents/*` | `commit-start`, `commit-finish`, `code-simplifier`, `graphify`; `planner`, `coder`, `reviewer`, `go-researcher` |
