# Commit workflow

## One commit = one learning checkpoint

The roadmap is flexible: when I need more study I ask for an extra commit. Number it `NNa` (e.g. `12a`) so later numbers, doc names and links stay stable, and add its row to `commit-specs.md`. Never implement two commits in one step.

- `commit-start` (explain, plan, wait for my go-ahead, implement only that commit), then `commit-finish` (verify, docs, graphify, memorygraph, commit message, **STOP**). Never run `git commit`.
- Run `commit-finish` automatically, without asking, once the coder is done and the reviewer returns PASS (or a failed task is fixed and re-checked).

## Orchestration

Main orchestrates and teaches. Subagents never see the chat: they read `.claude/tmp/commit-NN-plan.md` (git-ignored, written by `planner`; chat decisions: `commit-start` step 4). Review loop: max 2 fix rounds (`commit-start` step 6). Main does not rerun the build or live run after a green coder report unless code changed later. Each agent keeps lessons in `.claude/agent-memory/<agent>/MEMORY.md`.

## Commit message

Exactly one line: no body, no author or co-author line. Format (NestJS commitlint `headerPattern: /^(\w+)\/([\w-]+): (.+)$/`): `<type>/<scope>: <subject>`

- type: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`, `revert`
- 72 characters or fewer (the hook allows 10–160)
- examples: `chore/setup: setup swagger`, `feat/mongodb: setup MongoDB driver and repository`
- Write it from the actual diff (`git status`, `git diff`, new files): say what the code does. `commit-specs.md` titles are working titles; if the diff differs, say so and update the row.
- Show it alone in a fenced code block under a bold `**Commit message:**` label; the one-line reason goes outside the block.
- Two unrelated changes: two one-line messages, each with its `git add` paths.

## Definition of done

- Implementation works; `make check` passes (skip only for a commit with no Go code).
- Code is plain to read: `code-simplifier` items 8–10 done (Go magic commented, plain names, newcomer read); a line that cannot be made plainer has a comment and a docs entry.
- Docs updated (`docs/lessons/`, `docs/go/`, `docs/PLAN.md`).
- I can observe the result (endpoint, log, Swagger, container).
- Decisions, review points and commit message given, then STOP.
