# Tools: terminal, timeouts, graphify, Jev

## Terminal

- Build with the Go toolchain; prefer `make` targets (see `Makefile`, `make help`). Run tools pinned in `go.mod` with `go tool <name>`; install other CLIs per `docs/setup/windows-dev-environment.md`.
- Before adding a cache or skip check to a script or hook, time it against a full run. Keep it only if faster.

## Optional tools: never depend on them

graphify, memorygraph and Jev (laya) speed work up; none is required. If one is missing, down or slow: say "<tool> skipped" in one line, use the fallback below, carry on. Never block a commit or ask me to fix the tool first.

## Timeouts and fallback

Race each call against its timeout; never `await` it bare.

| Call | Timeout | Fallback |
| --- | --- | --- |
| memorygraph read | 45s | Read `memorygraph-out/memories.json` and `docs/PLAN.md`. |
| memorygraph write | 45s | Add under "Quyết định chờ lưu" in `docs/PLAN.md`; save on next success, then remove. |
| `graphify query / path / explain` | 15s | Grep/Glob/Read directly. |
| `graphify update .` | 30s | Skip; the pre-commit hook runs it. |
| git hook graphify / memorygraph export | 30s each | Warn, never block the commit. |
| Jev `route_context.py` (guides + skills per task) | 15s | Hook injects the plain guide index instead; pick guides yourself. |
| Jev `coder_hints.py` (hints for coder) | ~12s | Exit 2: use the planner's `### Hints for coder`. |
| Jev `guard_diff.py` (secret / risk check) | 15s | Fails open; run the `reviewer` agent for logic review. |

## graphify

Graph in `graphify-out/` (git-ignored), binary `.venv/Scripts/graphify`. Syntax: skill `graphify`.

- If `graphify-out/graph.json` exists, run `graphify query "<question>"` before the first grep or source read. Put this rule in every subagent prompt that explores code.
- The pre-commit hook runs `graphify update .`; do not run it by hand unless you need a fresh graph mid-commit.
