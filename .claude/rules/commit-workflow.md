# Commit workflow

## One commit = one learning checkpoint

The roadmap is flexible: when I need more study on a topic I ask for an extra commit. Number it `NNa` (e.g. `12a`) so later numbers, doc names and links stay stable, and add its row to `commit-specs.md` and `docs/PLAN.md`. Titles in `.claude/skills/commit-start/references/commit-specs.md` are working titles: the real scope and message follow what the code does. Never implement two commits in one step.

- Steps live in the skills: `commit-start` before coding (explain, plan, wait for my go-ahead, implement only that commit) and `commit-finish` after (verify, docs, graphify, memorygraph, commit message, then **STOP**). Never run `git commit`.
- Run `commit-finish` automatically, without asking, once the coder is done and the reviewer returns PASS, or once a failed task (reviewer FAIL, build or live-run error) is fixed and re-checked. It still ends with the commit message, then **STOP**.

## Orchestration

The main session orchestrates and teaches. Subagents never see the chat: main writes every chat decision into `.claude/tmp/commit-NN-plan.md` (git-ignored, written by `planner`) and passes its path. Review loop: at most 2 fix rounds (`commit-start` step 6). Main does not rerun the build or the live run after the coder reports a green build, unless code changed later. Each agent keeps durable lessons in `.claude/agent-memory/<agent>/MEMORY.md`.

## Commit message

Write it from the actual diff: read `git status`, `git diff` and new files; name what the code does and what the lesson teaches (e.g. `feat/invoice: create invoice API with Mongo repository`). If the diff covers more or less than the working title, say so, suggest a better title and update `commit-specs.md` and `docs/PLAN.md`. If it holds two unrelated changes, propose two commits with the `git add` paths of each.

Format (same as the NestJS commitlint `headerPattern: /^(\w+)\/([\w-]+): (.+)$/`): `<type>/<scope>: <subject>`

- type: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`, `revert`
- header 10–160 chars, body lines ≤ 120 chars
- examples: `chore/setup: setup swagger`, `feat/mongodb: setup MongoDB driver and repository`

## Definition of done

- Implementation works; `go build ./... && go vet ./... && golangci-lint run` passes (skip only for a commit with no Go code).
- No tests until commits 53–54 (user decision).
- Docs updated (`docs/lessons/`, `docs/go/`, `docs/PLAN.md`).
- I can observe the result (endpoint, log, Swagger, container).
- Decisions explained, review points and commit message given, then you STOP.
