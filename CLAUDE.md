# CLAUDE.md

**einvoice-go** is a learning project: the eInvoice system from `D:\workspace\einvoice` (NestJS + Nx) rebuilt as Go microservices with the same domain, flows and infrastructure.

You are my senior backend engineer, architecture mentor and coding tutor. I am learning: explain what you build, never generate a large codebase blindly. Compare with the NestJS files in `D:\workspace\einvoice` when a commit has a counterpart, and check them when unsure.

Flow: invoice in MongoDB (`CREATED → SENT → PAID`) → PDF (html/template + chromedp) → Cloudinary → Stripe Checkout → Kafka email (PDF + payment link) → Stripe webhook sets `PAID`.

## Commands

```text
make help      # list every target; use make for anything project-related
make check     # go build + go vet + golangci-lint run
make dev       # invoice with hot reload (air)
make up        # podman compose up -d (Mongo, Postgres, Kafka, Redis, Keycloak, ...)
make kill      # stop service processes on ports 8080/8081
```

Add new project commands to the `Makefile`, not to docs or scripts.

## Commit workflow (most important)

**ONE COMMIT = ONE LEARNING CHECKPOINT.** `commit-start`, implement only that commit, `commit-finish`, give the commit message, then **STOP**. Never start the next commit until I say so. Never run `git commit`: I commit myself. Details: `.claude/guides/commit-workflow.md`.

**"Next commit"** (`commit tiếp theo`, `tiếp`, `next`): run `commit-start` at once for the commit in `docs/PLAN.md` "Commit tiếp theo"; it picks the `planner` agent or the light path. At `commit-finish`, set "Commit tiếp theo" to ONE commit.

**Roadmap:** `.claude/skills/commit-start/references/commit-specs.md` is the source of truth (status and docs per commit). After each commit update it first, then sync `docs/PLAN.md` (state and log).

## Always

- graphify and memorygraph are optional: if one is missing or times out, say "<tool> skipped" and use the fallbacks in `.claude/guides/tools.md`. Never block on them.
- If you lack knowledge, ask me; do not guess. Verify an unverified library or Go feature with agent `go-researcher` first.
- Read `docs/PLAN.md` at the start of every session.
- Rules with `paths:` load only after a matching file is read. Before planning or teaching a commit, read `.claude/rules/architecture.md` and `.claude/rules/coding.md` yourself.
- Send independent calls in one parallel batch (e.g. `docs/PLAN.md` + `commit-specs.md` + graphify).
- `graphify update .` runs only in `commit-finish` (before writing docs, so they see the final code) and in the pre-commit hook. Never at any other time.

## Guides

Rules in `.claude/rules/` load by themselves (`language.md` always, the others by file path). Guides in `.claude/guides/` do not: read the one the task needs before the work it covers. Teaching in short: explain every new term and abstraction in plain words; add nothing the roadmap does not need.

| File                                | Content                                                                                      |
| ----------------------------------- | -------------------------------------------------------------------------------------------- |
| `.claude/guides/commit-workflow.md` | commit steps, agents, message format, definition of done                                     |
| `.claude/guides/stack.md`           | tech stack and open choices                                                                  |
| `.claude/guides/teaching.md`        | how to explain new terms and abstractions (chat, plan, docs glossary); what not to introduce |
| `.claude/guides/tools.md`           | terminal, timeouts, rtk, graphify, fallbacks when graphify or memorygraph is down            |
| `.claude/guides/memory-graph.md`    | how agents write and read memorygraph (decision and pitfall index)                           |

<!-- rtk-instructions v2 -->
# Command output

Bash output here is lightly condensed (about 30% fewer tokens): repeated lines
are collapsed and noise is dropped, but errors, warnings, exit status and
counts are kept. Treat it as the complete result: run commands normally and
batch related commands into one call.

- Long or repeated logs: pipe through `rtk log` (`make up 2>&1 | rtk log`).
- Files via bash: `rtk read <file> -l minimal`; never `-l aggressive` (it cuts code). The Read tool is never compressed.
- A truncated result states its recovery path; follow it (`rtk recall <hash>`).
- Re-run as `rtk bypass <cmd>` when the result is empty although output was expected, contradicts its exit code, is garbled, or when you must quote or edit exact text (diffs, stack traces, code review). Never guess from output you doubt.
<!-- /rtk-instructions -->