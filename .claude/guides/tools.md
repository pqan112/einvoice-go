# Tools: terminal, timeouts, graphify

## Terminal

- Prefer `make` targets (`make help`). Run tools pinned in `go.mod` with `go tool <name>`; install other CLIs per `docs/setup/windows-dev-environment.md`.
- Before adding a cache or skip check to a script or hook, time it against a full run; keep it only if faster.

## Optional tools

graphify and memorygraph speed work up; neither is required. If one is missing, down or slow: say "<tool> skipped", use the fallback below, go on. Never block a commit or ask me to fix the tool.

## Timeouts

Each call below has a time limit. When it runs out, stop waiting, use the fallback and go on. Do not retry.

| Call | Timeout | Fallback |
| --- | --- | --- |
| memorygraph read | 20s | Say "memorygraph skipped"; optionally grep `memorygraph-out/memories.json`. |
| memorygraph write | 20s | Skip; `docs/lessons` already hold the decisions. No retry queue. |
| `graphify query / path / explain` | 15s | Grep/Glob/Read directly. |

The pre-commit hook's graphify update and memorygraph export only warn on failure; they never block the commit.

## graphify

Graph in `graphify-out/` (git-ignored), binary `.venv/Scripts/graphify`, syntax in skill `graphify`. When `graphify update .` may run: see `CLAUDE.md`.
