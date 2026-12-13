# memorygraph

An index of decisions and pitfalls for agents, searched by topic. Best effort: the source of truth is `docs/lessons/commit-NN` (sections `Quyết định` and `Pitfall`), so losing or skipping memorygraph loses nothing. Timeouts and "skipped" wording: `tools.md`.

## Write (only `commit-finish`, step 4)

- Call `store_memory` one after another, never in parallel (a parallel batch failed 3 of 15 calls with "bad parameter or other API misuse"; the same calls passed one by one, about 0.1s each). 20s timeout, one retry for a failed call, no retry queue, no `REPLACES` links unless an older decision is really replaced (then link new -> old, or mark the old one `invalidated`).
- Store only what the code does not show: a decision with its why and the rejected alternative, or a pitfall with its symptom. Max 2 lines in `content`, title under 80 characters.
- `type`: `general` for a decision, `error` for a pitfall (the tool has no `decision` type).
- `tags`: `einvoice-go`, `decision` or `pitfall`, `commit-NN`, and 1–2 topic tags (`mongodb`, `gin`, `httpclient`, `config`, ...). Acronyms go in tags, not only in content.
- Never store secrets or personal data.

## Read (only `planner`, once per commit)

- `search_memories` with tag `einvoice-go` plus the topic tags of the commit, in the same parallel batch as the other gathering calls. Main session and light-path commits do not search.
- Ignore memories marked `invalidated` or `superseded`; the newer active decision wins.
- On timeout or no MCP: say "memorygraph skipped"; optionally grep `memorygraph-out/memories.json` for the topic tag.

## Export

The pre-commit hook exports memorygraph to `memorygraph-out/memories.json` (filtered to tag `einvoice-go`) as an offline copy. It never stores anything and a failure only warns.
