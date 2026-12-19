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

## rtk (light output compression)

Optional, like graphify. A PreToolUse hook (`rtk hook claude`, in the git-ignored `.claude/settings.local.json`) rewrites Bash commands such as `git`, `go`, `golangci-lint` and `docker` to compact output. Goal: about 30% fewer tokens, same meaning. rtk has no global strength setting; the level is per command. Install: `docs/setup/windows-dev-environment.md`.

- Long or repeated logs: pipe through `rtk log` (`make up 2>&1 | rtk log`). The hook does not rewrite `make`.
- Read a file through bash: `rtk read <file> -l minimal`. Never `-l aggressive`: it cuts code. The Read tool is not touched by the hook.
- Need the original text (diff to edit, error to quote, review): `rtk bypass <cmd>` or `rtk recall <hash>`. Do not reason from a compressed result you doubt.
- Custom filters live in `.rtk/filters.toml`. After any edit run `rtk trust`; an untrusted file is skipped without a warning.
- Measure with `rtk gain`.

Known rtk issues on Windows (last `rtk verify`: 2026-12-19, rtk 1.4.0, 136/151):

- The 15 failing built-in filter tests (`helm`, `liquibase`, `make`, `ping`, `pulumi`, `rsync`) are all fixtures with `\r\n` where rtk returns `\n`. A test-harness mismatch, not a data loss. Not serious; do not "fix" it.
- `rtk verify` prints `SKIP RTK hook not installed` because it only looks for the global hook. The project hook works (`rtk rewrite "make check"` gives `rtk make check`).
- Real `make check` through rtk: same output, exit 0.
- Re-run `rtk verify` and `rtk gain` after each rtk upgrade. A new failure that is not about `\r\n`, a wrong exit code, or output missing an error line is serious: use `rtk bypass` for that command, list it here, and tell the user.
- Commands to avoid through rtk until fixed: none so far.

## graphify

Graph in `graphify-out/` (git-ignored), binary `.venv/Scripts/graphify`, syntax in skill `graphify`. When `graphify update .` may run: see `CLAUDE.md`.
