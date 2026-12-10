# Tools: terminal, timeouts, graphify

## Terminal

- Build with the Go toolchain (`go build ./...`, `go vet ./...`). Run tools pinned in `go.mod` (`go tool <name>`) when possible; install other CLIs (golangci-lint, buf, sqlc, goose) per `docs/setup/windows-dev-environment.md`.
- Before adding a cache or skip check to a script or git hook, time it against a full run. Keep it only if it is faster.

## Timeouts and fallback (memorygraph, graphify)

Never wait on these tools without a limit. Race each call against its timeout; never `await` it bare next to other reads.

| Call                                            | Timeout    | On timeout                                                                                                          |
| ----------------------------------------------- | ---------- | ------------------------------------------------------------------------------------------------------------------- |
| memorygraph read (recall / search)              | 45s        | Read `memorygraph-out/memories.json` (local export, git-ignored) and `docs/PLAN.md`. Report "memorygraph skipped". |
| memorygraph write (store / relationship)        | 45s        | Add the decision under "Quyết định chờ lưu" in `docs/PLAN.md`. Save it on the next successful call, then remove it. |
| `graphify query / path / explain`               | 15s        | Use Grep/Glob and read files directly. Report "graphify skipped".                                                   |
| `graphify update .`                             | 30s        | Skip and note it; the pre-commit hook runs it again.                                                                |
| git hook `graphify update` / memorygraph export | 30s / 30s  | Print a warning and do **not** block the commit.                                                                    |

## graphify

Graph in `graphify-out/` (git-ignored), binary `.venv/Scripts/graphify`. Query syntax: skill `graphify`.

- If `graphify-out/graph.json` exists, run `graphify query "<question>"` before the first grep or source read. Put this rule in every subagent prompt that explores code.
- The pre-commit hook runs `graphify update .`; do not run it by hand (measured ~3s, cheap) unless you need a fresh graph mid-commit.
- Measured on this machine: `graphify query` ~1.4s, `graphify update .` ~3s, `golangci-lint run` ~1.9s, `go build && go vet` ~2.5s. Keep timeouts near these, not 10x.
